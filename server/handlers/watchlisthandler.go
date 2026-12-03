package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/Soesah/watchlist.lostmarbles.nl/api/models"
	"github.com/Soesah/watchlist.lostmarbles.nl/api/watchlist"
	"github.com/Soesah/watchlist.lostmarbles.nl/server/httpext"
	"github.com/go-chi/chi/v5"
)

// WATCHED is a keyword
const WATCHED = "watched"

type WatchlistHandler struct {
	service *watchlist.Service
}

func NewWatchlistHandler(service *watchlist.Service) *WatchlistHandler {
	return &WatchlistHandler{service: service}
}

// GetList gets the whole watchlist
func (h *WatchlistHandler) GetList(w http.ResponseWriter, r *http.Request) {
	list, err := h.service.GetWatchList(r.Context())

	if err != nil {
		httpext.AbortAPI(w, err.Error(), http.StatusInternalServerError)
		return
	}

	httpext.JSON(w, list)
}

// ToggleItemWatched toggles an item's watched property
func (h *WatchlistHandler) ToggleItemWatched(w http.ResponseWriter, r *http.Request) {
	itemType := chi.URLParam(r, "type")
	imdbID := chi.URLParam(r, "imdbID")

	item, watched, err := h.service.ToggleItemWatched(itemType, imdbID, r.Context())

	if err != nil {
		httpext.AbortAPI(w, err.Error(), http.StatusInternalServerError)
		return
	}
	message := "Toggled " + itemType + " to " + watched

	httpext.SuccessDataAPI(w, message, item)
}

// ToggleSeriesWatched toggles an entire series to watched
func (h *WatchlistHandler) ToggleSeriesWatched(w http.ResponseWriter, r *http.Request) {
	imdbID := chi.URLParam(r, "imdbID")
	set := chi.URLParam(r, "watched") == WATCHED

	series, watched, err := h.service.ToggleSeriesWatched(imdbID, set, r.Context())

	if err != nil {
		httpext.AbortAPI(w, err.Error(), http.StatusInternalServerError)
		return
	}
	message := "Toggled series to " + watched

	httpext.SuccessDataAPI(w, message, series)

}

// ToggleSeasonWatched toggles an entire season to watched
func (h *WatchlistHandler) ToggleSeasonWatched(w http.ResponseWriter, r *http.Request) {
	imdbID := chi.URLParam(r, "imdbID")
	nr := chi.URLParam(r, "seasonNr")
	set := chi.URLParam(r, "watched") == WATCHED

	seasonNr, err := strconv.ParseInt(nr, 10, 64)
	if err != nil || seasonNr < 0 {
		httpext.AbortAPI(w, "Invalid season number", http.StatusBadRequest)
		return
	}

	series, watched, err := h.service.ToggleSeasonWatched(imdbID, int64(seasonNr), set, r.Context())

	if err != nil {
		httpext.AbortAPI(w, err.Error(), http.StatusInternalServerError)
		return
	}
	message := "Toggled season to " + watched

	httpext.SuccessDataAPI(w, message, series)
}

// ToggleEpisodeWatched toggles an episode to watched
func (h *WatchlistHandler) ToggleEpisodeWatched(w http.ResponseWriter, r *http.Request) {
	imdbID := chi.URLParam(r, "imdbID")
	sNr := chi.URLParam(r, "seasonNr")
	eNr := chi.URLParam(r, "episodeNr")

	seasonNr, err := strconv.ParseInt(sNr, 10, 64)
	if err != nil || seasonNr < 0 {
		httpext.AbortAPI(w, "Invalid season number", http.StatusBadRequest)
		return
	}
	episodeNr, err := strconv.ParseInt(eNr, 10, 64)
	if err != nil || episodeNr < 1 {
		httpext.AbortAPI(w, "Invalid episode number", http.StatusBadRequest)
		return
	}

	series, watched, err := h.service.ToggleEpisodeWatched(imdbID, int64(seasonNr), int64(episodeNr), r.Context())

	if err != nil {
		httpext.AbortAPI(w, err.Error(), http.StatusInternalServerError)
		return
	}

	message := "Toggled episode to " + watched

	httpext.SuccessDataAPI(w, message, series)
}

// AddMovie is used to add a movie
func (h *WatchlistHandler) AddMovie(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	var data models.Movie
	err := decoder.Decode(&data)

	if err != nil {
		httpext.AbortAPI(w, err.Error(), http.StatusBadRequest)
		return
	}

	movie, err := h.service.AddMovie(data, r.Context())

	if err != nil {
		httpext.AbortAPI(w, err.Error(), http.StatusBadRequest)
		return
	}

	httpext.SuccessDataAPI(w, "'"+movie.Title+"' added succesfully", movie)
}

// AddSeries is used to add a series
func (h *WatchlistHandler) AddSeries(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	var data models.Series
	err := decoder.Decode(&data)

	if err != nil {
		httpext.AbortAPI(w, err.Error(), http.StatusBadRequest)
		return
	}

	series, err := h.service.AddSeries(data, r.Context())

	if err != nil {
		httpext.AbortAPI(w, err.Error(), http.StatusBadRequest)
		return
	}

	httpext.SuccessDataAPI(w, "'"+series.Title+"' added succesfully", series)
}

// AddDocumentary is used to add a documentary
func (h *WatchlistHandler) AddDocumentary(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	var data models.Documentary
	err := decoder.Decode(&data)

	if err != nil {
		httpext.AbortAPI(w, err.Error(), http.StatusBadRequest)
		return
	}

	documentary, err := h.service.AddDocumentary(data, r.Context())

	if err != nil {
		httpext.AbortAPI(w, err.Error(), http.StatusBadRequest)
		return
	}

	httpext.SuccessDataAPI(w, "'"+documentary.Title+"' added succesfully", documentary)
}

// AddGame is used to add a game
func (h *WatchlistHandler) AddGame(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	var data models.Game
	err := decoder.Decode(&data)

	if err != nil {
		httpext.AbortAPI(w, err.Error(), http.StatusBadRequest)
		return
	}

	game, err := h.service.AddGame(data, r.Context())

	if err != nil {
		httpext.AbortAPI(w, err.Error(), http.StatusBadRequest)
		return
	}

	httpext.SuccessDataAPI(w, "'"+game.Title+"' added succesfully", game)
}

// AddFranchise is used to add a franchise
func (h *WatchlistHandler) AddFranchise(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	var data models.Franchise
	err := decoder.Decode(&data)

	if err != nil {
		httpext.AbortAPI(w, err.Error(), http.StatusBadRequest)
		return
	}

	franchise, err := h.service.AddFranchise(data, r.Context())

	if err != nil {
		httpext.AbortAPI(w, err.Error(), http.StatusBadRequest)
		return
	}

	httpext.SuccessDataAPI(w, "'"+franchise.Name+"' added succesfully", franchise)
}

// GetMovie returns the Movie
func (h *WatchlistHandler) GetMovie(w http.ResponseWriter, r *http.Request) {
	imdbID := chi.URLParam(r, "imdbID")
	movie, err := h.service.GetMovie(imdbID, r.Context())

	if err != nil {
		httpext.AbortAPI(w, err.Error(), http.StatusNotFound)
		return
	}

	httpext.SuccessDataAPI(w, "Movie found", movie)
}

// GetSeries returns the Series
func (h *WatchlistHandler) GetSeries(w http.ResponseWriter, r *http.Request) {
	imdbID := chi.URLParam(r, "imdbID")
	series, err := h.service.GetSeries(imdbID, r.Context())

	if err != nil {
		httpext.AbortAPI(w, err.Error(), http.StatusNotFound)
		return
	}

	httpext.SuccessDataAPI(w, "Series found", series)
}

// GetDocumentary returns the Documentary
func (h *WatchlistHandler) GetDocumentary(w http.ResponseWriter, r *http.Request) {
	imdbID := chi.URLParam(r, "imdbID")
	documentary, err := h.service.GetDocumentary(imdbID, r.Context())

	if err != nil {
		httpext.AbortAPI(w, err.Error(), http.StatusNotFound)
		return
	}

	httpext.SuccessDataAPI(w, "Documentary found", documentary)
}

// GetGame returns the Game
func (h *WatchlistHandler) GetGame(w http.ResponseWriter, r *http.Request) {
	imdbID := chi.URLParam(r, "imdbID")
	game, err := h.service.GetGame(imdbID, r.Context())

	if err != nil {
		httpext.AbortAPI(w, err.Error(), http.StatusNotFound)
		return
	}

	httpext.SuccessDataAPI(w, "Game found", game)
}

// GetFranchise returns the Franchise
func (h *WatchlistHandler) GetFranchise(w http.ResponseWriter, r *http.Request) {
	imdbID := chi.URLParam(r, "imdbID")
	franchise, err := h.service.GetFranchise(imdbID, r.Context())

	if err != nil {
		httpext.AbortAPI(w, err.Error(), http.StatusNotFound)
		return
	}

	httpext.SuccessDataAPI(w, "Franchise found", franchise)
}

// UpdateMovie is used to updated a movie
func (h *WatchlistHandler) UpdateMovie(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	var data models.Movie
	err := decoder.Decode(&data)

	if err != nil {
		httpext.AbortAPI(w, err.Error(), http.StatusBadRequest)
		return
	}

	movie, err := h.service.UpdateMovie(data, r.Context())

	if err != nil {
		httpext.AbortAPI(w, err.Error(), 500)
		return
	}

	httpext.SuccessDataAPI(w, "'"+movie.Title+"' updated succesfully", movie)
}

// UpdateSeries is used to updated a series
func (h *WatchlistHandler) UpdateSeries(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	var data models.Series
	err := decoder.Decode(&data)

	if err != nil {
		httpext.AbortAPI(w, err.Error(), http.StatusBadRequest)
		return
	}

	series, err := h.service.UpdateSeries(data, r.Context())

	if err != nil {
		httpext.AbortAPI(w, err.Error(), 500)
		return
	}

	httpext.SuccessDataAPI(w, "'"+series.Title+"' updated succesfully", series)
}

// UpdateDocumentary is used to updated a documentary
func (h *WatchlistHandler) UpdateDocumentary(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	var data models.Documentary
	err := decoder.Decode(&data)

	if err != nil {
		httpext.AbortAPI(w, err.Error(), http.StatusBadRequest)
		return
	}

	documentary, err := h.service.UpdateDocumentary(data, r.Context())

	if err != nil {
		httpext.AbortAPI(w, err.Error(), 500)
		return
	}

	httpext.SuccessDataAPI(w, "'"+documentary.Title+"' updated succesfully", documentary)
}

// UpdateGame is used to updated a game
func (h *WatchlistHandler) UpdateGame(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	var data models.Game
	err := decoder.Decode(&data)

	if err != nil {
		httpext.AbortAPI(w, err.Error(), http.StatusBadRequest)
		return
	}

	game, err := h.service.UpdateGame(data, r.Context())

	if err != nil {
		httpext.AbortAPI(w, err.Error(), 500)
		return
	}

	httpext.SuccessDataAPI(w, "'"+game.Title+"' updated succesfully", game)
}

// UpdateFranchise is used to updated a franchise
func (h *WatchlistHandler) UpdateFranchise(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	var data models.Franchise
	err := decoder.Decode(&data)

	if err != nil {
		httpext.AbortAPI(w, err.Error(), http.StatusBadRequest)
		return
	}

	franchise, err := h.service.UpdateFranchise(data, r.Context())

	if err != nil {
		httpext.AbortAPI(w, err.Error(), 500)
		return
	}

	httpext.SuccessDataAPI(w, "'"+franchise.Name+"' updated succesfully", franchise)
}

// DeleteMovie is used to delete a movie
func (h *WatchlistHandler) DeleteMovie(w http.ResponseWriter, r *http.Request) {
	imdbID := chi.URLParam(r, "imdbID")

	err := h.service.DeleteMovie(imdbID, r.Context())

	if err != nil {
		httpext.AbortAPI(w, "Deleting Movie failed", 500)
		return
	}

	httpext.SuccessAPI(w, "Movie deleted succesfully")
}

// DeleteSeries is used to delete a series
func (h *WatchlistHandler) DeleteSeries(w http.ResponseWriter, r *http.Request) {
	imdbID := chi.URLParam(r, "imdbID")

	err := h.service.DeleteSeries(imdbID, r.Context())

	if err != nil {
		httpext.AbortAPI(w, "Deleting Series failed", 500)
		return
	}

	httpext.SuccessAPI(w, "Series deleted succesfully")
}

// DeleteDocumentary is used to delete a documentary
func (h *WatchlistHandler) DeleteDocumentary(w http.ResponseWriter, r *http.Request) {
	imdbID := chi.URLParam(r, "imdbID")

	err := h.service.DeleteDocumentary(imdbID, r.Context())

	if err != nil {
		httpext.AbortAPI(w, "Deleting Documentary failed", 500)
		return
	}

	httpext.SuccessAPI(w, "Documentary deleted succesfully")
}

// DeleteGame is used to delete a game
func (h *WatchlistHandler) DeleteGame(w http.ResponseWriter, r *http.Request) {
	imdbID := chi.URLParam(r, "imdbID")

	err := h.service.DeleteGame(imdbID, r.Context())

	if err != nil {
		httpext.AbortAPI(w, "Deleting Game failed", 500)
		return
	}

	httpext.SuccessAPI(w, "Game deleted succesfully")
}

// DeleteFranchise is used to delete a franchise
func (h *WatchlistHandler) DeleteFranchise(w http.ResponseWriter, r *http.Request) {
	imdbID := chi.URLParam(r, "imdbID")

	err := h.service.DeleteFranchise(imdbID, r.Context())

	if err != nil {
		httpext.AbortAPI(w, "Deleting Franchise failed", 500)
		return
	}

	httpext.SuccessAPI(w, "Franchise deleted succesfully")
}
