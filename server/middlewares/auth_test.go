package middlewares

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestAPIAuth(t *testing.T) {
	for _, tc := range []struct {
		name, user, password, origin, site, method string
		configured                                 bool
		want                                       int
	}{
		{"unconfigured", "", "", "", "", "POST", false, 503},
		{"anonymous write", "", "", "", "", "POST", true, 401},
		{"anonymous read", "", "", "", "", "GET", true, 401},
		{"wrong credentials", "owner", "wrong", "", "", "PUT", true, 401},
		{"valid write", "owner", "test-password", "", "", "DELETE", true, 204},
		{"same origin", "owner", "test-password", "http://example.com", "", "POST", true, 204},
		{"cross origin", "owner", "test-password", "https://evil.example", "", "POST", true, 403},
		{"null origin", "owner", "test-password", "null", "", "POST", true, 403},
		{"cross site", "owner", "test-password", "", "cross-site", "PUT", true, 403},
	} {
		t.Run(tc.name, func(t *testing.T) {
			user, password := "", ""
			if tc.configured {
				user, password = "owner", "test-password"
			}
			called := false
			h := APIAuth(user, password)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				called = true
				w.WriteHeader(http.StatusNoContent)
			}))
			r := httptest.NewRequest(tc.method, "http://example.com/api/movie", nil)
			if tc.user != "" {
				r.SetBasicAuth(tc.user, tc.password)
			}
			r.Header.Set("Origin", tc.origin)
			r.Header.Set("Sec-Fetch-Site", tc.site)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tc.want || called != (tc.want == 204) {
				t.Fatalf("status=%d called=%v; want %d", w.Code, called, tc.want)
			}
			if w.Header().Get("Cache-Control") != "no-store" {
				t.Fatal("authenticated responses must not be cached")
			}
		})
	}
}

func TestSerializeWrites(t *testing.T) {
	var active, maximum atomic.Int32
	h := SerializeWrites(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := active.Add(1)
		for old := maximum.Load(); n > old; old = maximum.Load() {
			if maximum.CompareAndSwap(old, n) {
				break
			}

		}
		time.Sleep(time.Millisecond)
		active.Add(-1)
	}))
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("PUT", "/api/movie/id", nil))
		}()
	}
	wg.Wait()
	if maximum.Load() != 1 {
		t.Fatalf("%d concurrent writers", maximum.Load())
	}
}

func TestCanceledWriteDoesNotReachHandler(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	h := SerializeWrites(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("canceled request reached write handler")
	}))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("PUT", "/api/movie/id", nil).WithContext(ctx))
	if w.Code != http.StatusRequestTimeout {
		t.Fatalf("status = %d", w.Code)
	}
}
