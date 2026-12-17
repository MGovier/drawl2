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
	aiHandler := ai.NewHandler(aiKey)
	if aiKey != "" {
		log.Printf("OpenAI API key configured (%d chars)", len(aiKey))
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

	perIP := envInt("DAILY_GAME_LIMIT", 5)
	global := envInt("GLOBAL_DAILY_GAME_LIMIT", 0)
	gameLimit := api.NewRateLimiter(perIP, global, 24*time.Hour)
	log.Printf("Game creation limit: %d per IP per 24h, %d global (0 = unlimited)", perIP, global)

	h := hub.New()
	registry := ws.NewClientRegistry()
	wsHandler := ws.NewHandler(h, registry)
	handlers := &api.Handlers{Hub: h, Registry: registry, AI: aiHandler, Geo: allowlist, GameLimit: gameLimit}
	router := api.NewRouter(h, registry, wsHandler, handlers)

	log.Printf("Starting server on :%s", port)
	if err := http.ListenAndServe(":"+port, router); err != nil {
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
