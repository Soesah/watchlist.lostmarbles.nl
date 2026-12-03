package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Soesah/watchlist.lostmarbles.nl/api/storage"
	"github.com/Soesah/watchlist.lostmarbles.nl/api/watchlist"
)

func TestWatchlistHandlerUsesInjectedStoreAndRequestContext(t *testing.T) {
	store := storage.NewFileStore(t.TempDir())
	for _, name := range []string{"movies", "series", "documentaries", "games", "franchises"} {
		if err := store.Put(context.Background(), name, []byte("[]")); err != nil {
			t.Fatal(err)
		}
	}
	handler := NewWatchlistHandler(watchlist.NewService(store))
	request := httptest.NewRequest(http.MethodGet, "/api/list", nil)
	response := httptest.NewRecorder()
	handler.GetList(response, request)
	if response.Code != http.StatusOK || strings.TrimSpace(response.Body.String()) != "[]" {
		t.Fatalf("list response: %d %s", response.Code, response.Body)
	}
	ctx, cancel := context.WithCancel(request.Context())
	cancel()
	response = httptest.NewRecorder()
	handler.GetList(response, request.WithContext(ctx))
	if response.Code != http.StatusInternalServerError {
		t.Fatalf("canceled request reported success: %d %s", response.Code, response.Body)
	}
}
