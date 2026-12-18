package ai

import (
	"context"
	"drawl/internal/game"
	"errors"
	"net/http"
	"sync"
	"time"
)

// Handler implements game.AIHandler using OpenAI APIs.
// When APIKey is empty, it acts as a no-op (returns placeholders).
type Handler struct {
	APIKey string
	budget *budget
}

// NewHandler returns an AI handler. dailyLimit caps the OpenAI calls made
// across all games in each 24-hour period (0 = unlimited); once it's reached,
// AI players fall back to placeholders until the period ends, so abuse can't
// run up an unbounded bill.
func NewHandler(apiKey string, dailyLimit int) game.AIHandler {
	if apiKey == "" {
		return &noopHandler{}
	}
	return &Handler{APIKey: apiKey, budget: newBudget(dailyLimit, 24*time.Hour, maxConcurrentCalls)}
}

type noopHandler struct{}

func (h *noopHandler) GuessDrawing(imageDataURL string, _ *game.Character) (string, error) {
	return "???", nil
}

func (h *noopHandler) DrawPrompt(prompt string, _ *game.Character) (string, error) {
	return "", nil
}

// httpClient is used for all OpenAI calls. Image generation can take a while,
// but a hung request must not stall a game forever.
var httpClient = &http.Client{Timeout: 2 * time.Minute}

// maxResponseBytes caps how much of an OpenAI response we read into memory.
const maxResponseBytes = 32 << 20

// maxConcurrentCalls caps OpenAI requests in flight at once, across all games.
const maxConcurrentCalls = 16

// queueTimeout is how long a call waits for a free slot before giving up; by
// then the turn it was for has usually ended anyway.
const queueTimeout = 30 * time.Second

var (
	errBudgetExhausted = errors.New("daily AI call limit reached")
	errBusy            = errors.New("too many AI calls in progress")
)

// budget limits OpenAI calls: at most limit per window, and at most
// concurrent at once.
type budget struct {
	mu          sync.Mutex
	limit       int
	window      time.Duration
	windowStart time.Time
	used        int
	slots       chan struct{}
	now         func() time.Time
}

func newBudget(limit int, window time.Duration, concurrent int) *budget {
	return &budget{
		limit:  limit,
		window: window,
		slots:  make(chan struct{}, concurrent),
		now:    time.Now,
	}
}

// acquire reserves one call, waiting for a free slot if needed. On success
// the caller must call the returned release func when the call is done.
func (b *budget) acquire() (release func(), err error) {
	if b == nil {
		return func() {}, nil
	}
	b.mu.Lock()
	now := b.now()
	if now.Sub(b.windowStart) >= b.window {
		b.windowStart = now
		b.used = 0
	}
	if b.limit > 0 && b.used >= b.limit {
		b.mu.Unlock()
		return nil, errBudgetExhausted
	}
	b.used++
	b.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), queueTimeout)
	defer cancel()
	select {
	case b.slots <- struct{}{}:
		return func() { <-b.slots }, nil
	case <-ctx.Done():
		return nil, errBusy
	}
}
