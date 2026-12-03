package storage

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	gcs "cloud.google.com/go/storage"
	"google.golang.org/api/option"
)

func TestStorageRejectsPathsAndWritesPrivately(t *testing.T) {
	dir := t.TempDir()
	store := NewFileStore(dir)

	ctx := context.Background()
	for _, name := range []string{"../escape", "/tmp/escape", `..\escape`, "", "unknown"} {
		if err := store.Put(ctx, name, []byte("[]")); err == nil {
			t.Fatalf("accepted write path %q", name)
		}
		if _, err := store.Get(ctx, name); err == nil {
			t.Fatalf("accepted read path %q", name)
		}
	}
	if err := store.Put(ctx, "movies", []byte("[]")); err != nil {
		t.Fatal(err)
	}
	got, err := store.Get(ctx, "movies")
	if err != nil || string(got) != "[]" {
		t.Fatalf("read: %q, %v", got, err)
	}
	info, err := os.Stat(filepath.Join(dir, "movies.json"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm()&0077 != 0 {
		t.Fatalf("world/group accessible: %v", info.Mode())
	}
}

func TestCloudUploadCommitError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "upload rejected", http.StatusBadRequest)
	}))
	defer srv.Close()
	t.Setenv("STORAGE_EMULATOR_HOST", srv.URL)
	client, err := gcs.NewClient(context.Background(), option.WithoutAuthentication())
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	err = NewGCSStore(client, "test-bucket").Put(context.Background(), "movies", []byte("[]"))
	if err == nil || !strings.Contains(err.Error(), "upload rejected") {
		t.Fatalf("upload commit failure not returned: %v", err)
	}
}

func TestCloudStoreReusesClientAndRejectsPaths(t *testing.T) {
	requests := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if r.Method != http.MethodGet || r.URL.Path != "/test-bucket/data/movies.json" {
			t.Errorf("unexpected storage request: %s %s", r.Method, r.URL.Path)
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		w.Write([]byte("[]"))
	}))
	defer srv.Close()
	t.Setenv("STORAGE_EMULATOR_HOST", srv.URL)
	client, err := gcs.NewClient(context.Background(), option.WithoutAuthentication())
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	store := NewGCSStore(client, "test-bucket")
	ctx := context.Background()
	for _, name := range []string{"../escape", "/tmp/escape", `..\escape`, "", "unknown"} {
		if _, err := store.Get(ctx, name); err == nil {
			t.Fatalf("accepted read path %q", name)
		}
		if err := store.Put(ctx, name, []byte("[]")); err == nil {
			t.Fatalf("accepted write path %q", name)
		}
	}
	for range 2 {
		got, err := store.Get(ctx, "movies")
		if err != nil || string(got) != "[]" {
			t.Fatalf("cloud read: %q, %v", got, err)
		}
	}
	if requests != 2 {
		t.Fatalf("invalid names reached storage: %d requests", requests)
	}
}

func TestFileStoreCancellationAndFailedWrite(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	store := NewFileStore(dir)
	if err := store.Put(ctx, "movies", []byte("original")); err != nil {
		t.Fatal(err)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if err := store.Put(canceled, "movies", []byte("replacement")); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled write: %v", err)
	}
	if _, err := store.Get(canceled, "movies"); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled read: %v", err)
	}
	got, err := store.Get(ctx, "movies")
	if err != nil || string(got) != "original" {
		t.Fatalf("canceled write changed contents: %q, %v", got, err)
	}
	// A directory at the destination makes rename fail after the temporary write.
	if err := os.Mkdir(filepath.Join(dir, "series.json"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := store.Put(ctx, "series", []byte("[]")); err == nil {
		t.Fatal("rename failure reported as success")
	}
	leftovers, err := filepath.Glob(filepath.Join(dir, ".watchlist-*"))
	if err != nil || len(leftovers) != 0 {
		t.Fatalf("temporary files remain: %v, %v", leftovers, err)
	}
}
