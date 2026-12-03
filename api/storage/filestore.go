package storage

import (
	"context"
	"errors"
	"os"
	"path/filepath"
)

// FileStore stores collections in an existing local directory.
type FileStore struct {
	dir string
}

func NewFileStore(dir string) *FileStore {
	return &FileStore{dir: dir}
}

func (s *FileStore) Get(ctx context.Context, file string) ([]byte, error) {
	path, err := objectPath(file)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return os.ReadFile(filepath.Join(s.dir, filepath.Base(path)))
}

func (s *FileStore) Put(ctx context.Context, file string, data []byte) error {
	path, err := objectPath(file)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	// Rename only after a complete write so readers never see partial JSON.
	tmp, err := os.CreateTemp(s.dir, ".watchlist-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, writeErr := tmp.Write(data)
	closeErr := tmp.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), filepath.Join(s.dir, filepath.Base(path)))
}
