package api

import (
	"bytes"
	"drawl/internal/geo"
	"drawl/internal/hub"
	"drawl/internal/ws"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func newTestHandlers() *Handlers {
	return &Handlers{
		Hub:      hub.New(),
		Registry: ws.NewClientRegistry(),
	}
}

func createAs(h *Handlers, ip string) int {
	req := httptest.NewRequest("POST", "/api/games", bytes.NewBufferString(`{"playerName":"Alice"}`))
	req.Header.Set("Fly-Client-IP", ip)
	w := httptest.NewRecorder()
	h.CreateGame(w, req)
	return w.Code
}

func TestCreateGame_GeoRestriction(t *testing.T) {
	zone := filepath.Join(t.TempDir(), "gb.zone")
	os.WriteFile(zone, []byte("81.0.0.0/16\n"), 0o644)
	allow, err := geo.LoadFiles(zone)
	if err != nil {
		t.Fatal(err)
	}
	h := newTestHandlers()
	h.Geo = allow

	if code := createAs(h, "81.0.1.2"); code != http.StatusOK {
		t.Errorf("allowed IP: status = %d, want 200", code)
	}
	if code := createAs(h, "8.8.8.8"); code != http.StatusForbidden {
		t.Errorf("foreign IP: status = %d, want 403", code)
	}
}

func TestCreateGame_DailyLimit(t *testing.T) {
	h := newTestHandlers()
	h.GameLimit = NewRateLimiter(5, 0, 24*time.Hour)

	for i := 0; i < 5; i++ {
		if code := createAs(h, "81.0.1.2"); code != http.StatusOK {
			t.Fatalf("game %d: status = %d, want 200", i+1, code)
		}
	}
	if code := createAs(h, "81.0.1.2"); code != http.StatusTooManyRequests {
		t.Errorf("6th game: status = %d, want 429", code)
	}
	if code := createAs(h, "81.0.9.9"); code != http.StatusOK {
		t.Errorf("other IP: status = %d, want 200", code)
	}
}

func TestCreateGame_InvalidRequestNotCounted(t *testing.T) {
	h := newTestHandlers()
	h.GameLimit = NewRateLimiter(1, 0, 24*time.Hour)

	req := httptest.NewRequest("POST", "/api/games", bytes.NewBufferString(`{"playerName":" "}`))
	req.Header.Set("Fly-Client-IP", "81.0.1.2")
	h.CreateGame(httptest.NewRecorder(), req)

	if code := createAs(h, "81.0.1.2"); code != http.StatusOK {
		t.Errorf("status = %d, want 200", code)
	}
}

func TestRateLimiter_WindowExpires(t *testing.T) {
	rl := NewRateLimiter(1, 0, 24*time.Hour)
	now := time.Now()
	rl.now = func() time.Time { return now }
	if !rl.Allow("a") || rl.Allow("a") {
		t.Fatal("expected first allowed, second rejected")
	}
	now = now.Add(24*time.Hour + time.Second)
	if !rl.Allow("a") {
		t.Error("expected allowed after window")
	}
	if len(rl.perIP) != 1 {
		t.Errorf("perIP entries = %d, want 1", len(rl.perIP))
	}
}

func TestClientIP_IgnoresForwardedFor(t *testing.T) {
	req := httptest.NewRequest("POST", "/", nil)
	req.RemoteAddr = "203.0.113.5:1234"
	req.Header.Set("X-Forwarded-For", "81.0.1.2")
	if got := clientIP(req); got != "203.0.113.5" {
		t.Errorf("clientIP = %q, want 203.0.113.5", got)
	}
	req.Header.Set("Fly-Client-IP", "198.51.100.7")
	if got := clientIP(req); got != "198.51.100.7" {
		t.Errorf("clientIP = %q, want 198.51.100.7", got)
	}
}

func TestCreateGame_Success(t *testing.T) {
	h := newTestHandlers()
	body := `{"playerName":"Alice"}`
	req := httptest.NewRequest("POST", "/api/games", bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	h.CreateGame(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	var resp createGameResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("decode error: %v", err)
	}
	if resp.Code == "" {
		t.Error("Code should not be empty")
	}
	if resp.Token == "" {
		t.Error("Token should not be empty")
	}
	if resp.PlayerID == "" {
		t.Error("PlayerID should not be empty")
	}
}

func TestCreateGame_MissingName(t *testing.T) {
	h := newTestHandlers()
	body := `{"playerName":"  "}`
	req := httptest.NewRequest("POST", "/api/games", bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	h.CreateGame(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", w.Code)
	}
}

func TestJoinGame_Success(t *testing.T) {
	h := newTestHandlers()

	// Create a game first
	createBody := `{"playerName":"Alice"}`
	createReq := httptest.NewRequest("POST", "/api/games", bytes.NewBufferString(createBody))
	createW := httptest.NewRecorder()
	h.CreateGame(createW, createReq)

	var createResp createGameResponse
	json.NewDecoder(createW.Body).Decode(&createResp)

	// Join the game
	joinBody, _ := json.Marshal(joinGameRequest{Code: createResp.Code, PlayerName: "Bob"})
	joinReq := httptest.NewRequest("POST", "/api/games/join", bytes.NewBuffer(joinBody))
	joinW := httptest.NewRecorder()

	h.JoinGame(joinW, joinReq)

	if joinW.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", joinW.Code)
	}
	var joinResp joinGameResponse
	json.NewDecoder(joinW.Body).Decode(&joinResp)
	if joinResp.Token == "" {
		t.Error("Token should not be empty")
	}
}

func TestJoinGame_MissingFields(t *testing.T) {
	h := newTestHandlers()
	body := `{"code":"","playerName":""}`
	req := httptest.NewRequest("POST", "/api/games/join", bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	h.JoinGame(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", w.Code)
	}
}

func TestJoinGame_GameNotFound(t *testing.T) {
	h := newTestHandlers()
	body := `{"code":"ZZZZZ","playerName":"Bob"}`
	req := httptest.NewRequest("POST", "/api/games/join", bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	h.JoinGame(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", w.Code)
	}
}

func TestCreateGame_InvalidJSON(t *testing.T) {
	h := newTestHandlers()
	req := httptest.NewRequest("POST", "/api/games", bytes.NewBufferString("not json"))
	w := httptest.NewRecorder()

	h.CreateGame(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", w.Code)
	}
}
