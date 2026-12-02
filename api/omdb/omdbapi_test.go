package omdb

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/Soesah/watchlist.lostmarbles.nl/server/config"
)

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestOMDBRequests(t *testing.T) {
	t.Setenv("OMDB_KEY", "test-only-key")
	config.Init()
	old := omdbClient
	t.Cleanup(func() { omdbClient = old })
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	r := httptest.NewRequest("GET", "/", nil).WithContext(ctx)
	omdbClient = &http.Client{Transport: transportFunc(func(req *http.Request) (*http.Response, error) {
		q := req.URL.Query()
		if req.URL.Scheme != "https" || q.Get("s") != "A&B + C" || q.Get("y") != "2024&apikey=evil" || q.Get("apikey") != "test-only-key" {
			t.Fatalf("query was not encoded correctly: %v", req.URL)
		}
		if req.Context() != ctx {
			t.Fatal("request context not propagated")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"Search":[],"totalResults":"0"}`)), Header: make(http.Header)}, nil
	})}
	if _, err := Search("A&B + C", "2024&apikey=evil", r); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		code int
		body string
	}{
		{"status", 502, "{}"},
		{"not found", 200, `{"Response":"False","Error":"not found"}`},
		{"empty season", 200, `{"Response":"True","totalSeasons":"1","Episodes":[]}`},
		{"malformed", 200, "{"},
		{"invalid count", 200, `{"Response":"True","totalSeasons":"N/A","Episodes":[{}]}`},
		{"excessive count", 200, `{"Response":"True","totalSeasons":"101","Episodes":[{}]}`},
		{"oversized", 200, strings.Repeat(" ", (2<<20)+1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			omdbClient = &http.Client{Transport: transportFunc(func(*http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: tc.code, Body: io.NopCloser(strings.NewReader(tc.body)), Header: make(http.Header)}, nil
			})}
			if _, err := GetSeasons("tt123", r); err == nil {
				t.Fatal("expected upstream error")
			}
		})
	}
	omdbClient = &http.Client{Transport: transportFunc(func(req *http.Request) (*http.Response, error) {
		return nil, &url.Error{Op: "Get", URL: req.URL.String(), Err: errors.New("connection failed")}
	})}
	_, err := Get("tt123", r)
	if err == nil || strings.Contains(err.Error(), "test-only-key") {
		t.Fatalf("transport error must not disclose the key: %v", err)
	}
}
