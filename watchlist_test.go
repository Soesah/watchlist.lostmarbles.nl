package main

import (
	"context"
	"testing"

	"github.com/Soesah/watchlist.lostmarbles.nl/api/storage"
	"github.com/Soesah/watchlist.lostmarbles.nl/server/config"
)

func TestNewStoreSelection(t *testing.T) {
	t.Setenv("STORAGE_EMULATOR_HOST", "http://127.0.0.1:1")
	for _, tc := range []struct {
		name    string
		conf    config.Config
		wantErr bool
	}{
		{"default local", config.Config{}, false},
		{"explicit local in production", config.Config{ENVIRONMENT: "master", StorageBackend: "file"}, false},
		{"default cloud", config.Config{ENVIRONMENT: "master", BucketName: "test-bucket"}, false},
		{"explicit cloud in development", config.Config{StorageBackend: "gcs", BucketName: "test-bucket"}, false},
		{"default cloud needs bucket", config.Config{ENVIRONMENT: "master"}, true},
		{"explicit cloud needs bucket", config.Config{StorageBackend: "gcs"}, true},
		{"invalid backend", config.Config{StorageBackend: "other"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store, closeStore, err := newStore(context.Background(), tc.conf)
			if (err != nil) != tc.wantErr {
				t.Fatalf("newStore error: %v", err)
			}
			if err != nil {
				return
			}
			defer closeStore()
			if tc.conf.BucketName != "" {
				if _, ok := store.(*storage.GCSStore); !ok {
					t.Fatalf("expected GCS store, got %T", store)
				}
			} else if _, ok := store.(*storage.FileStore); !ok {
				t.Fatalf("expected file store, got %T", store)
			}
		})
	}
}
