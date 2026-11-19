package filestore

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"mp01/internal/core/settings"
)

// Prepare создаёт приватные рабочие каталоги c и копирует начальные файлы без перезаписи существующих данных.
// При пустом SeedRoot создаются только каталоги; ошибка останавливает запуск до открытия HTTP-порта.
func Prepare(c settings.Config) error {
	for _, dir := range []string{
		filepath.Join(c.Paths.Data, "core"), filepath.Join(c.Paths.Data, "security"),
		filepath.Join(c.Paths.Data, "modules"), filepath.Join(c.Paths.Data, "users"),
		filepath.Join(c.Paths.Data, "workspaces"), c.Paths.Cache, c.Paths.Tmp, c.Paths.Logs,
	} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			return err
		}
	}
	if c.SeedRoot == "" {
		return nil
	}
	for _, file := range [][2]string{
		{"front/mainmenu.js", "core/mainmenu.json"},
		{"front/tools/scheme_editor/current_scheme.json", "core/current_scheme.json"},
	} {
		if err := Seed(filepath.Join(c.SeedRoot, file[0]), filepath.Join(c.Paths.Data, file[1])); err != nil {
			return err
		}
	}
	return nil
}

// Seed копирует source в destination с правами 0600 только при отсутствии назначения.
// Существующий файл сохраняется побайтно; отсутствие источника и ошибки ввода-вывода возвращаются вызывающему коду.
func Seed(source, destination string) error {
	if _, err := os.Stat(destination); err == nil {
		return nil
	} else if !os.IsNotExist(err) {
		return err
	}
	in, err := os.Open(source)
	if err != nil {
		return fmt.Errorf("начальные данные %s: %w", source, err)
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(destination), 0700); err != nil {
		return err
	}
	// Сначала готовится полный файл, затем жёсткая ссылка публикует его без перезаписи назначения.
	out, err := os.CreateTemp(filepath.Dir(destination), ".seed-*")
	if err != nil {
		return err
	}
	defer os.Remove(out.Name())
	_, copyErr := io.Copy(out, in)
	closeErr := out.Close()
	if copyErr != nil {
		return copyErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Link(out.Name(), destination); err != nil && !os.IsExist(err) {
		return err
	}
	return nil
}
