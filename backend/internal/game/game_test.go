package game

import (
	"encoding/json"
	"errors"
	"testing"
	"time"
)

func newTestGame(t *testing.T, ai AIHandler, humans int) (*Game, []*Player) {
	t.Helper()
	host := NewHumanPlayer("Host")
	g := NewGame("ABCDE", host, func(string, OutgoingMessage) {}, func(OutgoingMessage) {}, ai)
	players := []*Player{host}
	for i := 1; i < humans; i++ {
		p := NewHumanPlayer("P")
		if err := g.HandleJoin(p); err != nil {
			t.Fatal(err)
		}
		players = append(players, p)
	}
	t.Cleanup(g.Stop)
	return g, players
}

func msg(t *testing.T, typ string, data any) IncomingMessage {
	t.Helper()
	raw, err := json.Marshal(data)
	if err != nil {
		t.Fatal(err)
	}
	return IncomingMessage{Type: typ, Data: raw}
}

// Adding a player mid-game used to leave them without a chain, so the next
// turn timer panicked with an index out of range and crashed the server.
func TestLobbyOnlyActionsRejectedMidGame(t *testing.T) {
	g, ps := newTestGame(t, nil, 3)
	host := ps[0]
	g.HandleMessage(host.ID, IncomingMessage{Type: MsgStartGame})

	g.HandleMessage(host.ID, IncomingMessage{Type: MsgAddAI})
	g.HandleMessage(host.ID, msg(t, MsgKickPlayer, map[string]string{"playerId": ps[1].ID}))
	g.mu.Lock()
	seq := g.turnSeq
	g.mu.Unlock()
	g.HandleMessage(host.ID, IncomingMessage{Type: MsgStartGame})
	g.HandleMessage(host.ID, IncomingMessage{Type: MsgPlayAgain})

	g.mu.Lock()
	defer g.mu.Unlock()
	if n := g.State.PlayerCount(); n != 3 {
		t.Errorf("players = %d, want 3 (no add or kick mid-game)", n)
	}
	if g.turnSeq != seq || g.State.Phase != PhasePlaying || g.State.Round != 0 {
		t.Error("start_game or play_again restarted a game in progress")
	}
	g.forceSubmitAll() // what the turn timer does; must not panic
	if !g.State.AllSubmitted() {
		t.Error("round not complete after forceSubmitAll")
	}
}

func TestHandleJoinErrors(t *testing.T) {
	g, ps := newTestGame(t, nil, MaxPlayers)
	if err := g.HandleJoin(NewHumanPlayer("X")); !errors.Is(err, ErrGameFull) {
		t.Errorf("join full game: err = %v, want ErrGameFull", err)
	}
	g.HandleMessage(ps[1].ID, msg(t, MsgKickPlayer, map[string]string{"playerId": ps[2].ID})) // not host: ignored
	g.HandleMessage(ps[0].ID, msg(t, MsgKickPlayer, map[string]string{"playerId": ps[2].ID}))
	g.HandleMessage(ps[0].ID, IncomingMessage{Type: MsgStartGame})
	if err := g.HandleJoin(NewHumanPlayer("X")); !errors.Is(err, ErrGameStarted) {
		t.Errorf("join started game: err = %v, want ErrGameStarted", err)
	}
}

func TestKickCallsOnRemoveAndIgnoresKickedPlayer(t *testing.T) {
	g, ps := newTestGame(t, nil, 3)
	var removed []string
	g.SetOnRemove(func(id string) { removed = append(removed, id) })
	g.HandleMessage(ps[0].ID, msg(t, MsgKickPlayer, map[string]string{"playerId": ps[1].ID}))
	g.HandleMessage(ps[0].ID, msg(t, MsgKickPlayer, map[string]string{"playerId": "nobody"}))
	if len(removed) != 1 || removed[0] != ps[1].ID {
		t.Fatalf("onRemove calls = %v, want [%s]", removed, ps[1].ID)
	}
	// The kicked player's messages are ignored.
	g.State.Phase = PhaseReveal
	g.HandleMessage(ps[1].ID, msg(t, MsgSubmitVotes, map[string]any{}))
	if g.State.VotesSubmitted[ps[1].ID] {
		t.Error("kicked player was able to vote")
	}
}

func TestVotesAreValidated(t *testing.T) {
	g, ps := newTestGame(t, nil, 2)
	g.State.Phase = PhaseReveal
	g.State.Chains = []*Chain{
		{OwnerID: ps[0].ID, Entries: []ChainEntry{{PlayerID: ps[1].ID, Type: TurnDraw}, {PlayerID: ps[0].ID, Type: TurnGuess}}},
		{OwnerID: ps[1].ID},
	}
	stuffed := make([]int, 1000) // chain 0, a thousand times
	stuffed = append(stuffed, -1, 99)
	g.HandleMessage(ps[0].ID, msg(t, MsgSubmitVotes, map[string]any{"successChains": stuffed, "favDrawing": "0:1"}))
	g.HandleMessage(ps[1].ID, msg(t, MsgSubmitVotes, map[string]any{"successChains": []int{0, 0}, "favDrawing": "0:0"}))

	if got := g.State.Votes[ps[0].ID]; len(got.SuccessChains) != 1 || got.FavDrawing != "" {
		t.Errorf("vote = %+v, want one chain and no favourite (0:1 is a guess)", got)
	}
	// Chain 0's owner gets one point per voter, and ps[1] drew the favourite.
	if s := g.State.Scores[ps[0].ID]; s != 2 {
		t.Errorf("owner score = %d, want 2", s)
	}
	if s := g.State.Scores[ps[1].ID]; s != 1 {
		t.Errorf("artist score = %d, want 1", s)
	}
}

// blockingAI holds every call until released.
type blockingAI struct {
	started chan struct{}
	release chan struct{}
}

func (a *blockingAI) GuessDrawing(string, *Character) (string, error) {
	a.started <- struct{}{}
	<-a.release
	return "late guess", nil
}

func (a *blockingAI) DrawPrompt(string, *Character) (string, error) {
	a.started <- struct{}{}
	<-a.release
	return "", nil
}

// An AI result that arrives after its turn timed out must not be recorded
// against whatever turn is in progress by then.
func TestLateAIResultDiscarded(t *testing.T) {
	ai := &blockingAI{started: make(chan struct{}, 8), release: make(chan struct{})}
	g, ps := newTestGame(t, ai, 2)
	g.HandleMessage(ps[0].ID, IncomingMessage{Type: MsgAddAI})
	g.HandleMessage(ps[0].ID, IncomingMessage{Type: MsgStartGame})
	<-ai.started

	// The turn times out while the AI is still thinking.
	g.mu.Lock()
	g.forceSubmitAll()
	g.turnSeq++ // as starting the next turn does
	entries := 0
	for _, c := range g.State.Chains {
		entries += len(c.Entries)
	}
	g.mu.Unlock()

	close(ai.release)

	// Give the AI goroutine time to (wrongly) record its result.
	time.Sleep(200 * time.Millisecond)
	g.mu.Lock()
	defer g.mu.Unlock()
	after := 0
	for _, c := range g.State.Chains {
		after += len(c.Entries)
	}
	if after != entries {
		t.Errorf("chain entries went from %d to %d: late AI result was recorded", entries, after)
	}
}

func TestLastHumanLeavingStopsGame(t *testing.T) {
	g, ps := newTestGame(t, nil, 1)
	g.HandleMessage(ps[0].ID, IncomingMessage{Type: MsgAddAI})
	g.HandleMessage(ps[0].ID, IncomingMessage{Type: MsgStartGame})
	g.HandleDisconnect(ps[0].ID)
	g.mu.Lock()
	defer g.mu.Unlock()
	if !g.stopped || g.timer != nil {
		t.Error("game kept running after the last human left")
	}
}

func types(msgs []OutgoingMessage) []string {
	var out []string
	for _, m := range msgs {
		out = append(out, m.Type)
	}
	return out
}

func equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestPlayerRemovedWhenGraceExpires(t *testing.T) {
	g, ps := newTestGame(t, nil, 2)
	g.reconnectGrace = 20 * time.Millisecond
	if g.AttachClient(ps[1].Token) == nil {
		t.Fatal("attach failed")
	}
	g.DetachClient(ps[1].ID)
	if g.FindPlayerByToken(ps[1].Token) == nil {
		t.Fatal("player removed before their grace period ended")
	}
	time.Sleep(100 * time.Millisecond)
	if g.FindPlayerByToken(ps[1].Token) != nil {
		t.Error("player kept after their grace period ended")
	}
}

func TestReconnectCancelsRemoval(t *testing.T) {
	g, ps := newTestGame(t, nil, 2)
	g.reconnectGrace = 20 * time.Millisecond
	g.AttachClient(ps[1].Token)
	g.DetachClient(ps[1].ID)
	if g.AttachClient(ps[1].Token) == nil {
		t.Fatal("reconnect within the grace period was refused")
	}
	time.Sleep(100 * time.Millisecond)
	if g.FindPlayerByToken(ps[1].Token) == nil {
		t.Error("player removed although they reconnected")
	}
}

// A connection replaced by a newer one closing must not start the grace
// period, whichever order the two arrive in.
func TestReplacedConnectionClosingKeepsPlayer(t *testing.T) {
	g, ps := newTestGame(t, nil, 2)
	g.reconnectGrace = 20 * time.Millisecond
	g.AttachClient(ps[1].Token) // old
	g.AttachClient(ps[1].Token) // new
	g.DetachClient(ps[1].ID)    // old closes
	time.Sleep(100 * time.Millisecond)
	if g.FindPlayerByToken(ps[1].Token) == nil {
		t.Error("player removed while their new connection was open")
	}
}

func TestInitialStateResumesPhase(t *testing.T) {
	g, ps := newTestGame(t, nil, 2)
	if got := types(g.InitialState(ps[1].ID)); !equal(got, []string{MsgGameState}) {
		t.Errorf("lobby: got %v", got)
	}

	g.HandleMessage(ps[0].ID, IncomingMessage{Type: MsgStartGame})
	if got := types(g.InitialState(ps[1].ID)); !equal(got, []string{MsgGameState, MsgTurnStart, MsgTurnTick}) {
		t.Errorf("mid-turn: got %v", got)
	}
	g.mu.Lock()
	g.submitted[ps[1].ID] = true
	g.mu.Unlock()
	if got := types(g.InitialState(ps[1].ID)); !equal(got, []string{MsgGameState, MsgWaiting}) {
		t.Errorf("after submitting: got %v", got)
	}

	// Play every round out by letting each turn time out.
	for i := 0; i < 2; i++ {
		g.mu.Lock()
		g.forceSubmitAll()
		g.checkRoundComplete()
		g.mu.Unlock()
		time.Sleep(600 * time.Millisecond) // the gap before the next turn
	}
	if got := types(g.InitialState(ps[1].ID)); !equal(got, []string{MsgGameState, MsgGameOver}) {
		t.Errorf("reveal: got %v", got)
	}
	g.HandleMessage(ps[0].ID, msg(t, MsgSubmitVotes, map[string]any{}))
	g.HandleMessage(ps[1].ID, msg(t, MsgSubmitVotes, map[string]any{}))
	if got := types(g.InitialState(ps[1].ID)); !equal(got, []string{MsgGameState, MsgGameOver, MsgWaiting, MsgScoreUpdate}) {
		t.Errorf("after voting: got %v", got)
	}
}

// Clients send what they have when the countdown hits zero, so a drawing that
// arrives just after the deadline must be kept rather than replaced with the
// blank the timer fills in. An empty guess sent at time-out is a missed turn.
func TestSubmissionJustAfterDeadlineIsKept(t *testing.T) {
	g, ps := newTestGame(t, nil, 2)
	g.mu.Lock()
	g.State.TurnTime = 1
	g.mu.Unlock()
	g.HandleMessage(ps[0].ID, IncomingMessage{Type: MsgStartGame})

	time.Sleep(time.Second + 300*time.Millisecond) // past the deadline, inside the grace period
	drawing := pngDataURL(t, 600, 600)
	g.HandleMessage(ps[0].ID, msg(t, MsgSubmitDrawing, map[string]string{"drawing": drawing}))
	g.HandleMessage(ps[1].ID, msg(t, MsgSubmitDrawing, map[string]string{"drawing": drawing}))

	g.mu.Lock()
	for i, c := range g.State.Chains {
		if len(c.Entries) < 1 || c.Entries[0].Drawing != drawing {
			t.Errorf("chain %d: late drawing was not kept", i)
		}
	}
	round := g.State.Round
	g.mu.Unlock()
	if round != 1 {
		t.Fatalf("round = %d, want 1 once both drawings are in", round)
	}

	g.HandleMessage(ps[0].ID, msg(t, MsgSubmitGuess, map[string]string{"guess": "  "}))
	g.mu.Lock()
	defer g.mu.Unlock()
	for _, c := range g.State.Chains {
		if len(c.Entries) == 2 && c.Entries[1].PlayerID == ps[0].ID && c.Entries[1].Guess != "???" {
			t.Errorf("empty guess stored as %q, want ???", c.Entries[1].Guess)
		}
	}
}
