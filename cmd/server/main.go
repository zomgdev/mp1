// Команда server собирает HTTP-сервер из ядра и включённых компонентов манифеста.
package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"mp01/cmd/internal/bootstrap"
	"mp01/internal/core/platform"
	"mp01/internal/core/platform/legacy"
	"mp01/internal/infrastructure/filestore"
)

// main читает флаги, запускает сервер и завершает процесс при ошибке запуска или работы.
func main() {
	config := flag.String("config", "configs/development.yaml", "путь конфигурации")
	manifest := flag.String("manifest", "", "путь манифеста вместо значения конфигурации")
	address := flag.String("addr", "", "адрес HTTP вместо значения конфигурации")
	flag.Parse()
	if err := run(*config, *manifest, *address); err != nil {
		log.Fatal(err)
	}
}

// run загружает configPath/manifestPath, регистрирует маршруты и обслуживает address до SIGINT/SIGTERM.
// Пустые manifestPath/address сохраняют значения конфигурации; возвращает ошибку запуска или остановки.
func run(configPath, manifestPath, address string) error {
	runtime, err := bootstrap.Load(configPath, manifestPath)
	if err != nil {
		return err
	}
	if err := runtime.Prepare(); err != nil {
		return err
	}
	c := runtime.Config
	if address != "" {
		c.Address = address
	}
	mux := platform.NewMux(runtime.Manifest)
	mux.Handle("/api/tree", legacy.NewTreeHandler(filestore.NewTreeRepository(filepath.Join(c.Paths.Data, "core", "mainmenu.json"))))
	mux.Handle("/api/scheme/current", legacy.NewSchemeHandler(filestore.NewSchemeRepository(filepath.Join(c.Paths.Data, "core", "current_scheme.json")), 1<<20))
	runtime.Registry.RegisterHTTP(runtime.Manifest, mux)
	mux.Handle("/", platform.Static(c.FrontendRoot, runtime.Manifest))
	server := &http.Server{Addr: c.Address, Handler: mux, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 1 << 20}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	stopped := make(chan error, 1)
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		stopped <- server.Shutdown(shutdown)
	}()
	log.Printf("MP01: http://%s, манифест %s", c.Address, c.Manifest)
	err = server.ListenAndServe()
	if !errors.Is(err, http.ErrServerClosed) {
		stop()
		<-stopped
		return err
	}
	return <-stopped
}
