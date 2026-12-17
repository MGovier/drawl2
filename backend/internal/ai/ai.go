package ai

import (
	"drawl/internal/game"
	"net/http"
	"time"
)

// Handler implements game.AIHandler using OpenAI APIs.
// When APIKey is empty, it acts as a no-op (returns placeholders).
type Handler struct {
	APIKey string
}

func NewHandler(apiKey string) game.AIHandler {
	if apiKey == "" {
		return &noopHandler{}
	}
	return &Handler{APIKey: apiKey}
}

type noopHandler struct{}

func (h *noopHandler) GuessDrawing(imageDataURL string) (string, error) {
	return "???", nil
}

func (h *noopHandler) DrawPrompt(prompt string) (string, error) {
	return "", nil
}

// httpClient is used for all OpenAI calls. Image generation can take a while,
// but a hung request must not stall a game forever.
var httpClient = &http.Client{Timeout: 2 * time.Minute}

// maxResponseBytes caps how much of an OpenAI response we read into memory.
const maxResponseBytes = 32 << 20
