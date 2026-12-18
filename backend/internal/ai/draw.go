package ai

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"

	"drawl/internal/game"
)

// drawImagePrompt asks for a rushed party-game doodle of prompt, drawn in
// c's style when there is a character.
func drawImagePrompt(prompt string, c *game.Character) string {
	style := ""
	if c != nil && c.DrawStyle != "" {
		style = " " + c.DrawStyle + " Keep that quirk small: the subject must still be the clear focus."
	}
	return fmt.Sprintf("A quick, messy doodle drawn in 30 seconds by someone bad at drawing, on a plain white background. Drawn with thick wobbly marker pen lines in only black, red, blue, green or yellow. The drawing is a rough attempt at '%s'. It should look like a real person's rushed Pictionary sketch — stick figures, wonky shapes, uneven lines, childlike proportions.%s No shading, no detail, no text, no labels, no speech bubbles. Just simple crude outlines.", prompt, style)
}

func (h *Handler) DrawPrompt(prompt string, c *game.Character) (string, error) {
	if prompt == "" || prompt == "???" {
		return "", nil
	}
	release, err := h.budget.acquire()
	if err != nil {
		return "", err
	}
	defer release()

	body := map[string]any{
		"model":      "gpt-image-2.6-flare",
		"prompt":     drawImagePrompt(prompt, c),
		"n":          1,
		"size":       "1024x1024",
		"quality":    "low",
		"moderation": "low",
	}

	data, _ := json.Marshal(body)
	log.Printf("[ai/draw] POST images/generations model=gpt-image-2.6-flare prompt=%q", prompt)

	req, _ := http.NewRequest("POST", "https://api.openai.com/v1/images/generations", bytes.NewReader(data))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+h.APIKey)

	resp, err := httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("openai request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))

	if resp.StatusCode != http.StatusOK {
		log.Printf("[ai/draw] OpenAI returned %d: %s", resp.StatusCode, string(respBody))
		return "", fmt.Errorf("openai returned status %d: %s", resp.StatusCode, string(respBody))
	}

	var result struct {
		Data []struct {
			B64JSON string `json:"b64_json"`
		} `json:"data"`
	}
	if err := json.Unmarshal(respBody, &result); err != nil || len(result.Data) == 0 {
		log.Printf("[ai/draw] failed to parse response: %s", string(respBody))
		return "", fmt.Errorf("failed to parse openai response: %s", string(respBody))
	}

	decoded, err := base64.StdEncoding.DecodeString(result.Data[0].B64JSON)
	if err != nil {
		return "", fmt.Errorf("decode b64: %w", err)
	}
	dataURL := "data:image/png;base64," + base64.StdEncoding.EncodeToString(decoded)
	log.Printf("[ai/draw] generated image, size=%d bytes", len(dataURL))
	return dataURL, nil
}
