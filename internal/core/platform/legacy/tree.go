package legacy

import (
	"fmt"
	"net/http"

	"mp01/internal/core/entities"
)

// TreeReader задаёт чтение дерева: Load() → дерево, ошибка.
type TreeReader interface {
	Load() (entities.TreeData, error)
}

// TreeHandler содержит источник дерева для HTTP-обработчика.
type TreeHandler struct {
	treeReader TreeReader
}

// NewTreeHandler возвращает HTTP-обработчик меню с источником treeReader.
func NewTreeHandler(treeReader TreeReader) *TreeHandler {
	return &TreeHandler{treeReader: treeReader}
}

// ServeHTTP обрабатывает запрос r, записывает ответ в w и не возвращает значения; неподдерживаемый метод даёт 405.
func (h *TreeHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	treeData, err := h.treeReader.Load()
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to read tree data: %v", err), http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, treeData)
}
