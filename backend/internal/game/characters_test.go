package game

import "testing"

func TestCharacters_OnePerAvatar(t *testing.T) {
	if len(Avatars) != MaxPlayers {
		t.Fatalf("%d avatars for %d players: every player needs their own", len(Avatars), MaxPlayers)
	}
	if len(Characters) != len(Avatars) {
		t.Fatalf("%d characters for %d avatars", len(Characters), len(Avatars))
	}
	names := map[string]bool{}
	for _, a := range Avatars {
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
	for range 50 {
		gs := NewGameState("ABCDE", NewHumanPlayer("Host"))
		for i := 1; i < MaxPlayers; i++ {
			if i%2 == 0 {
				gs.AddPlayer(NewHumanPlayer("Human"))
			} else {
				gs.AddPlayer(gs.NewAIPlayer())
			}
		}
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
			}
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
