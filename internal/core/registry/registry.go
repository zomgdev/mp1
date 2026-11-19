// Package registry связывает декларации манифеста с заранее скомпилированными компонентами.
package registry

import (
	"context"
	"fmt"
	"net/http"
	"sync"

	"mp01/internal/core/platform"
)

// HTTPComponent содержит владельца и функцию регистрации маршрутов на переданном mux.
type HTTPComponent struct {
	ModuleID string
	Register func(*http.ServeMux)
}

// Job содержит владельца и фоновую задачу, завершающуюся при отмене контекста.
type Job struct {
	ModuleID string
	Run      func(context.Context) error
}

// Registry хранит идентификаторы HTTP-компонентов и задач; заполняется только в cmd.
type Registry struct {
	HTTP map[string]HTTPComponent
	Jobs map[string]Job
}

// Validate проверяет привязки всех объявленных компонентов к владельцам и функциям реализации.
// m должен пройти platform.Validate; неизвестный компонент возвращается как понятная ошибка запуска.
func (r Registry) Validate(m *platform.Manifest) error {
	for _, mod := range m.Modules {
		if id := mod.Backend.Server; id != "" {
			component, ok := r.HTTP[id]
			if !ok || component.ModuleID != mod.ID || component.Register == nil {
				return fmt.Errorf("модуль %q: неизвестный server-компонент %q", mod.ID, id)
			}
		}
		if id := mod.Backend.Worker; id != "" {
			job, ok := r.Jobs[id]
			if !ok || job.ModuleID != mod.ID || job.Run == nil {
				return fmt.Errorf("модуль %q: неизвестный worker-компонент %q", mod.ID, id)
			}
		}
	}
	return nil
}

// RegisterHTTP добавляет маршруты только включённых модулей в mux после успешного Validate.
func (r Registry) RegisterHTTP(m *platform.Manifest, mux *http.ServeMux) {
	for _, mod := range m.Enabled() {
		if id := mod.Backend.Server; id != "" {
			r.HTTP[id].Register(mux)
		}
	}
}

// Run запускает задачи включённых модулей параллельно; при ошибке отменяет остальные и ожидает завершения.
// Возвращает первую ошибку задачи либо nil после штатной отмены родительского ctx.
func (r Registry) Run(ctx context.Context, m *platform.Manifest) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var group sync.WaitGroup
	errors := make(chan error, len(m.Modules))
	for _, mod := range m.Enabled() {
		id := mod.Backend.Worker
		if id == "" {
			continue
		}
		job := r.Jobs[id]
		group.Add(1)
		go func(id string, job Job) {
			defer group.Done()
			if err := job.Run(ctx); err != nil && ctx.Err() == nil {
				errors <- fmt.Errorf("задача %s: %w", id, err)
				cancel()
			}
		}(id, job)
	}
	<-ctx.Done()
	group.Wait()
	close(errors)
	for err := range errors {
		return err
	}
	return nil
}
