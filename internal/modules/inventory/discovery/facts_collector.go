package discovery

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

// SSHAuth содержит имя Login, пароль Password и путь к ключу Key для SSH.
type SSHAuth struct {
	Login    string
	Password string
	Key      string
}

// FactsCollector задаёт контракт сбора фактов: контекст, IP, SSHAuth → текст, путь журнала, ошибка.
type FactsCollector interface {
	CollectFacts(ctx context.Context, ip string, auth SSHAuth) (facts string, logFile string, err error)
}

// SSHFactsCollector хранит порт, таймаут, каталог журналов, файл доверенных ключей и источник времени.
type SSHFactsCollector struct {
	port       int
	timeout    time.Duration
	logDir     string
	knownHosts string
	now        func() time.Time
}

// NewSSHFactsCollector возвращает SSH-сборщик с port, timeout, каталогом logDir и доверенными ключами knownHosts; сеть не открывает.
func NewSSHFactsCollector(port int, timeout time.Duration, logDir, knownHosts string) *SSHFactsCollector {
	if port <= 0 {
		port = 22
	}
	if timeout <= 0 {
		timeout = 10 * time.Second
	}

	return &SSHFactsCollector{
		port:       port,
		timeout:    timeout,
		logDir:     logDir,
		knownHosts: knownHosts,
		now:        time.Now,
	}
}

// CollectFacts получает факты хоста ip с auth в контексте ctx; возвращает текст, путь журнала и ошибку.
func (c *SSHFactsCollector) CollectFacts(ctx context.Context, ip string, auth SSHAuth) (string, string, error) {
	logFile, logger, closer, err := c.openLog()
	if err != nil {
		return "", "", err
	}
	defer closer()

	logger.Printf("start discovery ip=%s", ip)

	config, err := c.buildSSHClientConfig(auth)
	if err != nil {
		logger.Printf("ssh config error: %v", err)
		return "", logFile, err
	}

	address := net.JoinHostPort(ip, strconv.Itoa(c.port))
	logger.Printf("dial ssh address=%s user=%s", address, auth.Login)

	client, err := c.dialSSH(ctx, address, config)
	if err != nil {
		logger.Printf("ssh dial failed: %v", err)
		return "", logFile, err
	}
	defer client.Close()
	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-ctx.Done():
			_ = client.Close()
		case <-done:
		}
	}()

	logger.Printf("ssh connected")
	session, err := client.NewSession()
	if err != nil {
		logger.Printf("ssh session failed: %v", err)
		return "", logFile, err
	}
	defer session.Close()

	const command = "cat /etc/os-release"
	logger.Printf("exec command=%q", command)
	output, err := session.CombinedOutput(command)
	if err != nil {
		logger.Printf("command failed: %v", err)
		logger.Printf("command output:\n%s", bytes.TrimSpace(output))
		return "", logFile, fmt.Errorf("ssh command failed: %w", err)
	}

	facts := string(bytes.TrimSpace(output))
	logger.Printf("command output:\n%s", facts)
	logger.Printf("done discovery ip=%s", ip)

	return facts, logFile, nil
}

// buildSSHClientConfig строит SSH-конфигурацию по auth и доверенным ключам; возвращает конфигурацию либо ошибку.
func (c *SSHFactsCollector) buildSSHClientConfig(auth SSHAuth) (*ssh.ClientConfig, error) {
	if auth.Login == "" {
		return nil, fmt.Errorf("missing ssh login in hosts file")
	}
	if auth.Password == "" && auth.Key == "" {
		return nil, fmt.Errorf("missing ssh password or key in hosts file")
	}

	authMethods := []ssh.AuthMethod{}
	if auth.Password != "" {
		authMethods = append(authMethods, ssh.Password(auth.Password))
	}
	if auth.Key != "" {
		signer, err := loadPrivateKeySigner(auth.Key)
		if err != nil {
			return nil, fmt.Errorf("failed to load ssh key: %w", err)
		}
		authMethods = append(authMethods, ssh.PublicKeys(signer))
	}

	hostKeyCallback, err := knownhosts.New(c.knownHosts)
	if err != nil {
		return nil, fmt.Errorf("проверка ключей SSH: настройте доверенный файл %s: %w", c.knownHosts, err)
	}
	config := &ssh.ClientConfig{
		User:            auth.Login,
		Auth:            authMethods,
		HostKeyCallback: hostKeyCallback,
		Timeout:         c.timeout,
	}

	return config, nil
}

// dialSSH подключается к address с config и ограничениями ctx; возвращает SSH-клиент либо ошибку.
func (c *SSHFactsCollector) dialSSH(ctx context.Context, address string, config *ssh.ClientConfig) (*ssh.Client, error) {
	dialer := &net.Dialer{Timeout: c.timeout}
	rawConn, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		return nil, err
	}

	deadline := time.Now().Add(c.timeout)
	if ctxDeadline, ok := ctx.Deadline(); ok && ctxDeadline.Before(deadline) {
		deadline = ctxDeadline
	}
	if err := rawConn.SetDeadline(deadline); err != nil {
		rawConn.Close()
		return nil, err
	}
	conn, chans, reqs, err := ssh.NewClientConn(rawConn, address, config)
	if err != nil {
		_ = rawConn.Close()
		return nil, err
	}

	return ssh.NewClient(conn, chans, reqs), nil
}

// openLog создаёт журнал; возвращает его путь, логгер, функцию закрытия и ошибку; параметров нет.
func (c *SSHFactsCollector) openLog() (string, *log.Logger, func(), error) {
	if err := os.MkdirAll(c.logDir, 0700); err != nil {
		return "", nil, nil, err
	}

	filename := fmt.Sprintf("discover_%s.log", c.now().Format("20060102150405.000000000"))
	fullPath := filepath.Join(c.logDir, filename)

	file, err := os.OpenFile(fullPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return "", nil, nil, err
	}

	logger := log.New(file, "", log.LstdFlags)
	closer := func() {
		_ = file.Close()
	}

	return fullPath, logger, closer, nil
}

// loadPrivateKeySigner читает закрытый ключ из path; возвращает SSH-подписант либо ошибку.
func loadPrivateKeySigner(path string) (ssh.Signer, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	return ssh.ParsePrivateKey(raw)
}
