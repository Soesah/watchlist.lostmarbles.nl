package middlewares

import (
	"crypto/sha256"
	"crypto/subtle"
	"net/http"
	"net/url"

	"github.com/Soesah/watchlist.lostmarbles.nl/server/httpext"
)

// APIAuth protects the private API, including the quota-consuming OMDb proxy.
func APIAuth(user, password string) func(http.Handler) http.Handler {
	expectedUser := sha256.Sum256([]byte(user))
	expectedPassword := sha256.Sum256([]byte(password))
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			if user == "" || password == "" {
				httpext.AbortAPI(w, "API credentials are not configured", http.StatusServiceUnavailable)
				return
			}
			actualUser, actualPassword, ok := r.BasicAuth()
			userHash := sha256.Sum256([]byte(actualUser))
			passwordHash := sha256.Sum256([]byte(actualPassword))
			validUser := subtle.ConstantTimeCompare(userHash[:], expectedUser[:])
			validPassword := subtle.ConstantTimeCompare(passwordHash[:], expectedPassword[:])
			if !ok || validUser&validPassword != 1 {
				w.Header().Set("WWW-Authenticate", `Basic realm="Watchlist", charset="UTF-8"`)
				httpext.AbortAPI(w, "Authentication required", http.StatusUnauthorized)
				return
			}
			if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions {
				// Browsers can resend cached Basic credentials, so reject cross-site writes.
				if origin := r.Header.Get("Origin"); origin != "" {
					u, err := url.Parse(origin)
					scheme := "https"
					if r.TLS == nil {
						scheme = "http"
					}
					// App Engine terminates TLS before forwarding to the Go server.
					if r.Header.Get("X-Forwarded-Proto") == "https" {
						scheme = "https"
					}
					if err != nil || u.Scheme != scheme || u.Host != r.Host || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || u.User != nil {
						httpext.AbortAPI(w, "Cross-origin writes are not allowed", http.StatusForbidden)
						return
					}
				}
				if r.Header.Get("Sec-Fetch-Site") == "cross-site" {
					httpext.AbortAPI(w, "Cross-site writes are not allowed", http.StatusForbidden)
					return
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

// SerializeWrites prevents concurrent read-modify-write requests in one instance.
func SerializeWrites(next http.Handler) http.Handler {
	writing := make(chan struct{}, 1)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
			select {
			case writing <- struct{}{}:
				defer func() { <-writing }()
			case <-r.Context().Done():
				httpext.AbortAPI(w, "Request canceled while waiting to write", http.StatusRequestTimeout)
				return
			}
			if r.Context().Err() != nil {
				httpext.AbortAPI(w, "Request canceled before writing", http.StatusRequestTimeout)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
