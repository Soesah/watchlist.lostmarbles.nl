package watchlist

import (
	"context"
	"errors"

	"github.com/Soesah/watchlist.lostmarbles.nl/api/models"
	"github.com/Soesah/watchlist.lostmarbles.nl/api/util"
)

const (
	typeMOVIE       = "movie"
	typeSERIES      = "series"
	typeDOCUMENTARY = "documentary"
	typeGAME        = "game"
	typeFRANCHISE   = "franchise"
	typeEPISODE     = "episode"
)

var (
	errMovieNotFound       = errors.New("Movie not found")
	errSeriesNotFound      = errors.New("Series not found")
	errDocumentaryNotFound = errors.New("Documentary not found")
	errGameNotFound        = errors.New("Game not found")
	errFranchiseNotFound   = errors.New("Franchise not found")
)

// GetWatchList returns the whole watch list
func (s *Service) GetWatchList(ctx context.Context) ([]interface{}, error) {
	list := make([]interface{}, 0)
	empty := make([]string, 0)

	// movies
	movies, err := s.LoadMovies(ctx)
	if err != nil {
		return list, err
	}

	for _, movie := range movies {
		if len(movie.Actors) == 0 {
			movie.Actors = empty
		}
		list = append(list, movie)
	}

	// series
	series, err := s.LoadSeries(ctx)
	if err != nil {
		return list, err
	}

	for _, series := range series {
		list = append(list, series)
	}

	// documentaries
	documentaries, err := s.LoadDocumentaries(ctx)
	if err != nil {
		return list, err
	}

	for _, documentary := range documentaries {
		if len(documentary.Actors) == 0 {
			documentary.Actors = empty
		}
		list = append(list, documentary)
	}

	// games
	games, err := s.LoadGames(ctx)
	if err != nil {
		return list, err
	}

	for _, game := range games {
		if len(game.Actors) == 0 {
			game.Actors = empty
		}
		list = append(list, game)
	}

	// franchises
	franchises, err := s.LoadFranchises(ctx)
	if err != nil {
		return list, err
	}

	for _, franchise := range franchises {
		if len(franchise.Items) == 0 {
			franchise.Items = empty
		}
		list = append(list, franchise)
	}

	return list, nil
}

// ToggleItemWatched toggles a movie, documentary or game to watched
func (s *Service) ToggleItemWatched(itemType string, imdbID string, ctx context.Context) (interface{}, string, error) {

	var item interface{}
	var watched string
	if itemType != typeMOVIE && itemType != typeDOCUMENTARY && itemType != typeGAME {
		return nil, "", errors.New("Unsupported item type")
	}

	if itemType == typeMOVIE {
		var updated []models.Movie
		movies, err := s.LoadMovies(ctx)

		if err != nil {
			return item, "", err
		}

		for _, movie := range movies {
			if movie.ImdbID == imdbID {
				movie.Watched = !movie.Watched
				if movie.Watched {
					movie.DateWatched = util.DateNow()
					watched = "watched"
				} else {
					watched = "not watched"
				}
				item = movie
			}
			updated = append(updated, movie)
		}
		if item == nil {
			return nil, "", errMovieNotFound
		}

		err = s.StoreMovies(updated, ctx)

		if err != nil {
			return item, "", err
		}
	}

	if itemType == typeDOCUMENTARY {
		var updated []models.Documentary
		documentaries, err := s.LoadDocumentaries(ctx)

		if err != nil {
			return item, "", err
		}

		for _, documentary := range documentaries {
			if documentary.ImdbID == imdbID {
				documentary.Watched = !documentary.Watched
				if documentary.Watched {
					documentary.DateWatched = util.DateNow()
					watched = "watched"
				} else {
					watched = "not watched"
				}
				item = documentary
			}
			updated = append(updated, documentary)
		}
		if item == nil {
			return nil, "", errDocumentaryNotFound
		}

		err = s.StoreDocumentaries(updated, ctx)

		if err != nil {
			return item, "", err
		}
	}

	if itemType == typeGAME {
		var updated []models.Game
		games, err := s.LoadGames(ctx)

		if err != nil {
			return item, "", err
		}

		for _, game := range games {
			if game.ImdbID == imdbID {
				game.Played = !game.Played
				if game.Played {
					game.DatePlayed = util.DateNow()
					watched = "played"
				} else {
					watched = "not played"
				}
				item = game
			}
			updated = append(updated, game)
		}
		if item == nil {
			return nil, "", errGameNotFound
		}

		err = s.StoreGames(updated, ctx)

		if err != nil {
			return item, "", err
		}
	}

	return item, watched, nil
}

// ToggleSeriesWatched toggles an entire series to watched/unwatched
func (s *Service) ToggleSeriesWatched(imdbID string, set bool, ctx context.Context) (models.Series, string, error) {
	var updated []models.Series
	var series models.Series
	watched := "not watched"

	seriess, err := s.LoadSeries(ctx)

	if err != nil {
		return series, watched, err
	}

	for _, s := range seriess {
		if s.ImdbID == imdbID {
			series = s
			var updatedSeasons []models.Season

			for _, se := range s.Seasons {
				season := models.Season{
					Year:         se.Year,
					Nr:           se.Nr,
					SeriesImdbID: se.SeriesImdbID,
				}
				var updatedEpisodes []models.Episode
				for _, ep := range se.Episodes {
					episode := models.Episode{
						ImdbID:       ep.ImdbID,
						Nr:           ep.Nr,
						Title:        ep.Title,
						Watched:      set,
						DateWatched:  ep.DateWatched,
						SeriesImdbID: ep.SeriesImdbID,
						SeasonNr:     ep.SeasonNr,
					}
					if set {
						episode.DateWatched = util.DateNow()
						watched = "watched"
					}
					updatedEpisodes = append(updatedEpisodes, episode)
				}
				season.Episodes = updatedEpisodes
				updatedSeasons = append(updatedSeasons, season)
			}
			series.Seasons = updatedSeasons
			updated = append(updated, series)
		} else {
			updated = append(updated, s)
		}
	}

	if series.ImdbID == "" {
		return series, "", errSeriesNotFound
	}

	err = s.StoreSeries(updated, ctx)

	return series, watched, err
}

// ToggleSeasonWatched toggles an entire season to watched/unwatched
func (s *Service) ToggleSeasonWatched(imdbID string, seasonNr int64, set bool, ctx context.Context) (models.Series, string, error) {
	var updated []models.Series
	var series models.Series
	watched := "not watched"
	foundSeason := false

	seriess, err := s.LoadSeries(ctx)

	if err != nil {
		return series, watched, err
	}

	for _, s := range seriess {
		if s.ImdbID == imdbID {
			series = s
			var updatedSeasons []models.Season

			for _, se := range s.Seasons {
				if se.Nr == seasonNr {
					foundSeason = true
					season := models.Season{
						Year:         se.Year,
						Nr:           se.Nr,
						SeriesImdbID: se.SeriesImdbID,
					}
					var updatedEpisodes []models.Episode
					for _, ep := range se.Episodes {
						episode := models.Episode{
							ImdbID:       ep.ImdbID,
							Nr:           ep.Nr,
							Title:        ep.Title,
							Watched:      set,
							DateWatched:  ep.DateWatched,
							SeriesImdbID: ep.SeriesImdbID,
							SeasonNr:     ep.SeasonNr,
						}
						if set {
							episode.DateWatched = util.DateNow()
							watched = "watched"
						}
						updatedEpisodes = append(updatedEpisodes, episode)
					}
					season.Episodes = updatedEpisodes
					updatedSeasons = append(updatedSeasons, season)
				} else {
					updatedSeasons = append(updatedSeasons, se)
				}
			}
			series.Seasons = updatedSeasons
			updated = append(updated, series)
		} else {
			updated = append(updated, s)
		}
	}

	if series.ImdbID == "" {
		return series, "", errSeriesNotFound
	}
	if !foundSeason {
		return series, "", errors.New("Season not found")
	}

	err = s.StoreSeries(updated, ctx)

	return series, watched, err
}

// ToggleEpisodeWatched toggles an episode to watched/unwatched
func (s *Service) ToggleEpisodeWatched(imdbID string, seasonNr int64, episodeNr int64, ctx context.Context) (models.Series, string, error) {
	var updated []models.Series
	var series models.Series
	watched := "not watched"
	foundEpisode := false

	seriess, err := s.LoadSeries(ctx)

	if err != nil {
		return series, watched, err
	}

	for _, s := range seriess {
		if s.ImdbID == imdbID {
			series = s
			var updatedSeasons []models.Season

			for _, se := range s.Seasons {
				if se.Nr == seasonNr {
					season := models.Season{
						Year:         se.Year,
						Nr:           se.Nr,
						SeriesImdbID: se.SeriesImdbID,
					}
					var updatedEpisodes []models.Episode
					for _, ep := range se.Episodes {
						if ep.Nr == episodeNr {
							foundEpisode = true
							episode := models.Episode{
								ImdbID:       ep.ImdbID,
								Nr:           ep.Nr,
								Title:        ep.Title,
								Watched:      !ep.Watched,
								DateWatched:  ep.DateWatched,
								SeriesImdbID: ep.SeriesImdbID,
								SeasonNr:     ep.SeasonNr,
							}
							if episode.Watched {
								episode.DateWatched = util.DateNow()
								watched = "watched"
							}
							updatedEpisodes = append(updatedEpisodes, episode)
						} else {
							updatedEpisodes = append(updatedEpisodes, ep)
						}
					}
					season.Episodes = updatedEpisodes
					updatedSeasons = append(updatedSeasons, season)
				} else {
					updatedSeasons = append(updatedSeasons, se)
				}
			}
			series.Seasons = updatedSeasons
			updated = append(updated, series)
		} else {
			updated = append(updated, s)
		}
	}

	if series.ImdbID == "" {
		return series, "", errSeriesNotFound
	}
	if !foundEpisode {
		return series, "", errors.New("Episode not found")
	}

	err = s.StoreSeries(updated, ctx)

	return series, watched, err
}

// AddMovie adds a movie
func (s *Service) AddMovie(movie models.Movie, ctx context.Context) (models.Movie, error) {
	movies, err := s.LoadMovies(ctx)

	if err != nil {
		return movie, err
	}

	movies = append(movies, movie)

	err = s.StoreMovies(movies, ctx)

	if err != nil {
		return movie, err
	}

	return movie, nil
}

// AddSeries adds a series
func (s *Service) AddSeries(series models.Series, ctx context.Context) (models.Series, error) {
	seriess, err := s.LoadSeries(ctx)

	if err != nil {
		return series, err
	}

	seriess = append(seriess, series)

	err = s.StoreSeries(seriess, ctx)

	if err != nil {
		return series, err
	}

	return series, nil
}

// AddDocumentary adds a documentary
func (s *Service) AddDocumentary(documentary models.Documentary, ctx context.Context) (models.Documentary, error) {
	documentaries, err := s.LoadDocumentaries(ctx)

	if err != nil {
		return documentary, err
	}

	documentaries = append(documentaries, documentary)

	err = s.StoreDocumentaries(documentaries, ctx)

	if err != nil {
		return documentary, err
	}

	return documentary, nil
}

// AddGame adds a game
func (s *Service) AddGame(game models.Game, ctx context.Context) (models.Game, error) {
	games, err := s.LoadGames(ctx)

	if err != nil {
		return game, err
	}

	games = append(games, game)

	err = s.StoreGames(games, ctx)

	if err != nil {
		return game, err
	}

	return game, nil
}

// AddFranchise adds a franchise
func (s *Service) AddFranchise(franchise models.Franchise, ctx context.Context) (models.Franchise, error) {
	franchises, err := s.LoadFranchises(ctx)

	if err != nil {
		return franchise, err
	}

	franchises = append(franchises, franchise)

	err = s.StoreFranchises(franchises, ctx)

	if err != nil {
		return franchise, err
	}

	return franchise, nil
}

// GetMovie returns a movie
func (s *Service) GetMovie(imdbID string, ctx context.Context) (models.Movie, error) {
	var movie models.Movie
	movies, err := s.LoadMovies(ctx)

	if err != nil {
		return movie, err
	}

	for _, item := range movies {
		if item.ImdbID == imdbID {
			movie = item
		}
	}

	if movie.Title == "" {
		return movie, errMovieNotFound
	}

	return movie, nil
}

// GetSeries returns a series
func (s *Service) GetSeries(imdbID string, ctx context.Context) (models.Series, error) {
	var series models.Series
	seriess, err := s.LoadSeries(ctx)

	if err != nil {
		return series, err
	}

	for _, item := range seriess {
		if item.ImdbID == imdbID {
			series = item
		}
	}

	if series.Title == "" {
		return series, errSeriesNotFound
	}

	return series, nil
}

// GetDocumentary returns a documentary
func (s *Service) GetDocumentary(imdbID string, ctx context.Context) (models.Documentary, error) {
	var documentary models.Documentary
	documentaries, err := s.LoadDocumentaries(ctx)

	if err != nil {
		return documentary, err
	}

	for _, item := range documentaries {
		if item.ImdbID == imdbID {
			documentary = item
		}
	}

	if documentary.Title == "" {
		return documentary, errDocumentaryNotFound
	}

	return documentary, nil
}

// GetGame returns a documentary
func (s *Service) GetGame(imdbID string, ctx context.Context) (models.Game, error) {
	var game models.Game
	games, err := s.LoadGames(ctx)

	if err != nil {
		return game, err
	}

	for _, item := range games {
		if item.ImdbID == imdbID {
			game = item
		}
	}

	if game.Title == "" {
		return game, errGameNotFound
	}

	return game, nil
}

// GetFranchise returns a documentary
func (s *Service) GetFranchise(imdbID string, ctx context.Context) (models.Franchise, error) {
	var franchise models.Franchise
	franchises, err := s.LoadFranchises(ctx)

	if err != nil {
		return franchise, err
	}

	for _, item := range franchises {
		if item.ImdbID == imdbID {
			franchise = item
		}
	}

	if franchise.Name == "" {
		return franchise, errFranchiseNotFound
	}

	return franchise, nil
}

// UpdateMovie returns a movie
func (s *Service) UpdateMovie(movie models.Movie, ctx context.Context) (models.Movie, error) {
	var updated []models.Movie
	movies, err := s.LoadMovies(ctx)

	if err != nil {
		return movie, err
	}

	found := false
	for _, item := range movies {
		if item.ImdbID == movie.ImdbID || item.ImdbID == movie.PreviousImdbID {
			movie.PreviousImdbID = ""
			updated = append(updated, movie)
			found = true
		} else {
			updated = append(updated, item)
		}
	}

	if found == false {
		return movie, errMovieNotFound
	}

	err = s.StoreMovies(updated, ctx)

	if err != nil {
		return movie, err
	}

	return movie, nil
}

// UpdateSeries updates a series
func (s *Service) UpdateSeries(series models.Series, ctx context.Context) (models.Series, error) {
	items, err := s.LoadSeries(ctx)
	if err != nil {
		return series, err
	}
	id := series.ImdbID
	if series.PreviousImdbID != "" {
		id = series.PreviousImdbID
	}
	updated := make([]models.Series, 0, len(items))
	found := false
	for _, item := range items {
		if item.ImdbID == id {
			found = true
		} else {
			updated = append(updated, item)
		}
	}
	if !found {
		return series, errSeriesNotFound
	}
	series.PreviousImdbID = ""
	updated = append(updated, series)
	return series, s.StoreSeries(updated, ctx)
}

// UpdateDocumentary returns a documentary
func (s *Service) UpdateDocumentary(documentary models.Documentary, ctx context.Context) (models.Documentary, error) {
	var updated []models.Documentary
	documentaries, err := s.LoadDocumentaries(ctx)

	if err != nil {
		return documentary, err
	}

	found := false
	for _, item := range documentaries {
		if item.ImdbID == documentary.ImdbID {
			updated = append(updated, documentary)
			found = true
		} else {
			updated = append(updated, item)
		}
	}

	if found == false {
		return documentary, errDocumentaryNotFound
	}

	err = s.StoreDocumentaries(updated, ctx)

	if err != nil {
		return documentary, err
	}

	return documentary, nil
}

// UpdateGame returns a movie
func (s *Service) UpdateGame(game models.Game, ctx context.Context) (models.Game, error) {
	var updated []models.Game
	games, err := s.LoadGames(ctx)

	if err != nil {
		return game, err
	}

	found := false
	for _, item := range games {
		if item.ImdbID == game.ImdbID {
			updated = append(updated, game)
			found = true
		} else {
			updated = append(updated, item)
		}
	}

	if found == false {
		return game, errGameNotFound
	}

	err = s.StoreGames(updated, ctx)

	if err != nil {
		return game, err
	}

	return game, nil
}

// UpdateFranchise returns a movie
func (s *Service) UpdateFranchise(franchise models.Franchise, ctx context.Context) (models.Franchise, error) {
	var updated []models.Franchise
	franchises, err := s.LoadFranchises(ctx)

	if err != nil {
		return franchise, err
	}

	found := false
	for _, item := range franchises {
		if item.ImdbID == franchise.ImdbID {
			updated = append(updated, franchise)
			found = true
		} else {
			updated = append(updated, item)
		}
	}

	if found == false {
		return franchise, errFranchiseNotFound
	}

	err = s.StoreFranchises(updated, ctx)

	if err != nil {
		return franchise, err
	}

	return franchise, nil
}

// DeleteMovie deletes a movie
func (s *Service) DeleteMovie(imdbID string, ctx context.Context) error {

	var updated []models.Movie
	movies, err := s.LoadMovies(ctx)

	if err != nil {
		return err
	}

	found := false
	for _, item := range movies {
		if item.ImdbID == imdbID {
			found = true
		} else {
			updated = append(updated, item)
		}
	}

	if found == false {
		return errMovieNotFound
	}

	err = s.StoreMovies(updated, ctx)

	if err != nil {
		return err
	}

	return nil
}

// DeleteSeries deletes a series
func (s *Service) DeleteSeries(imdbID string, ctx context.Context) error {

	var updated []models.Series
	series, err := s.LoadSeries(ctx)

	if err != nil {
		return err
	}

	found := false
	for _, item := range series {
		if item.ImdbID == imdbID {
			found = true
		} else {
			updated = append(updated, item)
		}
	}

	if found == false {
		return errSeriesNotFound
	}

	err = s.StoreSeries(updated, ctx)

	if err != nil {
		return err
	}

	return nil
}

// DeleteDocumentary deletes a documentary
func (s *Service) DeleteDocumentary(imdbID string, ctx context.Context) error {
	var updated []models.Documentary
	documentaries, err := s.LoadDocumentaries(ctx)

	if err != nil {
		return err
	}

	found := false
	for _, item := range documentaries {
		if item.ImdbID == imdbID {
			found = true
		} else {
			updated = append(updated, item)
		}
	}

	if found == false {
		return errMovieNotFound
	}

	err = s.StoreDocumentaries(updated, ctx)

	if err != nil {
		return err
	}

	return nil
}

// DeleteGame deletes a game
func (s *Service) DeleteGame(imdbID string, ctx context.Context) error {
	var updated []models.Game
	games, err := s.LoadGames(ctx)

	if err != nil {
		return err
	}

	found := false
	for _, item := range games {
		if item.ImdbID == imdbID {
			found = true
		} else {
			updated = append(updated, item)
		}
	}

	if found == false {
		return errGameNotFound
	}

	err = s.StoreGames(updated, ctx)

	if err != nil {
		return err
	}

	return nil
}

// DeleteFranchise deletes a franchise
func (s *Service) DeleteFranchise(imdbID string, ctx context.Context) error {
	var updated []models.Franchise
	franchises, err := s.LoadFranchises(ctx)

	if err != nil {
		return err
	}

	found := false
	for _, item := range franchises {
		if item.ImdbID == imdbID {
			found = true
		} else {
			updated = append(updated, item)
		}
	}

	if found == false {
		return errFranchiseNotFound
	}

	err = s.StoreFranchises(updated, ctx)

	if err != nil {
		return err
	}

	return nil
}
