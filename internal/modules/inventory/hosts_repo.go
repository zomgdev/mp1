package inventory

import (
	"mp01/internal/infrastructure/filestore"
	"mp01/internal/modules/inventory/model"
)

// DiscoveryHostsRepository читает список хостов из приватного JSON-файла path.
type DiscoveryHostsRepository struct {
	path string
}

// NewDiscoveryHostsRepository возвращает файловый репозиторий хостов по path без чтения файла.
func NewDiscoveryHostsRepository(path string) *DiscoveryHostsRepository {
	return &DiscoveryHostsRepository{path: path}
}

// Load читает файл репозитория; возвращает модель данных и ошибку чтения/декодирования; параметров нет.
func (r *DiscoveryHostsRepository) Load() ([]model.DiscoveryHost, error) {
	var hosts []model.DiscoveryHost
	if err := filestore.ReadJSON(r.path, &hosts); err != nil {
		return nil, err
	}

	return hosts, nil
}
