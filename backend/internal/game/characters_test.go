package game

import (
	"slices"
	"testing"
)

func TestAvatars_EnoughForAFullGame(t *testing.T) {
	if len(RobotAvatars) != MaxPlayers {
		t.Fatalf("%d robot avatars for %d players: every AI player needs their own", len(RobotAvatars), MaxPlayers)
	}
	if len(HumanAvatars) != MaxPlayers {
		t.Fatalf("%d human avatars for %d players: every human needs their own", len(HumanAvatars), MaxPlayers)
	}
	seen := map[string]bool{}
	for _, a := range append(append([]string{}, RobotAvatars...), HumanAvatars...) {
		if seen[a] {
			t.Errorf("avatar %q listed twice", a)
		}
		seen[a] = true
	}
}

func TestCharacters_OnePerAvatar(t *testing.T) {
	if len(Characters) != len(RobotAvatars) {
		t.Fatalf("%d characters for %d robot avatars", len(Characters), len(RobotAvatars))
	}
	names := map[string]bool{}
	for _, a := range RobotAvatars {
		c := CharacterByAvatar(a)
		if c == nil {
			t.Fatalf("no character for avatar %q", a)
		}
		if names[c.Name] {
			t.Errorf("character name %q used twice", c.Name)
		}
		names[c.Name] = true
		if c.Tagline == "" || c.DrawStyle == "" || c.GuessStyle == "" {
			t.Errorf("character %q is missing a tagline or style", c.Name)
		}
	}
}

func TestAvatars_UniqueInAFullGame(t *testing.T) {
	// Mixed, all-human and all-AI (bar the host) games.
	mixes := []func(i int) bool{
		func(i int) bool { return i%2 == 0 },
		func(int) bool { return true },
		func(int) bool { return false },
	}
	for range 50 {
		for _, human := range mixes {
			gs := NewGameState("ABCDE", NewHumanPlayer("Host"))
			for i := 1; i < MaxPlayers; i++ {
				if human(i) {
					gs.AddPlayer(NewHumanPlayer("Human"))
				} else {
					gs.AddPlayer(gs.NewAIPlayer())
				}
			}
			checkAvatars(t, gs)
		}
	}
}

func checkAvatars(t *testing.T, gs *GameState) {
	t.Helper()
	seen := map[string]bool{}
	for _, p := range gs.Players {
		if p.Avatar == "" {
			t.Fatalf("player %q has no avatar", p.Name)
		}
		if seen[p.Avatar] {
			t.Fatalf("avatar %q given to two players", p.Avatar)
		}
		seen[p.Avatar] = true
		if p.Type == AIPlayer {
			if p.Character == nil || p.Character.Avatar != p.Avatar || p.Name != p.Character.Name {
				t.Fatalf("AI player %q doesn't look like its character", p.Name)
			}
		} else if !slices.Contains(HumanAvatars, p.Avatar) {
			t.Fatalf("human player %q has non-human avatar %q", p.Name, p.Avatar)
		}
	}
}

func TestAvatars_KeptWhenOthersLeave(t *testing.T) {
	gs := NewGameState("ABCDE", NewHumanPlayer("Host"))
	bob := NewHumanPlayer("Bob")
	gs.AddPlayer(bob)
	carol := NewHumanPlayer("Carol")
	gs.AddPlayer(carol)
	want := carol.Avatar

	gs.RemovePlayer(bob.ID)
	if carol.Avatar != want {
		t.Errorf("Carol's avatar changed from %q to %q when Bob left", want, carol.Avatar)
	}
	// Bob's avatar is free again.
	dave := gs.NewAIPlayer()
	gs.AddPlayer(dave)
	if dave.Avatar == carol.Avatar || dave.Avatar == gs.Players[0].Avatar {
		t.Errorf("new player was given an avatar already in use: %q", dave.Avatar)
	}
}
