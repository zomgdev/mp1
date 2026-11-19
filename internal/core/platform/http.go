package platform

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// NewMux создаёт маршруты здоровья и метаданных включённых модулей; прикладные маршруты добавляет cmd.
func NewMux(m *Manifest) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		if !GetOnly(w, r) {
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_, _ = w.Write([]byte("{\"status\":\"ok\"}\n"))
	})
	mux.HandleFunc("/api/core/modules", func(w http.ResponseWriter, r *http.Request) {
		if !GetOnly(w, r) {
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(m.Enabled())
	})
	return mux
}

// GetOnly разрешает только GET, иначе отправляет 405 с заголовком Allow и возвращает false.
func GetOnly(w http.ResponseWriter, r *http.Request) bool {
	if r.Method == http.MethodGet {
		return true
	}
	w.Header().Set("Allow", http.MethodGet)
	http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	return false
}

// Static обслуживает только обычные файлы root, без листинга, символьных ссылок и скрытых файлов.
// Внешние URL оболочки остаются прежними; расширения доступны только при наличии включённого владельца в m.
func Static(root string, m *Manifest) http.Handler {
	allowed := map[string]bool{}
	for _, mod := range m.Enabled() {
		allowed[mod.ID] = true
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api" || strings.HasPrefix(r.URL.Path, "/api/") {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if name == "" {
			name = "index.html"
		}
		if strings.HasPrefix(name, "api/") || name == "api" {
			http.NotFound(w, r)
			return
		}
		if strings.HasPrefix(name, "modules/extensions/") {
			parts := strings.Split(name, "/")
			if len(parts) < 4 || !allowed[parts[2]] {
				http.NotFound(w, r)
				return
			}
		} else if !strings.HasPrefix(name, "modules/core/") && !strings.HasPrefix(name, "shared/") {
			name = "shell/" + name
		}
		if !fs.ValidPath(name) {
			http.NotFound(w, r)
			return
		}
		current := root
		for _, part := range strings.Split(name, "/") {
			if strings.HasPrefix(part, ".") {
				http.NotFound(w, r)
				return
			}
			current = filepath.Join(current, part)
			info, err := os.Lstat(current)
			if err != nil || info.Mode()&os.ModeSymlink != 0 {
				http.NotFound(w, r)
				return
			}
		}
		file, err := os.Open(current)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer file.Close()
		info, err := file.Stat()
		if err != nil || !info.Mode().IsRegular() {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		http.ServeContent(w, r, info.Name(), info.ModTime(), file)
	})
}
