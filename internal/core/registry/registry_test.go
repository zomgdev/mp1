package registry

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"mp01/internal/core/platform"
)

// TestEnabledComponents проверяет регистрацию маршрутов и запуск задач в обоих состояниях модуля.
func TestEnabledComponents(t *testing.T) {
	for _, enabled := range []bool{true, false} {
		name := "отключён"
		if enabled {
			name = "включён"
		}
		t.Run(name, func(t *testing.T) {
			m := &platform.Manifest{Version: 1, Modules: []platform.Module{{ID: "core", Enabled: true}, {ID: "inventory", Enabled: enabled, Backend: platform.Backend{Server: "inventory.http", Worker: "inventory.job"}, Requires: []string{"core"}}}}
			count := 0
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			r := Registry{
				HTTP: map[string]HTTPComponent{"inventory.http": {ModuleID: "inventory", Register: func(mux *http.ServeMux) {
					count++
					mux.HandleFunc("/api/inventory/status", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
				}}},
				Jobs: map[string]Job{"inventory.job": {ModuleID: "inventory", Run: func(context.Context) error { count++; cancel(); return nil }}},
			}
			if err := r.Validate(m); err != nil {
				t.Fatal(err)
			}
			mux := http.NewServeMux()
			r.RegisterHTTP(m, mux)
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, httptest.NewRequest("GET", "/api/inventory/status", nil))
			want := 404
			if enabled {
				want = 200
			}
			if response.Code != want {
				t.Fatalf("HTTP %d, ожидалось %d", response.Code, want)
			}
			if !enabled {
				cancel()
			}
			if err := r.Run(ctx, m); err != nil {
				t.Fatal(err)
			}
			expected := 0
			if enabled {
				expected = 2
			}
			if count != expected {
				t.Fatalf("вызовов компонентов %d, ожидалось %d", count, expected)
			}
		})
	}
}

// TestUnknownComponent проверяет отказ при неизвестном или принадлежащем другому модулю компоненте.
func TestUnknownComponent(t *testing.T) {
	m := &platform.Manifest{Modules: []platform.Module{{ID: "inventory", Backend: platform.Backend{Server: "unknown"}}}}
	r := Registry{HTTP: map[string]HTTPComponent{"unknown": {ModuleID: "other", Register: func(*http.ServeMux) {}}}}
	if err := r.Validate(m); err == nil {
		t.Fatal("ожидалась ошибка владельца")
	}
	r.HTTP = nil
	if err := r.Validate(m); err == nil {
		t.Fatal("ожидалась ошибка неизвестного компонента")
	}
}

// TestJobFailure проверяет передачу ошибки задачи и завершение worker без зависания.
func TestJobFailure(t *testing.T) {
	expected := errors.New("ошибка задачи")
	m := &platform.Manifest{Modules: []platform.Module{{ID: "inventory", Enabled: true, Backend: platform.Backend{Worker: "job"}}}}
	r := Registry{Jobs: map[string]Job{"job": {ModuleID: "inventory", Run: func(context.Context) error { return expected }}}}
	if err := r.Run(context.Background(), m); !errors.Is(err, expected) {
		t.Fatalf("ошибка %v", err)
	}
}
