package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	gcs "cloud.google.com/go/storage"
	"github.com/Soesah/watchlist.lostmarbles.nl/api/storage"
	"github.com/Soesah/watchlist.lostmarbles.nl/api/watchlist"
	"github.com/Soesah/watchlist.lostmarbles.nl/server/config"
	"github.com/Soesah/watchlist.lostmarbles.nl/server/handlers"
	"github.com/Soesah/watchlist.lostmarbles.nl/server/middlewares"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"
	"google.golang.org/api/option"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	config.Init()
	conf := config.Get()

	if conf.IsDev() {
		godotenv.Load()
		config.Init()
		conf = config.Get()
	}

	store, closeStore, err := newStore(context.Background(), conf)
	if err != nil {
		return err
	}
	defer func() {
		if err := closeStore(); err != nil {
			log.Printf("Closing storage client: %v", err)
		}
	}()
	watchlistHandler := handlers.NewWatchlistHandler(watchlist.NewService(store))

	r := chi.NewRouter()

	// middleware
	r.Use(middleware.Compress(5))
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))
	r.Use(middleware.RedirectSlashes)

	// home
	r.Get("/", handlers.RootHandler)

	r.Route("/api", func(r chi.Router) {
		r.Use(middlewares.APIAuth(conf.APIUser, conf.APIPassword))
		r.Use(middlewares.SerializeWrites)
		r.Use(middleware.RequestSize(1 << 20))

		r.Get("/list", watchlistHandler.GetList)
		r.Put("/series/{watched}/{imdbID}", watchlistHandler.ToggleSeriesWatched)
		r.Put("/series/{watched}/{imdbID}/season/{seasonNr}", watchlistHandler.ToggleSeasonWatched)
		r.Put("/series/{watched}/{imdbID}/season/{seasonNr}/episode/{episodeNr}", watchlistHandler.ToggleEpisodeWatched)
		r.Put("/{type}/watched/{imdbID}", watchlistHandler.ToggleItemWatched)

		r.Post("/movie", watchlistHandler.AddMovie)
		r.Post("/series", watchlistHandler.AddSeries)
		r.Post("/documentary", watchlistHandler.AddDocumentary)
		r.Post("/game", watchlistHandler.AddGame)
		r.Post("/franchise", watchlistHandler.AddFranchise)

		r.Get("/movie/{imdbID}", watchlistHandler.GetMovie)
		r.Get("/series/{imdbID}", watchlistHandler.GetSeries)
		r.Get("/documentary/{imdbID}", watchlistHandler.GetDocumentary)
		r.Get("/game/{imdbID}", watchlistHandler.GetGame)
		r.Get("/franchise/{imdbID}", watchlistHandler.GetFranchise)

		r.Put("/movie/{imdbID}", watchlistHandler.UpdateMovie)
		r.Put("/series/{imdbID}", watchlistHandler.UpdateSeries)
		r.Put("/documentary/{imdbID}", watchlistHandler.UpdateDocumentary)
		r.Put("/game/{imdbID}", watchlistHandler.UpdateGame)
		r.Put("/franchise/{imdbID}", watchlistHandler.UpdateFranchise)

		r.Delete("/movie/{imdbID}", watchlistHandler.DeleteMovie)
		r.Delete("/series/{imdbID}", watchlistHandler.DeleteSeries)
		r.Delete("/documentary/{imdbID}", watchlistHandler.DeleteDocumentary)
		r.Delete("/game/{imdbID}", watchlistHandler.DeleteGame)
		r.Delete("/franchise/{imdbID}", watchlistHandler.DeleteFranchise)

		r.Route("/omdb", func(r chi.Router) {
			r.Get("/get/{imdbID}", handlers.OMDBGet)
			r.Get("/seasons/{imdbID}", handlers.OMDBGetSeasons)
			r.Get("/search/{search}", handlers.OMDBSearch)
			r.Get("/search/{search}/{year}", handlers.OMDBSearch)
		})

	})

	// static
	r.Group(func(r chi.Router) {
		r.Use(middlewares.Cache(24 * time.Hour))
		handlers.ServeDir(r, "/assets/*", http.Dir("./dist/assets"))
		handlers.ServeDir(r, "/fonts/*", http.Dir("./dist/fonts"))
		handlers.ServeFile(r, "/favicon.ico*", "./dist/favicon.ico")
		handlers.ServeFile(r, "/*", "./dist/index.html")
	})

	r.Group(func(r chi.Router) {
		r.Get("/*", handlers.RootHandler)
	})

	http.Handle("/", r)

	addr := ":8080"
	if conf.IsDev() {
		log.Printf("Dev server listening on port %d", 8182)
		addr = ":8182"
	}
	server := &http.Server{
		Addr: addr, Handler: r,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      65 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	return server.ListenAndServe()
}

func newStore(ctx context.Context, conf config.Config) (storage.Store, func() error, error) {
	backend := conf.StorageBackend
	if backend == "" {
		backend = "gcs"
		if conf.IsDev() {
			backend = "file"
		}
	}
	switch backend {
	case "file":
		return storage.NewFileStore("data"), func() error { return nil }, nil
	case "gcs":
		if conf.BucketName == "" {
			return nil, nil, fmt.Errorf("CLOUD_STORAGE_BUCKET is required for GCS storage")
		}
		client, err := gcs.NewClient(ctx, option.WithScopes(gcs.ScopeReadWrite))
		if err != nil {
			return nil, nil, fmt.Errorf("initialize GCS storage: %w", err)
		}
		return storage.NewGCSStore(client, conf.BucketName), client.Close, nil
	default:
		return nil, nil, fmt.Errorf("invalid WATCHLIST_STORAGE %q: want file or gcs", backend)
	}
}
