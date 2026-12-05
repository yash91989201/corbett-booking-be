package storage

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalStorageRoundTrip(t *testing.T) {
	storage, err := NewLocalStorage(t.TempDir())
	if err != nil {
		t.Fatalf("NewLocalStorage() error = %v", err)
	}
	if err := storage.Save("public/avatars/avatar.txt", strings.NewReader("hello")); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	data, err := os.ReadFile(filepath.Join(storage.root, "public", "avatars", "avatar.txt"))
	if err != nil {
		t.Fatalf("read saved file: %v", err)
	}
	if string(data) != "hello" {
		t.Fatalf("saved content = %q", data)
	}
	if storage.URL("public/avatars/avatar.txt") != "/uploads/public/avatars/avatar.txt" {
		t.Fatalf("URL() = %q", storage.URL("public/avatars/avatar.txt"))
	}
	if err := storage.Delete("public/avatars/avatar.txt"); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(storage.root, "public", "avatars", "avatar.txt")); !os.IsNotExist(err) {
		t.Fatalf("deleted file stat error = %v", err)
	}
}

func TestLocalStorageRejectsEscapingPaths(t *testing.T) {
	storage, err := NewLocalStorage(t.TempDir())
	if err != nil {
		t.Fatalf("NewLocalStorage() error = %v", err)
	}
	if err := storage.Save("../escape.txt", strings.NewReader("no")); err == nil {
		t.Fatal("Save() accepted an escaping path")
	}
}
