package game

import (
	crand "crypto/rand"

	"github.com/google/uuid"
)

type PlayerType int

const (
	HumanPlayer PlayerType = iota
	AIPlayer
)

type Player struct {
	ID    string     `json:"id"`
	Name  string     `json:"name"`
	Type  PlayerType `json:"type"`
	Token string     `json:"-"`
	Index int        `json:"index"`
	// Avatar names the portrait the player appears as: a person for humans,
	// their character's robot for AI players. No two players in a game share
	// one.
	Avatar string `json:"avatar"`
	// Tagline describes an AI player's character; empty for humans.
	Tagline string `json:"tagline,omitempty"`
	// Character is the persona an AI player draws and guesses as; nil for
	// humans.
	Character *Character `json:"-"`
}

// NewHumanPlayer creates a player with a public ID and a separate secret
// token. The ID is shared with every player in the game, so it must not be
// derived from the token.
func NewHumanPlayer(name string) *Player {
	return &Player{
		ID:    uuid.New().String()[:8],
		Name:  name,
		Type:  HumanPlayer,
		Token: crand.Text(),
	}
}

// newAIPlayer creates an AI player who plays as c.
func newAIPlayer(c *Character) *Player {
	return &Player{
		ID:        uuid.New().String()[:8],
		Name:      c.Name,
		Type:      AIPlayer,
		Avatar:    c.Avatar,
		Tagline:   c.Tagline,
		Character: c,
	}
}
