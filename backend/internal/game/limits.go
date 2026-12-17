package game

import (
	"bytes"
	"encoding/base64"
	"image/png"
	"strings"
	"unicode/utf8"
)

const (
	// MaxDrawingBytes caps a submitted drawing data URL. The client canvas is
	// 600x600, which encodes to well under this.
	MaxDrawingBytes = 1024 * 1024
	// MaxDrawingDim caps a drawing's pixel dimensions, so a small PNG that
	// claims huge dimensions can't exhaust memory when decoded.
	MaxDrawingDim = 2048
	// MaxGuessLen caps a guess, in characters.
	MaxGuessLen = 100
	// MaxNameLen caps a player name, in characters.
	MaxNameLen = 20

	pngDataURLPrefix = "data:image/png;base64,"
)

// ValidDrawing reports whether s is an acceptable drawing: empty (a blank
// submission) or a base64 PNG data URL within the size and dimension limits.
// Anything else, such as an external URL, is rejected so it can't be shown to
// other players or sent to the AI.
func ValidDrawing(s string) bool {
	if s == "" {
		return true
	}
	if len(s) > MaxDrawingBytes {
		return false
	}
	b64, ok := strings.CutPrefix(s, pngDataURLPrefix)
	if !ok {
		return false
	}
	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return false
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return false
	}
	return cfg.Width > 0 && cfg.Height > 0 && cfg.Width <= MaxDrawingDim && cfg.Height <= MaxDrawingDim
}

// Truncate shortens s to at most n characters without splitting a multi-byte
// character.
func Truncate(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	i := 0
	for j := range s {
		if i == n {
			return s[:j]
		}
		i++
	}
	return s
}
