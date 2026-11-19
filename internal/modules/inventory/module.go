// Package inventory предоставляет демонстрационный модуль учёта и сохранённые инструменты Discovery.
package inventory

import (
	"context"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"mp01/internal/core/platform"
	"mp01/internal/core/settings"
	"mp01/internal/infrastructure/filestore"
	"mp01/internal/modules/inventory/discovery"
	"mp01/internal/modules/inventory/handlers"
)

// Prepare создаёт каталог стабильного ID inventory и переносит начальные данные без перезаписи.
func Prepare(c settings.Config) error {
	dir := filepath.Join(c.Paths.Data, "modules", "inventory")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	if c.SeedRoot == "" {
		return nil
	}
	for _, name := range []string{"hosts.json", "discovery_config.json"} {
		if err := filestore.Seed(filepath.Join(c.SeedRoot, "discovery", name), filepath.Join(dir, name)); err != nil {
			return err
		}
	}
	return nil
}

// RegisterHTTP возвращает функцию регистрации статуса и прежних маршрутов Discovery с путями из c.
// Создание обработчиков отложено до вызова функции реестром для включённого модуля.
func RegisterHTTP(c settings.Config) func(*http.ServeMux) {
	return func(mux *http.ServeMux) {
		mux.HandleFunc("/api/inventory/status", func(w http.ResponseWriter, r *http.Request) {
			if !platform.GetOnly(w, r) {
				return
			}
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			_, _ = w.Write([]byte("{\"module\":\"inventory\",\"status\":\"ok\",\"demo\":true}\n"))
		})
		repo := NewDiscoveryHostsRepository(filepath.Join(c.Paths.Data, "modules", "inventory", "hosts.json"))
		port, err := strconv.Atoi(os.Getenv("DISCOVERY_SSH_PORT"))
		if err != nil || port < 1 || port > 65535 {
			port = 22
		}
		collector := discovery.NewSSHFactsCollector(port, 10*time.Second, filepath.Join(c.Paths.Logs, "modules", "inventory"), filepath.Join(c.Paths.Data, "modules", "inventory", "known_hosts"))
		mux.Handle("/api/discovery/hosts", handlers.NewDiscoveryHostsHandler(repo))
		mux.Handle("/api/discovery/facts", handlers.NewDiscoveryHandler(collector, repo, 4096, 20*time.Second))
	}
}

// Heartbeat выполняет демонстрационный такт раз в минуту до отмены ctx; возвращает nil при остановке.
// Задача не читает прикладные данные и не выполняет SSH-запросы.
func Heartbeat(ctx context.Context) error {
	log.Print("inventory.heartbeat: демонстрационная задача запущена")
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			log.Print("inventory.heartbeat: ok")
		}
	}
}
