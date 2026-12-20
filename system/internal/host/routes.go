package host

import (
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
)

const HealthPath = "/_itsy/health"
const readyResponse = `{"service":"itsy","status":"ready"}`

func newSiteRouter(config Config, sites map[string]http.Handler, downloadStores map[string]http.Handler, logger *log.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := requestHost(r)
		handler, registered := sites[host]
		if r.URL.Path == HealthPath {
			serveHealth(w, r, config.Revision, host, registered)
			return
		}
		if !registered {
			if logger != nil {
				logger.Printf("404 %s %s", r.Method, r.URL.EscapedPath())
			}
			http.NotFound(w, r)
			return
		}
		if target := config.Redirects[host]; target != "" {
			scheme := "http"
			if hasTLS(config, target) {
				scheme = "https"
			}
			u := url.URL{Scheme: scheme, Host: target, Path: r.URL.Path, RawPath: r.URL.RawPath, RawQuery: r.URL.RawQuery}
			http.Redirect(w, r, u.String(), http.StatusPermanentRedirect)
			return
		}
		if store := downloadStores[host]; store != nil &&
			(r.URL.Path == "/releases" || strings.HasPrefix(r.URL.Path, "/releases/")) && r.URL.Path != "/releases/latest.txt" {
			store.ServeHTTP(w, r)
			return
		}
		handler.ServeHTTP(w, r)
	})
}

func serveHealth(w http.ResponseWriter, r *http.Request, revision, host string, registered bool) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Itsy-Revision", revision)
	if registered {
		w.Header().Set("X-Itsy-Site", host)
	}
	w.Header().Set("Content-Type", "application/json")
	switch r.Method {
	case http.MethodGet:
		_, _ = io.WriteString(w, readyResponse)
	case http.MethodHead:
	default:
		w.Header().Set("Allow", "GET, HEAD")
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}
