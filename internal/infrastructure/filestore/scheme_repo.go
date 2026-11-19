package filestore

import "mp01/internal/core/entities"

// SchemeRepository загружает и атомарно сохраняет прежнюю схему в файле path.
type SchemeRepository struct {
	path string
}

// NewSchemeRepository возвращает файловый репозиторий схемы по path без чтения файла.
func NewSchemeRepository(path string) *SchemeRepository {
	return &SchemeRepository{path: path}
}

// Load читает файл репозитория; возвращает модель данных и ошибку чтения/декодирования; параметров нет.
func (r *SchemeRepository) Load() (entities.Scheme, error) {
	var raw map[string]interface{}
	if err := ReadJSON(r.path, &raw); err != nil {
		return entities.Scheme{}, err
	}

	return entities.NormalizeScheme(raw), nil
}

// Save атомарно сохраняет scheme в файле репозитория; возвращает ошибку записи либо nil.
func (r *SchemeRepository) Save(scheme entities.Scheme) error {
	return WriteJSON(r.path, scheme)
}
