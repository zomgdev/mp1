// Package settings загружает конфигурацию путей и процесса без зависимостей от расширений.
package settings

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"go.yaml.in/yaml/v3"
)

// Paths задаёт отдельные корни изменяемых данных, кеша, временных файлов и журналов.
type Paths struct {
	Data  string `yaml:"data"`
	Cache string `yaml:"cache"`
	Tmp   string `yaml:"tmp"`
	Logs  string `yaml:"logs"`
}

// Config содержит адрес HTTP, пути манифеста, фронтенда, исходных данных и рабочих каталогов.
type Config struct {
	Address      string `yaml:"address"`
	Manifest     string `yaml:"manifest"`
	FrontendRoot string `yaml:"frontend_root"`
	SeedRoot     string `yaml:"seed_root"`
	Paths        Paths  `yaml:"paths"`
}

// ReadYAML декодирует единственный документ filename в out; неизвестные поля и лишние документы запрещены.
func ReadYAML(filename string, out any) error {
	raw, err := os.ReadFile(filename)
	if err != nil {
		return fmt.Errorf("чтение %s: %w", filename, err)
	}
	decoder := yaml.NewDecoder(bytes.NewReader(raw))
	decoder.KnownFields(true)
	if err := decoder.Decode(out); err != nil {
		return fmt.Errorf("YAML %s: %w", filename, err)
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return fmt.Errorf("YAML %s: требуется ровно один документ", filename)
	}
	return nil
}

// Load читает filename, разрешая относительные пути от каталога конфигурации; возвращает настройки или ошибку.
func Load(filename string) (Config, error) {
	var c Config
	if err := ReadYAML(filename, &c); err != nil {
		return c, err
	}
	if c.Address == "" {
		return c, errors.New("address не задан")
	}
	base, err := filepath.Abs(filepath.Dir(filename))
	if err != nil {
		return c, err
	}
	for _, value := range []*string{&c.Manifest, &c.FrontendRoot, &c.Paths.Data, &c.Paths.Cache, &c.Paths.Tmp, &c.Paths.Logs} {
		if *value == "" {
			return c, errors.New("в конфигурации обязательны manifest, frontend_root и все paths")
		}
		if !filepath.IsAbs(*value) {
			*value = filepath.Join(base, *value)
		}
	}
	if c.SeedRoot != "" && !filepath.IsAbs(c.SeedRoot) {
		c.SeedRoot = filepath.Join(base, c.SeedRoot)
	}
	front, err := filepath.EvalSymlinks(c.FrontendRoot)
	if err != nil {
		return c, fmt.Errorf("frontend_root: %w", err)
	}
	for _, value := range []string{c.Paths.Data, c.Paths.Cache, c.Paths.Tmp, c.Paths.Logs, c.SeedRoot} {
		if value == "" {
			continue
		}
		resolved, err := resolvePath(value)
		if err != nil {
			return c, err
		}
		if contains(front, resolved) || contains(resolved, front) {
			return c, fmt.Errorf("рабочий каталог %s пересекается с frontend_root", value)
		}
	}
	return c, nil
}

// contains сообщает, находится ли target внутри parent (включая сам parent).
func contains(parent, target string) bool {
	rel, err := filepath.Rel(parent, target)
	return err == nil && rel != ".." && !filepath.IsAbs(rel) && !bytes.HasPrefix([]byte(rel), []byte(".."+string(filepath.Separator)))
}

// resolvePath раскрывает символические ссылки существующей части filename, сохраняя ещё не созданный хвост.
func resolvePath(filename string) (string, error) {
	resolved, err := filepath.EvalSymlinks(filename)
	if err == nil {
		return resolved, nil
	}
	if !os.IsNotExist(err) {
		return "", err
	}
	parent := filepath.Dir(filename)
	if parent == filename {
		return "", err
	}
	base, err := resolvePath(parent)
	if err != nil {
		return "", err
	}
	return filepath.Join(base, filepath.Base(filename)), nil
}
