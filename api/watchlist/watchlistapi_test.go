package watchlist

import (
	"context"
	"errors"
	"testing"

	"github.com/Soesah/watchlist.lostmarbles.nl/api/models"
	"github.com/Soesah/watchlist.lostmarbles.nl/api/storage"
)

func localStorage(t *testing.T) (*Service, storage.Store, context.Context) {
	t.Helper()
	store := storage.NewFileStore(t.TempDir())
	return NewService(store), store, context.Background()
}

func TestDeletingFinalItems(t *testing.T) {
	s, store, ctx := localStorage(t)
	for _, tc := range []struct {
		file   string
		delete func(string, context.Context) error
	}{
		{"movies", s.DeleteMovie}, {"series", s.DeleteSeries},
		{"documentaries", s.DeleteDocumentary}, {"games", s.DeleteGame},
		{"franchises", s.DeleteFranchise},
	} {
		if err := store.Put(ctx, tc.file, []byte(`[{"imdbID":"one","title":"One","name":"One"}]`)); err != nil {
			t.Fatal(err)
		}
		if err := tc.delete("one", ctx); err != nil {
			t.Fatalf("%s: %v", tc.file, err)
		}
		data, err := store.Get(ctx, tc.file)
		if err != nil || string(data) != "[]" {
			t.Fatalf("%s: %q, %v", tc.file, data, err)
		}
	}
}

func TestSeriesUpdateAndFailedToggles(t *testing.T) {
	s, _, ctx := localStorage(t)
	series := models.Series{ImdbID: "old", Title: "One", Seasons: []models.Season{{Nr: 1, Episodes: []models.Episode{{Nr: 1}}}}}
	if err := s.StoreSeries([]models.Series{series}, ctx); err != nil {
		t.Fatal(err)
	}
	series.ImdbID, series.PreviousImdbID = "new", "old"
	updated, err := s.UpdateSeries(series, ctx)
	if err != nil || updated.PreviousImdbID != "" {
		t.Fatalf("update: %+v, %v", updated, err)
	}
	list, err := s.LoadSeries(ctx)
	if err != nil || len(list) != 1 || list[0].ImdbID != "new" {
		t.Fatalf("stored series: %+v, %v", list, err)
	}
	if _, _, err := s.ToggleSeasonWatched("new", 99, true, ctx); err == nil {
		t.Fatal("missing season accepted")
	}
	if _, _, err := s.ToggleEpisodeWatched("new", 1, 99, ctx); err == nil {
		t.Fatal("missing episode accepted")
	}
}

func TestSeriesTogglesReturnWriteErrors(t *testing.T) {
	s, store, ctx := localStorage(t)
	series := models.Series{ImdbID: "one", Seasons: []models.Season{{Nr: 1, Episodes: []models.Episode{{Nr: 1}}}}}
	if err := s.StoreSeries([]models.Series{series}, ctx); err != nil {
		t.Fatal(err)
	}
	writeErr := errors.New("write rejected")
	s = NewService(failingStore{Store: store, writeErr: writeErr})
	if _, _, err := s.ToggleSeriesWatched("one", true, ctx); !errors.Is(err, writeErr) {
		t.Fatal("series write failure reported as success")
	}
	if _, _, err := s.ToggleSeasonWatched("one", 1, true, ctx); !errors.Is(err, writeErr) {
		t.Fatal("season write failure reported as success")
	}
	if _, _, err := s.ToggleEpisodeWatched("one", 1, 1, ctx); !errors.Is(err, writeErr) {
		t.Fatal("episode write failure reported as success")
	}
}

func TestToggleReturnsItemAndRejectsMissing(t *testing.T) {
	s, _, ctx := localStorage(t)
	if err := s.StoreMovies([]models.Movie{{ImdbID: "one", Title: "One"}}, ctx); err != nil {
		t.Fatal(err)
	}

	item, watched, err := s.ToggleItemWatched("movie", "one", ctx)
	if err != nil || item == nil || watched != "watched" {
		t.Fatalf("toggle: %+v, %s, %v", item, watched, err)
	}
	if _, _, err := s.ToggleItemWatched("movie", "missing", ctx); err == nil {
		t.Fatal("missing movie accepted")
	}
	if _, _, err := s.ToggleItemWatched("unknown", "one", ctx); err == nil {
		t.Fatal("unknown type accepted")
	}
}

type failingStore struct {
	storage.Store
	writeErr error
}

func (s failingStore) Put(context.Context, string, []byte) error {
	return s.writeErr
}

func TestServicesHaveIndependentStoresAndForwardContext(t *testing.T) {
	first, _, ctx := localStorage(t)
	second, _, _ := localStorage(t)
	if err := first.StoreMovies([]models.Movie{{ImdbID: "one"}}, ctx); err != nil {
		t.Fatal(err)
	}
	if err := second.StoreMovies(nil, ctx); err != nil {
		t.Fatal(err)
	}
	movies, err := first.LoadMovies(ctx)
	if err != nil || len(movies) != 1 {
		t.Fatalf("first store: %+v, %v", movies, err)
	}
	movies, err = second.LoadMovies(ctx)
	if err != nil || len(movies) != 0 {
		t.Fatalf("second store: %+v, %v", movies, err)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := first.LoadMovies(canceled); !errors.Is(err, context.Canceled) {
		t.Fatalf("read context not forwarded: %v", err)
	}
	if err := first.StoreMovies(nil, canceled); !errors.Is(err, context.Canceled) {
		t.Fatalf("write context not forwarded: %v", err)
	}
}
