package api

import (
	"drawl/internal/hub"
	"drawl/internal/ws"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func NewRouter(h *hub.Hub, registry *ws.ClientRegistry, wsHandler *ws.Handler, handlers *Handlers) http.Handler {
	mux := http.NewServeMux()

	// Burst limits: creating is expensive, joining is cheap but limited so
	// game codes can't be brute-forced. A whole party may share one IP.
	createLimit := NewRateLimiter(5, 30, time.Minute)
	joinLimit := NewRateLimiter(30, 600, time.Minute)
	mux.Handle("POST /api/games", APIRequestMiddleware(RateLimitMiddleware(handlers.IP, createLimit, http.HandlerFunc(handlers.CreateGame))))
	mux.Handle("POST /api/games/join", APIRequestMiddleware(RateLimitMiddleware(handlers.IP, joinLimit, http.HandlerFunc(handlers.JoinGame))))
	mux.Handle("/ws", wsHandler)

	// Serve static frontend if the directory exists
	staticDir := "./static"
	if _, err := os.Stat(staticDir); err == nil {
		fs := http.FileServer(http.Dir(staticDir))
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			setStaticCacheHeaders(w, r.URL.Path)
			// Try the exact file first; fall back to index.html for SPA routing
			path := filepath.Join(staticDir, r.URL.Path)
			if _, err := os.Stat(path); os.IsNotExist(err) {
				http.ServeFile(w, r, filepath.Join(staticDir, "index.html"))
				return
			}
			fs.ServeHTTP(w, r)
		})
	}

	return SecurityHeadersMiddleware(mux)
}

// setStaticCacheHeaders lets browsers keep Vite's content-hashed assets
// forever, but makes them revalidate everything else (index.html above all),
// so a deploy reaches players on their next page load instead of whenever
// the browser's heuristic cache happens to expire.
func setStaticCacheHeaders(w http.ResponseWriter, urlPath string) {
	if strings.HasPrefix(urlPath, "/assets/") {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		return
	}
	w.Header().Set("Cache-Control", "no-cache")
}
