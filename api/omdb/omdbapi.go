package omdb

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/Soesah/watchlist.lostmarbles.nl/api/models"
	"github.com/Soesah/watchlist.lostmarbles.nl/server/config"
)

var omdbClient = &http.Client{
	Timeout: 15 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	},
}

func getURL(params url.Values) string {
	params.Set("apikey", config.Get().OMDBApiKey)
	return "https://www.omdbapi.com/?" + params.Encode()
}

func fetch(params url.Values, r *http.Request, result interface{}) error {
	if config.Get().OMDBApiKey == "" {
		return errors.New("OMDb API key is not configured")
	}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, getURL(params), nil)
	if err != nil {
		return errors.New("invalid OMDb request")
	}
	resp, err := omdbClient.Do(req)
	if err != nil {
		// net/url errors include the request URL and its API key.
		return fmt.Errorf("OMDb request failed (%T)", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("OMDb returned HTTP %d", resp.StatusCode)
	}
	const maxResponseBytes = 2 << 20
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil {
		return errors.New("reading OMDb response failed")
	}
	if len(data) > maxResponseBytes {
		return errors.New("OMDb response is too large")
	}
	var status struct {
		Response string
		Error    string
	}
	if err := json.Unmarshal(data, &status); err != nil {
		return fmt.Errorf("invalid OMDb response: %w", err)
	}
	if status.Response == "False" {
		// Do not forward an upstream body that might echo query credentials.
		return errors.New("OMDb could not find the requested item")
	}
	return json.Unmarshal(data, result)
}

// Search returns search results from OMDB
func Search(search string, year string, r *http.Request) (models.Results, error) {
	var omdbSearch models.OMDBSearch
	var results models.Results

	params := url.Values{"s": {search}}
	if year != "" {
		params.Set("y", year)
	}
	if err := fetch(params, r, &omdbSearch); err != nil {
		return results, err
	}

	return omdbSearch.Results(), nil
}

// Get returns a single item from OMDB
func Get(imdbID string, r *http.Request) (models.ResultItem, error) {
	var item models.OMDBObject
	var res models.ResultItem

	if err := fetch(url.Values{"i": {imdbID}, "r": {"json"}}, r, &item); err != nil {
		return res, err
	}

	return item.GetResultItem(), nil
}

// GetSeasons returns all (sensible) seasons for a series
func GetSeasons(imdbID string, r *http.Request) ([]models.Season, error) {
	seasons := make([]models.Season, 0)

	season, err := getSeason(imdbID, "1", r)

	if err != nil {
		return seasons, err
	}

	totalSeasons, err := strconv.Atoi(season.TotalSeasons)
	if err != nil || totalSeasons < 1 || totalSeasons > 100 {
		return seasons, errors.New("OMDb returned an invalid season count")
	}

	seasons = append(seasons, season.GetSeason(imdbID))

	for i := 1; i < totalSeasons; i++ {
		season, err = getSeason(imdbID, strconv.Itoa(i+1), r)

		if err != nil {
			return seasons, err
		}

		seasons = append(seasons, season.GetSeason(imdbID))
	}

	return seasons, nil
}

func getSeason(imdbID string, nr string, r *http.Request) (models.OMDBSeason, error) {
	var season models.OMDBSeason

	if err := fetch(url.Values{"i": {imdbID}, "Season": {nr}, "r": {"json"}}, r, &season); err != nil {
		return season, err
	}
	if len(season.Episodes) == 0 {
		return season, errors.New("OMDb returned a season without episodes")
	}
	return season, nil
}
