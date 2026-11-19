// Package platform описывает манифест и собирает независимые от модулей службы ядра.
package platform

import (
	"errors"
	"fmt"
	"os"
	"path"
	"regexp"
	"strings"

	"mp01/internal/core/settings"
)

// Manifest содержит версию формата и декларации модулей в порядке файла.
type Manifest struct {
	Version int      `yaml:"version"`
	Modules []Module `yaml:"modules"`
}

// Module задаёт стабильный ID, состояние, ресурс интерфейса, компоненты и обязательные зависимости.
type Module struct {
	ID       string   `yaml:"id" json:"id"`
	Enabled  bool     `yaml:"enabled" json:"-"`
	Frontend string   `yaml:"frontend,omitempty" json:"frontend,omitempty"`
	Backend  Backend  `yaml:"backend,omitempty" json:"-"`
	Requires []string `yaml:"requires" json:"-"`
}

// Backend содержит идентификаторы скомпилированных компонентов server и worker.
type Backend struct {
	Server string `yaml:"server,omitempty"`
	Worker string `yaml:"worker,omitempty"`
}

var moduleID = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,63}$`)

// Load читает YAML по filename; возвращает проверенный манифест или ошибку чтения/валидации.
func Load(filename string) (*Manifest, error) {
	var m Manifest
	if err := settings.ReadYAML(filename, &m); err != nil {
		return nil, err
	}
	if err := m.Validate(); err != nil {
		return nil, fmt.Errorf("манифест %s: %w", filename, err)
	}
	return &m, nil
}

// Validate проверяет ID, зависимости всех деклараций, циклы и включённость обязательных модулей.
// Возвращает первую диагностированную ошибку, nil означает корректный граф.
func (m *Manifest) Validate() error {
	if m.Version != 1 {
		return fmt.Errorf("неподдерживаемая версия %d, ожидается 1", m.Version)
	}
	byID := make(map[string]Module, len(m.Modules))
	for _, mod := range m.Modules {
		if !moduleID.MatchString(mod.ID) {
			return fmt.Errorf("некорректный ID модуля %q", mod.ID)
		}
		if _, ok := byID[mod.ID]; ok {
			return fmt.Errorf("повторный ID модуля %q", mod.ID)
		}
		if mod.Frontend != "" && (path.Clean(mod.Frontend) != mod.Frontend || !strings.HasPrefix(mod.Frontend, "frontend/modules/") || strings.ContainsAny(mod.Frontend, "\\?#%") || path.Ext(mod.Frontend) != ".html") {
			return fmt.Errorf("модуль %q: frontend должен быть HTML-файлом внутри frontend/modules/", mod.ID)
		}
		byID[mod.ID] = mod
	}
	if core, ok := byID["core"]; !ok || !core.Enabled {
		return errors.New("обязательный модуль core отсутствует или отключён")
	}
	for _, mod := range m.Modules {
		seen := map[string]bool{}
		for _, dep := range mod.Requires {
			if seen[dep] {
				return fmt.Errorf("модуль %q: повторная зависимость %q", mod.ID, dep)
			}
			seen[dep] = true
			target, ok := byID[dep]
			if !ok {
				return fmt.Errorf("модуль %q: обязательная зависимость %q отсутствует", mod.ID, dep)
			}
			if mod.Enabled && !target.Enabled {
				return fmt.Errorf("модуль %q: обязательная зависимость %q отключена", mod.ID, dep)
			}
		}
	}
	state := map[string]int{}
	var visit func(string, []string) error
	visit = func(id string, stack []string) error {
		if state[id] == 1 {
			return fmt.Errorf("цикл зависимостей: %s", strings.Join(append(stack, id), " -> "))
		}
		if state[id] == 2 {
			return nil
		}
		state[id] = 1
		for _, dep := range byID[id].Requires {
			if err := visit(dep, append(stack, id)); err != nil {
				return err
			}
		}
		state[id] = 2
		return nil
	}
	for _, mod := range m.Modules {
		if err := visit(mod.ID, nil); err != nil {
			return err
		}
	}
	return nil
}

// Enabled возвращает только включённые модули в порядке зависимостей перед потребителями.
// Вызывается после Validate; результат не изменяет исходный манифест.
func (m *Manifest) Enabled() []Module {
	byID := map[string]Module{}
	for _, mod := range m.Modules {
		byID[mod.ID] = mod
	}
	seen := map[string]bool{}
	result := []Module{}
	var add func(string)
	add = func(id string) {
		mod := byID[id]
		if seen[id] || !mod.Enabled {
			return
		}
		seen[id] = true
		for _, dep := range mod.Requires {
			add(dep)
		}
		result = append(result, mod)
	}
	for _, mod := range m.Modules {
		add(mod.ID)
	}
	return result
}

// CheckFrontend проверяет наличие точек входа включённых модулей относительно frontendRoot.
func (m *Manifest) CheckFrontend(frontendRoot string) error {
	for _, mod := range m.Enabled() {
		if mod.Frontend == "" {
			continue
		}
		filename := frontendRoot + "/" + strings.TrimPrefix(mod.Frontend, "frontend/")
		info, err := os.Stat(filename)
		if err != nil {
			return fmt.Errorf("модуль %q, точка входа %s: %w", mod.ID, filename, err)
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("модуль %q: точка входа не является файлом", mod.ID)
		}
	}
	return nil
}
