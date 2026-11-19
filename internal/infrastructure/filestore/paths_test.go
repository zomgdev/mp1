package filestore

import (
	"os"
	"path/filepath"
	"testing"
)

// TestSeedPreservesExisting проверяет, что повторная инициализация не заменяет пользовательские данные.
func TestSeedPreservesExisting(t *testing.T) {
	dir := t.TempDir()
	source, destination := filepath.Join(dir, "source"), filepath.Join(dir, "data", "current.json")
	if err := os.WriteFile(source, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := Seed(source, destination); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(destination, []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := Seed(source, destination); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(destination)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != "changed" {
		t.Fatal("пользовательские данные перезаписаны")
	}
}
