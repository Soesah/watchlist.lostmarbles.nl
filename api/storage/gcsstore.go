package storage

import (
	"context"
	"errors"
	"fmt"
	"io"

	"cloud.google.com/go/storage"
)

// GCSStore reuses a client owned and closed by the caller.
type GCSStore struct {
	bucket *storage.BucketHandle
}

func NewGCSStore(client *storage.Client, bucket string) *GCSStore {
	return &GCSStore{bucket: client.Bucket(bucket)}
}

func (s *GCSStore) Get(ctx context.Context, file string) ([]byte, error) {
	path, err := objectPath(file)
	if err != nil {
		return nil, err
	}
	reader, err := s.bucket.Object(path).NewReader(ctx)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	data, err := io.ReadAll(reader)
	if err := errors.Join(err, reader.Close()); err != nil {
		return nil, err
	}
	return data, nil
}

func (s *GCSStore) Put(ctx context.Context, file string, data []byte) error {
	path, err := objectPath(file)
	if err != nil {
		return err
	}
	writer := s.bucket.Object(path).NewWriter(ctx)
	if _, err := writer.Write(data); err != nil {
		return errors.Join(err, writer.CloseWithError(err))
	}
	return writer.Close()
}
