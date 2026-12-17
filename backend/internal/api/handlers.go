package api

import (
	"drawl/internal/game"
	"drawl/internal/geo"
	"drawl/internal/hub"
	"drawl/internal/ws"
	"encoding/json"
	"log"
	"net/http"
	"strings"
)

type Handlers struct {
	Hub       *hub.Hub
	Registry  *ws.ClientRegistry
	AI        game.AIHandler
	IP        *IPResolver    // nil = use the connecting peer's IP
	Geo       *geo.Allowlist // nil = no location restriction
	GameLimit *RateLimiter   // nil = no limit on game creation
}

type createGameRequest struct {
	PlayerName string `json:"playerName"`
}

type createGameResponse struct {
	Code     string `json:"code"`
	Token    string `json:"token"`
	PlayerID string `json:"playerId"`
}

func (h *Handlers) CreateGame(w http.ResponseWriter, r *http.Request) {
	ip := h.IP.ClientIP(r)
	if h.Geo != nil && !h.Geo.Allowed(ip) {
		log.Printf("[api] create rejected: ip=%s outside allowed region", ip)
		httpError(w, "sorry, new games can only be created from the UK", http.StatusForbidden)
		return
	}

	var req createGameRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpError(w, "invalid request", http.StatusBadRequest)
		return
	}

	req.PlayerName = strings.TrimSpace(req.PlayerName)
	if req.PlayerName == "" {
		httpError(w, "name required", http.StatusBadRequest)
		return
	}
	if len(req.PlayerName) > 20 {
		req.PlayerName = req.PlayerName[:20]
	}

	if h.GameLimit != nil && !h.GameLimit.Allow(ip) {
		log.Printf("[api] create rejected: ip=%s hit daily game limit", ip)
		httpError(w, "daily game limit reached, try again tomorrow", http.StatusTooManyRequests)
		return
	}

	host := game.NewHumanPlayer(req.PlayerName)
	send := func(playerID string, msg game.OutgoingMessage) {
		h.Registry.SendTo(playerID, msg)
	}

	var gameCode string
	broadcast := func(msg game.OutgoingMessage) {
		h.Registry.BroadcastToGame(gameCode, msg)
	}

	g := h.Hub.CreateGame(host, send, broadcast, h.AI)
	gameCode = g.State.Code
	log.Printf("[api] game created code=%s host=%q", gameCode, req.PlayerName)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(createGameResponse{
		Code:     g.State.Code,
		Token:    host.Token,
		PlayerID: host.ID,
	})
}

type joinGameRequest struct {
	Code       string `json:"code"`
	PlayerName string `json:"playerName"`
}

type joinGameResponse struct {
	Token    string `json:"token"`
	PlayerID string `json:"playerId"`
}

func (h *Handlers) JoinGame(w http.ResponseWriter, r *http.Request) {
	var req joinGameRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpError(w, "invalid request", http.StatusBadRequest)
		return
	}
	req.PlayerName = strings.TrimSpace(req.PlayerName)
	req.Code = strings.ToUpper(strings.TrimSpace(req.Code))
	if req.PlayerName == "" || req.Code == "" {
		httpError(w, "name and code required", http.StatusBadRequest)
		return
	}
	if len(req.PlayerName) > 20 {
		req.PlayerName = req.PlayerName[:20]
	}

	g := h.Hub.GetGame(req.Code)
	if g == nil {
		httpError(w, "game not found", http.StatusNotFound)
		return
	}

	player := game.NewHumanPlayer(req.PlayerName)
	g.HandleJoin(player)
	log.Printf("[api] player %q joined game %s", req.PlayerName, req.Code)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(joinGameResponse{
		Token:    player.Token,
		PlayerID: player.ID,
	})
}

func httpError(w http.ResponseWriter, msg string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
