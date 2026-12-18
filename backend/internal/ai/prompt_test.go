package ai

import (
	"strings"
	"testing"

	"drawl/internal/game"
)

func TestPromptsIncludeCharacter(t *testing.T) {
	c := game.CharacterByAvatar("tangerine")
	if p := drawImagePrompt("a cat", c); !strings.Contains(p, c.DrawStyle) || !strings.Contains(p, "'a cat'") {
		t.Errorf("draw prompt lacks the character's style or the word: %q", p)
	}
	if p := guessPrompt(c); !strings.Contains(p, c.GuessStyle) {
		t.Errorf("guess prompt lacks the character's style: %q", p)
	}
	// No character: the prompts still work.
	if p := drawImagePrompt("a cat", nil); !strings.Contains(p, "'a cat'") {
		t.Errorf("draw prompt without a character lacks the word: %q", p)
	}
	if p := guessPrompt(nil); !strings.HasPrefix(p, "This is a drawing") {
		t.Errorf("guess prompt without a character = %q", p)
	}
}
