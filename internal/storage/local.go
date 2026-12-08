package storage

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// LocalStorage writes files under one directory for local development.
// Production uses S3-compatible storage.
type LocalStorage struct {
	root string
}

func NewLocalStorage(root string) (*LocalStorage, error) {
	absolute, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("resolve local storage directory: %w", err)
	}
	if err := os.MkdirAll(absolute, 0o755); err != nil {
		return nil, fmt.Errorf("create local storage directory: %w", err)
	}
	return &LocalStorage{root: absolute}, nil
}

func (s *LocalStorage) Save(path string, file io.Reader) error {
	target, err := s.path(path)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return fmt.Errorf("create local storage folder: %w", err)
	}
	output, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return fmt.Errorf("create local storage file: %w", err)
	}
	defer output.Close()
	if _, err := io.Copy(output, file); err != nil {
		return fmt.Errorf("write local storage file: %w", err)
	}
	return nil
}

// Open reads a stored file. Local storage keeps every key under root.
func (s *LocalStorage) Open(path string) (io.ReadCloser, error) {
	target, err := s.path(path)
	if err != nil {
		return nil, err
	}
	file, err := os.Open(target)
	if err != nil {
		return nil, fmt.Errorf("open local storage file: %w", err)
	}
	return file, nil
}

func (s *LocalStorage) Delete(path string) error {
	target, err := s.path(path)
	if err != nil {
		return err
	}
	if err := os.Remove(target); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func (s *LocalStorage) URL(path string) string {
	return "/uploads/" + strings.TrimPrefix(filepath.ToSlash(path), "/")
}

// path keeps every storage key inside the local root.
func (s *LocalStorage) path(path string) (string, error) {
	target := filepath.Join(s.root, filepath.FromSlash(strings.TrimPrefix(path, "/")))
	relative, err := filepath.Rel(s.root, target)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(os.PathSeparator)) {
		return "", fmt.Errorf("storage path escapes local root: %q", path)
	}
	return target, nil
}
