package main

import (
	"drawl/internal/ai"
	"drawl/internal/api"
	"drawl/internal/geo"
	"drawl/internal/hub"
	"drawl/internal/ws"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	aiKey := os.Getenv("OPENAI_API_KEY")
	aiLimit := envInt("AI_DAILY_LIMIT", 1000)
	aiHandler := ai.NewHandler(aiKey, aiLimit)
	if aiKey != "" {
		log.Printf("OpenAI API key configured; AI call limit %d per 24h (0 = unlimited)", aiLimit)
	} else {
		log.Printf("No OPENAI_API_KEY set — AI players will use placeholders")
	}

	// Location restriction: comma-separated CIDR list files. Unset = no restriction.
	var allowlist *geo.Allowlist
	if files := os.Getenv("GEO_ALLOWLIST_FILES"); files != "" {
		var err error
		allowlist, err = geo.LoadFiles(strings.Split(files, ",")...)
		if err != nil {
			log.Fatalf("loading GEO_ALLOWLIST_FILES: %v", err)
		}
		log.Printf("Game creation restricted to %d allowed IP ranges", allowlist.Len())
	} else {
		log.Printf("No GEO_ALLOWLIST_FILES set — game creation allowed from anywhere")
	}

	// Cloudflare proxy ranges: requests from these may set CF-Connecting-IP.
	ipResolver := &api.IPResolver{}
	if files := os.Getenv("CLOUDFLARE_IP_FILES"); files != "" {
		cf, err := geo.LoadFiles(strings.Split(files, ",")...)
		if err != nil {
			log.Fatalf("loading CLOUDFLARE_IP_FILES: %v", err)
		}
		ipResolver.Cloudflare = cf
		log.Printf("Trusting CF-Connecting-IP from %d Cloudflare ranges", cf.Len())
	}

	var allowedCountries []string
	if v := os.Getenv("ALLOWED_COUNTRIES"); v != "" {
		for _, c := range strings.Split(v, ",") {
			if c = strings.TrimSpace(c); c != "" {
				allowedCountries = append(allowedCountries, strings.ToUpper(c))
			}
		}
		log.Printf("Game creation via Cloudflare restricted to countries %v", allowedCountries)
	}

	perIP := envInt("DAILY_GAME_LIMIT", 5)
	global := envInt("GLOBAL_DAILY_GAME_LIMIT", 0)
	gameLimit := api.NewRateLimiter(perIP, global, 24*time.Hour)
	log.Printf("Game creation limit: %d per IP per 24h, %d global (0 = unlimited)", perIP, global)

	h := hub.New()
	registry := ws.NewClientRegistry()
	// Extra WebSocket origins, for a frontend served from another origin.
	// Same-host origins are always allowed.
	var wsOrigins []string
	if v := os.Getenv("WS_ALLOWED_ORIGINS"); v != "" {
		for _, o := range strings.Split(v, ",") {
			if o = strings.TrimSpace(o); o != "" {
				wsOrigins = append(wsOrigins, o)
			}
		}
		log.Printf("Allowing WebSocket connections from extra origins %v", wsOrigins)
	}
	wsHandler := ws.NewHandler(h, registry, wsOrigins)
	handlers := &api.Handlers{Hub: h, Registry: registry, AI: aiHandler, IP: ipResolver, Geo: allowlist, AllowedCountries: allowedCountries, GameLimit: gameLimit}
	router := api.NewRouter(h, registry, wsHandler, handlers)

	log.Printf("Starting server on :%s", port)
	// No server-wide ReadTimeout/WriteTimeout: they would cut off long-lived
	// WebSockets. API routes set their own deadlines instead.
	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       2 * time.Minute,
		MaxHeaderBytes:    64 << 10,
	}
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

func envInt(name string, def int) int {
	v := os.Getenv(name)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		log.Fatalf("%s must be a non-negative integer, got %q", name, v)
	}
	return n
}
