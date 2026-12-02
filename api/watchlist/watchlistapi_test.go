package watchlist

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/Soesah/watchlist.lostmarbles.nl/api/models"
	"github.com/Soesah/watchlist.lostmarbles.nl/api/storage"
	"github.com/Soesah/watchlist.lostmarbles.nl/server/config"
)

func localStorage(t *testing.T) *http.Request {
	t.Helper()
	t.Setenv("ENVIRONMENT", "")
	config.Init()
	t.Chdir(t.TempDir())
	if err := os.Mkdir("data", 0700); err != nil {
		t.Fatal(err)
	}
	return httptest.NewRequest("PUT", "/", nil)
}

func TestDeletingFinalItems(t *testing.T) {
	r := localStorage(t)
	for _, tc := range []struct {
		file   string
		delete func(string, *http.Request) error
	}{
		{"movies", DeleteMovie}, {"series", DeleteSeries},
		{"documentaries", DeleteDocumentary}, {"games", DeleteGame},
		{"franchises", DeleteFranchise},
	} {
		if err := storage.PutFile(tc.file, []byte(`[{"imdbID":"one","title":"One","name":"One"}]`), r); err != nil {
			t.Fatal(err)
		}
		if err := tc.delete("one", r); err != nil {
			t.Fatalf("%s: %v", tc.file, err)
		}
		data, err := storage.GetFile(tc.file, r)
		if err != nil || string(data) != "[]" {
			t.Fatalf("%s: %q, %v", tc.file, data, err)
		}
	}
}

func TestSeriesUpdateAndFailedToggles(t *testing.T) {
	r := localStorage(t)
	series := models.Series{ImdbID: "old", Title: "One", Seasons: []models.Season{{Nr: 1, Episodes: []models.Episode{{Nr: 1}}}}}
	if err := StoreSeries([]models.Series{series}, r); err != nil {
		t.Fatal(err)
	}
	series.ImdbID, series.PreviousImdbID = "new", "old"
	updated, err := UpdateSeries(series, r)
	if err != nil || updated.PreviousImdbID != "" {
		t.Fatalf("update: %+v, %v", updated, err)
	}
	list, err := LoadSeries(r)
	if err != nil || len(list) != 1 || list[0].ImdbID != "new" {
		t.Fatalf("stored series: %+v, %v", list, err)
	}
	if _, _, err := ToggleSeasonWatched("new", 99, true, r); err == nil {
		t.Fatal("missing season accepted")
	}
	if _, _, err := ToggleEpisodeWatched("new", 1, 99, r); err == nil {
		t.Fatal("missing episode accepted")
	}
}

func TestSeriesTogglesReturnWriteErrors(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root bypasses filesystem write permissions")
	}
	r := localStorage(t)
	series := models.Series{ImdbID: "one", Seasons: []models.Season{{Nr: 1, Episodes: []models.Episode{{Nr: 1}}}}}
	if err := StoreSeries([]models.Series{series}, r); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod("data", 0500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chmod("data", 0700); err != nil {
			t.Error(err)
		}
	})
	if _, _, err := ToggleSeriesWatched("one", true, r); err == nil {
		t.Fatal("series write failure reported as success")
	}
	if _, _, err := ToggleSeasonWatched("one", 1, true, r); err == nil {
		t.Fatal("season write failure reported as success")
	}
	if _, _, err := ToggleEpisodeWatched("one", 1, 1, r); err == nil {
		t.Fatal("episode write failure reported as success")
	}
}

func TestToggleReturnsItemAndRejectsMissing(t *testing.T) {
	r := localStorage(t)
	if err := StoreMovies([]models.Movie{{ImdbID: "one", Title: "One"}}, r); err != nil {
		t.Fatal(err)
	}
	item, watched, err := ToggleItemWatched("movie", "one", r)
	if err != nil || item == nil || watched != "watched" {
		t.Fatalf("toggle: %+v, %s, %v", item, watched, err)
	}
	if _, _, err := ToggleItemWatched("movie", "missing", r); err == nil {
		t.Fatal("missing movie accepted")
	}
	if _, _, err := ToggleItemWatched("unknown", "one", r); err == nil {
		t.Fatal("unknown type accepted")
	}
}
