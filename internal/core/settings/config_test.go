package settings

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestConfigPaths проверяет разрешение путей и запрет пересечения данных со статикой, включая ссылки.
func TestConfigPaths(t *testing.T) {
	for _, kind := range []string{"relative", "inside", "ancestor", "symlink"} {
		t.Run(kind, func(t *testing.T) {
			root := t.TempDir()
			front := filepath.Join(root, "frontend")
			if err := os.Mkdir(front, 0700); err != nil {
				t.Fatal(err)
			}
			data := "var/data"
			switch kind {
			case "inside":
				data = "frontend/private"
			case "ancestor":
				data = "."
			case "symlink":
				if err := os.Symlink(front, filepath.Join(root, "alias")); err != nil {
					t.Fatal(err)
				}
				data = "alias/private"
			}
			c := Config{Address: "127.0.0.1:8080", Manifest: "platform.yaml", FrontendRoot: "frontend", Paths: Paths{Data: data, Cache: "var/cache", Tmp: "var/tmp", Logs: "var/logs"}}
			raw, err := json.Marshal(map[string]any{"address": c.Address, "manifest": c.Manifest, "frontend_root": c.FrontendRoot, "paths": map[string]string{"data": c.Paths.Data, "cache": c.Paths.Cache, "tmp": c.Paths.Tmp, "logs": c.Paths.Logs}})
			if err != nil {
				t.Fatal(err)
			}
			filename := filepath.Join(root, "config.yaml")
			if err := os.WriteFile(filename, raw, 0600); err != nil {
				t.Fatal(err)
			}
			loaded, err := Load(filename)
			if kind != "relative" {
				if err == nil || !strings.Contains(err.Error(), "пересекается") {
					t.Fatalf("ожидалась ошибка пересечения, получено %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if loaded.Paths.Data != filepath.Join(root, "var/data") || loaded.Manifest != filepath.Join(root, "platform.yaml") {
				t.Fatalf("неверные пути: %+v", loaded)
			}
			if _, err := os.Stat(loaded.Paths.Data); !os.IsNotExist(err) {
				t.Fatal("загрузка конфигурации создала рабочие файлы")
			}
		})
	}
}
