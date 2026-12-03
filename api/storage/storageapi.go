package storage

import (
	"context"
	"errors"
)

// Store persists whole watchlist collections using their logical names.
type Store interface {
	Get(ctx context.Context, file string) ([]byte, error)
	Put(ctx context.Context, file string, data []byte) error
}

func objectPath(file string) (string, error) {
	switch file {
	case "movies", "series", "documentaries", "games", "franchises":
		return "data/" + file + ".json", nil
	default:
		return "", errors.New("invalid storage file")
	}
}
