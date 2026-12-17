package ws

import (
	"drawl/internal/game"
	"drawl/internal/hub"
	"log"
	"net/http"

	"github.com/coder/websocket"
)

// maxMessageBytes caps a single incoming message. The largest message is a
// drawing submission, which is limited to game.MaxDrawingBytes.
const maxMessageBytes = game.MaxDrawingBytes + 64*1024

type Handler struct {
	Hub      *hub.Hub
	Registry *ClientRegistry

	// OriginPatterns lists extra origins (host patterns such as
	// "localhost:5173") allowed to open a WebSocket. Same-host origins are
	// always allowed; everything else is rejected, so other sites can't
	// connect on a player's behalf.
	OriginPatterns []string
}

func NewHandler(h *hub.Hub, registry *ClientRegistry, originPatterns []string) *Handler {
	return &Handler{Hub: h, Registry: registry, OriginPatterns: originPatterns}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Check the session before upgrading, and give the same answer whether
	// the game or the token is wrong, so this endpoint can't be used to find
	// out which game codes exist.
	token := r.URL.Query().Get("token")
	gameCode := r.URL.Query().Get("game")
	var g *game.Game
	var player *game.Player
	if token != "" && gameCode != "" {
		if g = h.Hub.GetGame(gameCode); g != nil {
			player = g.FindPlayerByToken(token)
		}
	}
	if player == nil {
		http.Error(w, "invalid session", http.StatusForbidden)
		return
	}

	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		OriginPatterns: h.OriginPatterns,
	})
	if err != nil {
		log.Printf("websocket accept error: %v", err)
		return
	}
	conn.SetReadLimit(maxMessageBytes)

	client := NewClient(player.ID, gameCode, conn)
	g.ClientConnected()
	// One connection per player: a new one (e.g. a second tab) replaces the
	// old, so a single token can't hold open any number of connections.
	if old := h.Registry.Add(client); old != nil {
		go old.CloseWith("connected elsewhere")
	}
	defer func() {
		// Only the player's current connection closing means they left; an
		// older connection replaced by a newer one doesn't.
		if h.Registry.Remove(client) {
			g.HandleDisconnect(player.ID)
		}
		g.ClientDisconnected()
		client.Close()
		if g.IsEmpty() {
			h.Hub.RemoveGame(gameCode)
		}
	}()

	client.Send(g.InitialState(player.ID))

	ctx := r.Context()
	for {
		msg, err := client.ReadMessage(ctx)
		if err != nil {
			if ctx.Err() == nil && websocket.CloseStatus(err) == -1 {
				log.Printf("read error from %s: %v", player.ID, err)
			}
			return
		}
		g.HandleMessage(player.ID, msg)
	}
}
