package legacy

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"mp01/internal/core/entities"
)

// SchemeStore задаёт загрузку Load() → схема, ошибка и сохранение Save(схема) → ошибка.
type SchemeStore interface {
	Load() (entities.Scheme, error)
	Save(entities.Scheme) error
}

// SchemeHandler связывает хранилище схемы с ограничением размера HTTP-запроса.
type SchemeHandler struct {
	store        SchemeStore
	maxBodyBytes int64
}

// NewSchemeHandler возвращает обработчик схемы с хранилищем store и лимитом maxBodyBytes; неположительный лимит заменяется на 1 МиБ.
func NewSchemeHandler(store SchemeStore, maxBodyBytes int64) *SchemeHandler {
	if maxBodyBytes <= 0 {
		maxBodyBytes = 1 << 20
	}

	return &SchemeHandler{
		store:        store,
		maxBodyBytes: maxBodyBytes,
	}
}

// ServeHTTP обрабатывает запрос r, записывает ответ в w и не возвращает значения; неподдерживаемый метод даёт 405.
func (h *SchemeHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.handleGet(w)
	case http.MethodPost:
		h.handlePost(w, r)
	default:
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleGet записывает текущую схему в w, при отсутствии файла — пустую схему; значения не возвращает.
func (h *SchemeHandler) handleGet(w http.ResponseWriter) {
	scheme, err := h.store.Load()
	if err != nil {
		if os.IsNotExist(err) {
			writeJSON(w, http.StatusOK, entities.NewDefaultScheme())
			return
		}

		http.Error(w, fmt.Sprintf("failed to read scheme: %v", err), http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, scheme)
}

// handlePost проверяет JSON запроса r, сохраняет схему и пишет статус в w; значения не возвращает.
func (h *SchemeHandler) handlePost(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, h.maxBodyBytes)
	defer r.Body.Close()

	var payload map[string]interface{}
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&payload); err != nil {
		http.Error(w, "invalid json payload", http.StatusBadRequest)
		return
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		http.Error(w, "invalid json payload", http.StatusBadRequest)
		return
	}

	scheme := entities.NormalizeScheme(payload)
	if err := h.store.Save(scheme); err != nil {
		http.Error(w, fmt.Sprintf("failed to persist scheme: %v", err), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
