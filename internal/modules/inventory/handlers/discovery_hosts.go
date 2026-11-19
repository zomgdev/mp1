package handlers

import (
	"fmt"
	"net/http"

	"mp01/internal/modules/inventory/model"
)

// DiscoveryHostsReader задаёт чтение списка хостов: Load() → хосты, ошибка.
type DiscoveryHostsReader interface {
	Load() ([]model.DiscoveryHost, error)
}

// DiscoveryHostsHandler хранит источник списка хостов для публичного HTTP-ответа.
type DiscoveryHostsHandler struct {
	reader DiscoveryHostsReader
}

// discoveryHostPublic содержит только ID, FQDN, IP и Status без учётных данных.
type discoveryHostPublic struct {
	ID     int    `json:"id"`
	FQDN   string `json:"fqdn"`
	IP     string `json:"ip"`
	Status string `json:"status"`
}

// NewDiscoveryHostsHandler возвращает обработчик публичного списка хостов с источником reader.
func NewDiscoveryHostsHandler(reader DiscoveryHostsReader) *DiscoveryHostsHandler {
	return &DiscoveryHostsHandler{reader: reader}
}

// ServeHTTP обрабатывает запрос r, записывает ответ в w и не возвращает значения; неподдерживаемый метод даёт 405.
func (h *DiscoveryHostsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	hosts, err := h.reader.Load()
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to read discovery hosts: %v", err), http.StatusInternalServerError)
		return
	}

	response := make([]discoveryHostPublic, 0, len(hosts))
	for _, host := range hosts {
		response = append(response, discoveryHostPublic{
			ID:     host.ID,
			FQDN:   host.FQDN,
			IP:     host.IP,
			Status: host.Status,
		})
	}

	writeJSON(w, http.StatusOK, response)
}
