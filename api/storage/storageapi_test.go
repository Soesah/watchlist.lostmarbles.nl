package storage

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Soesah/watchlist.lostmarbles.nl/server/config"
)

func TestStorageRejectsPathsAndWritesPrivately(t *testing.T) {
	t.Setenv("ENVIRONMENT", "")
	config.Init()
	t.Chdir(t.TempDir())
	if err := os.Mkdir("data", 0700); err != nil {
		t.Fatal(err)
	}

	r := httptest.NewRequest("GET", "/", nil)
	for _, name := range []string{"../escape", "/tmp/escape", `..\escape`, "", "unknown"} {
		if err := PutFile(name, []byte("[]"), r); err == nil {
			t.Fatalf("accepted write path %q", name)
		}
		if _, err := GetFile(name, r); err == nil {
			t.Fatalf("accepted read path %q", name)
		}
	}
	if err := PutFile("movies", []byte("[]"), r); err != nil {
		t.Fatal(err)
	}
	got, err := GetFile("movies", r)
	if err != nil || string(got) != "[]" {
		t.Fatalf("read: %q, %v", got, err)
	}
	info, err := os.Stat("data/movies.json")
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm()&0077 != 0 {
		t.Fatalf("world/group accessible: %v", info.Mode())
	}
}

func TestCloudUploadCommitError(t *testing.T) {
	t.Setenv("ENVIRONMENT", "master")
	t.Setenv("CLOUD_STORAGE_BUCKET", "test-bucket")
	config.Init()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "upload rejected", http.StatusBadRequest)
	}))
	defer srv.Close()
	t.Setenv("STORAGE_EMULATOR_HOST", srv.URL)
	credentials := filepath.Join(t.TempDir(), "test-credentials.json")
	// Dummy ADC is parsed locally; the emulator does not send OAuth requests.
	if err := os.WriteFile(credentials, []byte(`{"type":"authorized_user","client_id":"test","client_secret":"test","refresh_token":"test"}`), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOOGLE_APPLICATION_CREDENTIALS", credentials)
	err := PutFile("movies", []byte("[]"), httptest.NewRequest("PUT", "/", nil))
	if err == nil || !strings.Contains(err.Error(), "upload rejected") {
		t.Fatalf("upload commit failure not returned: %v", err)
	}
}
