package filestore

import "mp01/internal/core/entities"

// TreeRepository читает дерево навигации из JSON-файла path.
type TreeRepository struct {
	path string
}

// NewTreeRepository возвращает файловый репозиторий меню по path без чтения файла.
func NewTreeRepository(path string) *TreeRepository {
	return &TreeRepository{path: path}
}

// Load читает файл репозитория; возвращает модель данных и ошибку чтения/декодирования; параметров нет.
func (r *TreeRepository) Load() (entities.TreeData, error) {
	var treeData entities.TreeData
	if err := ReadJSON(r.path, &treeData); err != nil {
		return nil, err
	}

	return treeData, nil
}
