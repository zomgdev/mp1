// Package bootstrap собирает конкретные зависимости команд, сохраняя ядро независимым от модулей.
package bootstrap

import (
	"fmt"
	"os"
	"path/filepath"

	"mp01/internal/core/platform"
	"mp01/internal/core/registry"
	"mp01/internal/core/settings"
	"mp01/internal/infrastructure/filestore"
	"mp01/internal/modules/inventory"
)

// Runtime объединяет проверенную конфигурацию, манифест и реестр скомпилированных компонентов.
type Runtime struct {
	Config   settings.Config
	Manifest *platform.Manifest
	Registry registry.Registry
}

// Load собирает зависимости по configPath; непустой manifestPath переопределяет путь из конфигурации.
// Ничего не создаёт на диске; возвращает готовую сборку либо ошибку конфигурации/манифеста.
func Load(configPath, manifestPath string) (*Runtime, error) {
	c, err := settings.Load(configPath)
	if err != nil {
		return nil, err
	}
	if manifestPath != "" {
		c.Manifest = manifestPath
	}
	m, err := platform.Load(c.Manifest)
	if err != nil {
		return nil, err
	}
	r := registry.Registry{
		HTTP: map[string]registry.HTTPComponent{"inventory.http": {ModuleID: "inventory", Register: inventory.RegisterHTTP(c)}},
		Jobs: map[string]registry.Job{"inventory.heartbeat": {ModuleID: "inventory", Run: inventory.Heartbeat}},
	}
	if err := r.Validate(m); err != nil {
		return nil, err
	}
	if err := m.CheckFrontend(c.FrontendRoot); err != nil {
		return nil, err
	}
	info, err := os.Stat(filepath.Join(c.FrontendRoot, "shell", "index.html"))
	if err != nil {
		return nil, fmt.Errorf("оболочка frontend/shell/index.html: %w", err)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("оболочка не является обычным файлом")
	}
	return &Runtime{Config: c, Manifest: m, Registry: r}, nil
}

// Prepare создаёт рабочие каталоги и начальные данные; отключённый inventory не инициализируется.
func (r *Runtime) Prepare() error {
	if err := filestore.Prepare(r.Config); err != nil {
		return err
	}
	for _, mod := range r.Manifest.Enabled() {
		if mod.ID == "inventory" {
			return inventory.Prepare(r.Config)
		}
	}
	return nil
}
