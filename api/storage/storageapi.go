package storage

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"cloud.google.com/go/storage"
	"github.com/Soesah/watchlist.lostmarbles.nl/server/config"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/option"
)

func objectPath(file string) (string, error) {
	switch file {
	case "movies", "series", "documentaries", "games", "franchises":
		return "data/" + file + ".json", nil
	default:
		return "", errors.New("invalid storage file")
	}
}

// PutFile uploads a new file to the bucket
func PutFile(file string, data []byte, r *http.Request) error {
	path, err := objectPath(file)
	if err != nil {
		return err
	}
	conf := config.Get()

	if conf.IsDev() {
		// Rename only after a complete write so readers never see partial JSON.
		tmp, err := os.CreateTemp("data", ".watchlist-*")
		if err != nil {
			return err
		}
		defer os.Remove(tmp.Name())
		_, writeErr := tmp.Write(data)
		closeErr := tmp.Close()
		if err := errors.Join(writeErr, closeErr); err != nil {
			return err
		}
		return os.Rename(tmp.Name(), filepath.FromSlash(path))
	}

	ctx := r.Context()
	creds, err := google.FindDefaultCredentials(ctx, storage.ScopeReadWrite)
	if err != nil {
		return err
	}
	client, err := storage.NewClient(ctx, option.WithCredentials(creds))

	if err != nil {
		return err
	}
	defer client.Close()

	// store the file
	bkt := client.Bucket(conf.BucketName)
	obj := bkt.Object(path)

	writer := obj.NewWriter(ctx)
	_, err = writer.Write(data)
	if err != nil {
		return errors.Join(err, writer.CloseWithError(err))
	}
	return writer.Close()
}

// GetFile returns the bytes of the reference file.
func GetFile(file string, r *http.Request) ([]byte, error) {
	path, err := objectPath(file)
	if err != nil {
		return nil, err
	}
	conf := config.Get()

	if conf.IsDev() {
		return os.ReadFile(filepath.FromSlash(path))
	}

	ctx := r.Context()

	creds, err := google.FindDefaultCredentials(ctx, storage.ScopeReadWrite)
	if err != nil {
		return nil, err
	}
	client, err := storage.NewClient(ctx, option.WithCredentials(creds))

	if err != nil {
		return nil, err
	}

	defer client.Close()

	bkt := client.Bucket(conf.BucketName)
	reader, err := bkt.Object(path).NewReader(ctx)

	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}

	bytes, err := io.ReadAll(reader)

	if err := errors.Join(err, reader.Close()); err != nil {
		return nil, err
	}

	return bytes, nil
}
