package filestore

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
)

// ReadJSON читает JSON из path в out; поддерживает BOM и возвращает ошибку чтения или декодирования.
func ReadJSON(path string, out interface{}) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	// Допускается BOM UTF-8 после редактирования файла инструментами Windows.
	raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})

	return json.Unmarshal(raw, out)
}

// WriteJSON атомарно заменяет path сериализованным payload; возвращает ошибку, сохраняя прежний файл.
func WriteJSON(path string, payload interface{}) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}

	raw, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return err
	}

	file, err := os.CreateTemp(filepath.Dir(path), ".json-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if _, err := file.Write(raw); err != nil {
		file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}
