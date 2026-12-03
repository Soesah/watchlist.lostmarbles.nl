package watchlist

import (
	"context"
	"encoding/json"

	"github.com/Soesah/watchlist.lostmarbles.nl/api/models"
	"github.com/Soesah/watchlist.lostmarbles.nl/api/storage"
)

// Service manages watchlist collections through an injected store.
type Service struct {
	store storage.Store
}

func NewService(store storage.Store) *Service {
	return &Service{store: store}
}

// LoadMovies loads the movies
func (s *Service) LoadMovies(ctx context.Context) ([]models.Movie, error) {
	var movies []models.Movie

	data, err := s.store.Get(ctx, "movies")

	if err != nil {
		return movies, err
	}

	err = json.Unmarshal(data, &movies)

	if err != nil {
		return movies, err
	}

	return movies, nil
}

// StoreMovies stores the movies
func (s *Service) StoreMovies(movies []models.Movie, ctx context.Context) error {

	if movies == nil {
		movies = []models.Movie{}
	}

	data, err := json.MarshalIndent(movies, "", "  ")

	if err != nil {
		return err
	}

	err = s.store.Put(ctx, "movies", data)

	if err != nil {
		return err
	}

	return nil
}

// LoadSeries loads the series
func (s *Service) LoadSeries(ctx context.Context) ([]models.Series, error) {
	var series []models.Series

	data, err := s.store.Get(ctx, "series")

	if err != nil {
		return series, err
	}

	err = json.Unmarshal(data, &series)

	if err != nil {
		return series, err
	}

	return series, nil
}

// StoreSeries stores the series
func (s *Service) StoreSeries(series []models.Series, ctx context.Context) error {

	if series == nil {
		series = []models.Series{}
	}

	data, err := json.MarshalIndent(series, "", "  ")

	if err != nil {
		return err
	}

	err = s.store.Put(ctx, "series", data)

	if err != nil {
		return err
	}

	return nil
}

// LoadDocumentaries loads the documentaries
func (s *Service) LoadDocumentaries(ctx context.Context) ([]models.Documentary, error) {
	var documentaries []models.Documentary

	data, err := s.store.Get(ctx, "documentaries")

	if err != nil {
		return documentaries, err
	}

	err = json.Unmarshal(data, &documentaries)

	if err != nil {
		return documentaries, err
	}

	return documentaries, nil
}

// StoreDocumentaries stores the documentaries
func (s *Service) StoreDocumentaries(documentaries []models.Documentary, ctx context.Context) error {

	if documentaries == nil {
		documentaries = []models.Documentary{}
	}

	data, err := json.MarshalIndent(documentaries, "", "  ")

	if err != nil {
		return err
	}

	err = s.store.Put(ctx, "documentaries", data)

	if err != nil {
		return err
	}

	return nil
}

// LoadGames loads the movies
func (s *Service) LoadGames(ctx context.Context) ([]models.Game, error) {
	var games []models.Game

	data, err := s.store.Get(ctx, "games")

	if err != nil {
		return games, err
	}

	err = json.Unmarshal(data, &games)

	if err != nil {
		return games, err
	}

	return games, nil
}

// StoreGames stores the games
func (s *Service) StoreGames(games []models.Game, ctx context.Context) error {

	if games == nil {
		games = []models.Game{}
	}

	data, err := json.MarshalIndent(games, "", "  ")

	if err != nil {
		return err
	}

	err = s.store.Put(ctx, "games", data)

	if err != nil {
		return err
	}

	return nil
}

// LoadFranchises loads the movies
func (s *Service) LoadFranchises(ctx context.Context) ([]models.Franchise, error) {
	var franchises []models.Franchise

	data, err := s.store.Get(ctx, "franchises")

	if err != nil {
		return franchises, err
	}

	err = json.Unmarshal(data, &franchises)

	if err != nil {
		return franchises, err
	}

	return franchises, nil
}

// StoreFranchises stores the franchises
func (s *Service) StoreFranchises(franchises []models.Franchise, ctx context.Context) error {

	if franchises == nil {
		franchises = []models.Franchise{}
	}

	data, err := json.MarshalIndent(franchises, "", "  ")

	if err != nil {
		return err
	}

	err = s.store.Put(ctx, "franchises", data)

	if err != nil {
		return err
	}

	return nil
}
