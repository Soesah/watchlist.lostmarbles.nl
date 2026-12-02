package main

import (
	"log"
	"net/http"
	"time"

	"github.com/Soesah/watchlist.lostmarbles.nl/server/config"
	"github.com/Soesah/watchlist.lostmarbles.nl/server/handlers"
	"github.com/Soesah/watchlist.lostmarbles.nl/server/middlewares"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"
)

func main() {

	config.Init()
	conf := config.Get()

	if conf.IsDev() {
		godotenv.Load()
		config.Init()
		conf = config.Get()
	}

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

		r.Get("/list", handlers.GetList)
		r.Put("/series/{watched}/{imdbID}", handlers.ToggleSeriesWatched)
		r.Put("/series/{watched}/{imdbID}/season/{seasonNr}", handlers.ToggleSeasonWatched)
		r.Put("/series/{watched}/{imdbID}/season/{seasonNr}/episode/{episodeNr}", handlers.ToggleEpisodeWatched)
		r.Put("/{type}/watched/{imdbID}", handlers.ToggleItemWatched)

		r.Post("/movie", handlers.AddMovie)
		r.Post("/series", handlers.AddSeries)
		r.Post("/documentary", handlers.AddDocumentary)
		r.Post("/game", handlers.AddGame)
		r.Post("/franchise", handlers.AddFranchise)

		r.Get("/movie/{imdbID}", handlers.GetMovie)
		r.Get("/series/{imdbID}", handlers.GetSeries)
		r.Get("/documentary/{imdbID}", handlers.GetDocumentary)
		r.Get("/game/{imdbID}", handlers.GetGame)
		r.Get("/franchise/{imdbID}", handlers.GetFranchise)

		r.Put("/movie/{imdbID}", handlers.UpdateMovie)
		r.Put("/series/{imdbID}", handlers.UpdateSeries)
		r.Put("/documentary/{imdbID}", handlers.UpdateDocumentary)
		r.Put("/game/{imdbID}", handlers.UpdateGame)
		r.Put("/franchise/{imdbID}", handlers.UpdateFranchise)

		r.Delete("/movie/{imdbID}", handlers.DeleteMovie)
		r.Delete("/series/{imdbID}", handlers.DeleteSeries)
		r.Delete("/documentary/{imdbID}", handlers.DeleteDocumentary)
		r.Delete("/game/{imdbID}", handlers.DeleteGame)
		r.Delete("/franchise/{imdbID}", handlers.DeleteFranchise)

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
	log.Fatal(server.ListenAndServe())
}
