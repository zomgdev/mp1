package platform

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

// TestStaticIsolation проверяет оболочку, отсутствие листинга, утечки данных и доступ к отключённому frontend.
func TestStaticIsolation(t *testing.T) {
	root := t.TempDir()
	for name, content := range map[string]string{"shell/index.html": "shell", "shared/style.css": "css", "modules/extensions/inventory/index.html": "inventory"} {
		filename := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(filename), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filename, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	secret := filepath.Join(t.TempDir(), "secret")
	if err := os.WriteFile(secret, []byte("secret"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(secret, filepath.Join(root, "shell", "leak")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Dir(secret), filepath.Join(root, "shared", "outside")); err != nil {
		t.Fatal(err)
	}
	for _, enabled := range []bool{true, false} {
		m := &Manifest{Modules: []Module{{ID: "inventory", Enabled: enabled}}}
		handler := Static(root, m)
		for _, tt := range []struct {
			url    string
			status int
		}{
			{"/", 200}, {"/shared/style.css", 200}, {"/shared/", 404}, {"/var/data/security/accounts.json", 404}, {"/platform.yaml", 404}, {"/configs/development.yaml", 404}, {"/api/unknown", 404}, {"/.git/config", 404}, {"/leak", 404}, {"/shared/outside/secret", 404}, {"/modules/extensions/projects/index.html", 404},
		} {
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest("GET", tt.url, nil))
			if response.Code != tt.status {
				t.Errorf("%s: %d, ожидалось %d", tt.url, response.Code, tt.status)
			}
		}
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest("GET", "/modules/extensions/inventory/index.html", nil))
		want := 404
		if enabled {
			want = 200
		}
		if response.Code != want {
			t.Errorf("inventory enabled=%v: %d", enabled, response.Code)
		}
	}
}
