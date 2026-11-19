package platform

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestManifestDependencies проверяет обязательные зависимости, циклы, уникальность и порядок запуска.
func TestManifestDependencies(t *testing.T) {
	tests := []struct {
		name    string
		modules []Module
		want    string
	}{
		{"корректный граф", []Module{{ID: "inventory", Enabled: true, Requires: []string{"core"}}, {ID: "core", Enabled: true}}, ""},
		{"нет зависимости", []Module{{ID: "core", Enabled: true}, {ID: "inventory", Enabled: true, Requires: []string{"missing"}}}, "отсутствует"},
		{"зависимость отключена", []Module{{ID: "core", Enabled: true}, {ID: "store"}, {ID: "inventory", Enabled: true, Requires: []string{"store"}}}, "отключена"},
		{"цикл", []Module{{ID: "core", Enabled: true}, {ID: "a", Enabled: true, Requires: []string{"b"}}, {ID: "b", Enabled: true, Requires: []string{"a"}}}, "a -> b -> a"},
		{"отключённый цикл", []Module{{ID: "core", Enabled: true}, {ID: "a", Requires: []string{"b"}}, {ID: "b", Requires: []string{"a"}}}, "цикл"},
		{"повтор ID", []Module{{ID: "core", Enabled: true}, {ID: "core", Enabled: true}}, "повторный"},
		{"некорректный ID", []Module{{ID: "core", Enabled: true}, {ID: "../escape"}}, "некорректный ID"},
		{"core отключён", []Module{{ID: "core"}}, "core"},
		{"выход frontend", []Module{{ID: "core", Enabled: true}, {ID: "a", Frontend: "frontend/modules/../../var/index.html"}}, "frontend"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := Manifest{Version: 1, Modules: tt.modules}
			err := m.Validate()
			if tt.want != "" {
				if err == nil || !strings.Contains(err.Error(), tt.want) {
					t.Fatalf("ожидалась ошибка %q, получено %v", tt.want, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			enabled := m.Enabled()
			if len(enabled) != 2 || enabled[0].ID != "core" || enabled[1].ID != "inventory" {
				t.Fatalf("неверный порядок: %v", enabled)
			}
		})
	}
}

// TestLoadStrictYAML проверяет стандартный YAML и отказ при опечатках, дублях ключей и лишнем документе.
func TestLoadStrictYAML(t *testing.T) {
	valid := "version: 1\nmodules:\n  - id: 'core'\n    enabled: true # ядро\n    requires: []\n"
	for _, tt := range []struct {
		name, content string
		valid         bool
	}{
		{"корректный", valid, true},
		{"неизвестное поле", valid + "moduls: []\n", false},
		{"два документа", valid + "---\nversion: 1\n", false},
		{"повтор ключа", "version: 1\nversion: 1\nmodules: []\n", false},
		{"неверный тип", strings.Replace(valid, "enabled: true", "enabled: perhaps", 1), false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			filename := filepath.Join(t.TempDir(), "platform.yaml")
			if err := os.WriteFile(filename, []byte(tt.content), 0600); err != nil {
				t.Fatal(err)
			}
			_, err := Load(filename)
			if (err == nil) != tt.valid {
				t.Fatalf("valid=%v, ошибка: %v", tt.valid, err)
			}
		})
	}
}
