package game

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"log"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"time"
)

// MaxPlayers caps the players (human and AI) in one game.
const MaxPlayers = 8

// ReconnectGrace is how long a player whose connection drops keeps their
// place in the game. Reconnecting with their token within it resumes where
// they left off; after it they are removed as if they had left.
const ReconnectGrace = 30 * time.Second

var (
	ErrGameStarted = errors.New("game already started")
	ErrGameFull    = errors.New("game is full")
)

// Message types
const (
	// Client -> Server
	MsgJoin          = "join"
	MsgAddAI         = "add_ai"
	MsgStartGame     = "start_game"
	MsgSubmitDrawing = "submit_drawing"
	MsgSubmitGuess   = "submit_guess"
	MsgKickPlayer    = "kick_player"

	MsgSubmitVotes = "submit_votes"
	MsgPlayAgain   = "play_again"

	// Server -> Client
	MsgGameState     = "game_state"
	MsgPlayerJoined  = "player_joined"
	MsgPlayerLeft    = "player_left"
	MsgGameStarted   = "game_started"
	MsgTurnStart     = "turn_start"
	MsgTurnTick      = "turn_tick"
	MsgWaiting       = "waiting"
	MsgRoundComplete = "round_complete"
	MsgGameOver      = "game_over"
	MsgAIError       = "ai_error"
	MsgError         = "error"
	MsgScoreUpdate   = "score_update"
	MsgReturnToLobby = "return_to_lobby"
)

type IncomingMessage struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}

type OutgoingMessage struct {
	Type string      `json:"type"`
	Data interface{} `json:"data"`
}

type SendFunc func(playerID string, msg OutgoingMessage)
type BroadcastFunc func(msg OutgoingMessage)

// AIHandler plays AI players' turns. c is the character the AI player plays
// as, whose quirks flavour the result; it may be nil.
type AIHandler interface {
	GuessDrawing(imageDataURL string, c *Character) (string, error)
	DrawPrompt(prompt string, c *Character) (string, error)
}

type Game struct {
	mu         sync.Mutex
	State      *GameState
	send       SendFunc
	broadcast  BroadcastFunc
	ai         AIHandler
	timer      *time.Timer
	tickCancel chan struct{}   // closed to stop the tick goroutine
	submitted  map[string]bool // tracks submissions per round

	// turnSeq changes whenever a turn starts or the game is reset or stopped,
	// so an AI result that arrives late (after its turn timed out) is
	// discarded instead of being recorded against a later turn.
	turnSeq int
	// stopped is set once no human players remain; nothing more is scheduled.
	stopped bool

	// onRemove is called (with the lock held) when a player is kicked, so the
	// connection layer can drop their connection.
	onRemove func(playerID string)

	// conns counts open connections; idleSince is when it last became 0.
	conns     int
	idleSince time.Time

	// playerConns counts each player's open connections (a new one can open
	// before the one it replaces has closed). graceTimers holds, for each
	// player with none, the timer that removes them once reconnectGrace
	// passes.
	playerConns    map[string]int
	graceTimers    map[string]*time.Timer
	reconnectGrace time.Duration

	// turnDeadline is when the current turn's timer fires, so a player who
	// reconnects mid-turn can be told how long is left.
	turnDeadline time.Time
	// votingResult is the score_update sent once everyone has voted, kept so
	// it can be sent again to a player who reconnects. nil until then.
	votingResult map[string]interface{}
}

func NewGame(code string, host *Player, send SendFunc, broadcast BroadcastFunc, ai AIHandler) *Game {
	return &Game{
		State:     NewGameState(code, host),
		send:      send,
		broadcast: broadcast,
		ai:        ai,
		submitted: make(map[string]bool),
		idleSince: time.Now(),

		playerConns:    make(map[string]int),
		graceTimers:    make(map[string]*time.Timer),
		reconnectGrace: ReconnectGrace,
	}
}

// SetOnRemove registers a callback run when a player is kicked. It is called
// with the game lock held, so it must not block or call back into the game.
func (g *Game) SetOnRemove(fn func(playerID string)) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.onRemove = fn
}

// recoverPanic logs and swallows a panic. It is deferred at the top of every
// goroutine the game starts: a panic there would otherwise crash the whole
// server, ending every game, not just this one.
func (g *Game) recoverPanic(where string) {
	if r := recover(); r != nil {
		log.Printf("[game %s] recovered panic in %s: %v\n%s", g.State.Code, where, r, debug.Stack())
	}
}

func (g *Game) sendError(playerID, message string) {
	g.send(playerID, OutgoingMessage{Type: MsgError, Data: map[string]string{"message": message}})
}

func (g *Game) HandleMessage(playerID string, msg IncomingMessage) {
	g.mu.Lock()
	defer g.mu.Unlock()

	// A player who has been kicked may still have a connection open for a
	// moment; ignore anything they send.
	if g.State.FindPlayer(playerID) == nil {
		return
	}

	switch msg.Type {
	case MsgAddAI:
		g.handleAddAI(playerID)
	case MsgStartGame:
		g.handleStartGame(playerID)
	case MsgSubmitDrawing:
		g.handleSubmitDrawing(playerID, msg.Data)
	case MsgSubmitGuess:
		g.handleSubmitGuess(playerID, msg.Data)
	case MsgKickPlayer:
		g.handleKickPlayer(playerID, msg.Data)
	case MsgSubmitVotes:
		g.handleSubmitVotes(playerID, msg.Data)
	case MsgPlayAgain:
		g.handlePlayAgain(playerID)
	}
}

// HandleJoin adds player to the game, or reports why it can't.
func (g *Game) HandleJoin(player *Player) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	if g.State.Phase != PhaseLobby || g.stopped {
		return ErrGameStarted
	}
	if g.State.PlayerCount() >= MaxPlayers {
		return ErrGameFull
	}

	g.State.AddPlayer(player)
	g.broadcast(OutgoingMessage{Type: MsgPlayerJoined, Data: map[string]interface{}{
		"player": player,
	}})
	return nil
}

// FindPlayerByToken returns the human player holding token, or nil.
func (g *Game) FindPlayerByToken(token string) *Player {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.State.FindPlayerByToken(token)
}

// InitialState is what a player is sent when they connect: the game_state
// message, then whatever they need to pick up the current phase where they
// left off if they are reconnecting. It is built under the lock so it can't
// race with game updates.
func (g *Game) InitialState(playerID string) []OutgoingMessage {
	g.mu.Lock()
	defer g.mu.Unlock()
	players := make([]Player, len(g.State.Players))
	for i, p := range g.State.Players {
		players[i] = *p
	}
	msgs := []OutgoingMessage{{Type: MsgGameState, Data: map[string]interface{}{
		"code":        g.State.Code,
		"phase":       g.State.Phase,
		"players":     players,
		"round":       g.State.Round,
		"totalRounds": g.State.TotalRounds,
		"hostId":      g.State.HostID,
		"playerId":    playerID,
		"scores":      g.State.Scores,
	}}}
	waiting := OutgoingMessage{Type: MsgWaiting, Data: nil}

	switch g.State.Phase {
	case PhasePlaying:
		if g.submitted[playerID] {
			msgs = append(msgs, waiting)
			break
		}
		for _, info := range g.State.GetTurnInfos() {
			if info.PlayerID != playerID {
				continue
			}
			remaining := int(time.Until(g.turnDeadline).Round(time.Second) / time.Second)
			msgs = append(msgs,
				OutgoingMessage{Type: MsgTurnStart, Data: map[string]interface{}{
					"round":       g.State.Round,
					"totalRounds": g.State.TotalRounds,
					"turnType":    info.TurnType,
					"prompt":      info.Prompt,
					"timeLimit":   g.State.TurnTime,
				}},
				OutgoingMessage{Type: MsgTurnTick, Data: map[string]int{"remaining": max(remaining, 0)}},
			)
		}
	case PhaseReveal:
		msgs = append(msgs, OutgoingMessage{Type: MsgGameOver, Data: map[string]interface{}{
			"chains": g.State.GetChains(),
			"scores": g.State.Scores,
		}})
		if g.State.VotesSubmitted[playerID] {
			msgs = append(msgs, waiting)
		}
		if g.votingResult != nil {
			msgs = append(msgs, OutgoingMessage{Type: MsgScoreUpdate, Data: g.votingResult})
		}
	}
	return msgs
}

// AttachClient is called when a connection opens with token. It returns the
// player holding the token, or nil if there is none, and ends any grace
// period the player was in.
func (g *Game) AttachClient(token string) *Player {
	g.mu.Lock()
	defer g.mu.Unlock()
	p := g.State.FindPlayerByToken(token)
	if p == nil {
		return nil
	}
	g.conns++
	g.playerConns[p.ID]++
	g.cancelGrace(p.ID)
	return p
}

// DetachClient is called when a connection AttachClient accepted closes. If
// it was the player's last one, their grace period starts.
func (g *Game) DetachClient(playerID string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.conns--
	if g.conns <= 0 {
		g.conns = 0
		g.idleSince = time.Now()
	}
	g.playerConns[playerID]--
	if g.playerConns[playerID] > 0 {
		return
	}
	delete(g.playerConns, playerID)
	if g.stopped || g.State.FindPlayer(playerID) == nil {
		return // kicked, or the game is over
	}
	var t *time.Timer
	t = time.AfterFunc(g.reconnectGrace, func() {
		defer g.recoverPanic("reconnect grace")
		g.mu.Lock()
		defer g.mu.Unlock()
		if g.graceTimers[playerID] != t {
			return // they reconnected in the meantime
		}
		delete(g.graceTimers, playerID)
		log.Printf("[game %s] player %s did not reconnect in time", g.State.Code, playerID)
		g.removePlayer(playerID)
	})
	g.graceTimers[playerID] = t
}

func (g *Game) cancelGrace(playerID string) {
	if t := g.graceTimers[playerID]; t != nil {
		t.Stop()
		delete(g.graceTimers, playerID)
	}
}

// IdleFor reports how long the game has had no open connections (0 if it
// has some).
func (g *Game) IdleFor(now time.Time) time.Duration {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.conns > 0 {
		return 0
	}
	return now.Sub(g.idleSince)
}

// Stop cancels the game's timers and makes it ignore pending AI results. It
// is called when the game is removed from the hub.
func (g *Game) Stop() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.stopLocked()
}

func (g *Game) stopLocked() {
	g.stopped = true
	g.turnSeq++
	g.stopTimer()
	for id := range g.graceTimers {
		g.cancelGrace(id)
	}
}

// HandleDisconnect removes a player who has left the game for good.
func (g *Game) HandleDisconnect(playerID string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.removePlayer(playerID)
}

func (g *Game) removePlayer(playerID string) {
	g.cancelGrace(playerID)
	p := g.State.FindPlayer(playerID)
	if p == nil {
		return
	}

	if g.State.Phase == PhasePlaying && !g.submitted[playerID] {
		// Auto-submit blank
		chainIdx, turnType := g.State.GetAssignment(p.Index)
		if turnType == TurnDraw {
			g.State.Chains[chainIdx].Entries = append(g.State.Chains[chainIdx].Entries, ChainEntry{
				PlayerID: playerID, Type: TurnDraw, Drawing: "",
			})
		} else {
			g.State.Chains[chainIdx].Entries = append(g.State.Chains[chainIdx].Entries, ChainEntry{
				PlayerID: playerID, Type: TurnGuess, Guess: "???",
			})
		}
		g.submitted[playerID] = true
		g.checkRoundComplete()
	}

	if g.State.Phase == PhaseReveal && !g.State.VotesSubmitted[playerID] {
		g.State.VotesSubmitted[playerID] = true
		g.State.Votes[playerID] = &PlayerVote{}
		g.checkAllVotesIn()
	}

	g.State.RemovePlayer(playerID)
	g.broadcast(OutgoingMessage{Type: MsgPlayerLeft, Data: map[string]interface{}{
		"playerId": playerID,
		"hostId":   g.State.HostID,
	}})

	// With no humans left, stop: otherwise the turn timers would keep the
	// game running, and AI players would keep calling the paid AI API, for
	// nobody.
	if len(g.State.HumanPlayers()) == 0 {
		g.stopLocked()
	}
}

func (g *Game) handleAddAI(playerID string) {
	if playerID != g.State.HostID {
		g.sendError(playerID, "only host can add AI")
		return
	}
	// Players can only change in the lobby: each round assigns every player a
	// chain by index, so a player added mid-game would have no chain.
	if g.State.Phase != PhaseLobby {
		g.sendError(playerID, "game already started")
		return
	}
	if g.State.PlayerCount() >= MaxPlayers {
		g.sendError(playerID, "game is full")
		return
	}
	ai := g.State.NewAIPlayer()
	g.State.AddPlayer(ai)
	g.broadcast(OutgoingMessage{Type: MsgPlayerJoined, Data: map[string]interface{}{
		"player": ai,
	}})
}

func (g *Game) handleStartGame(playerID string) {
	if playerID != g.State.HostID {
		g.sendError(playerID, "only host can start")
		return
	}
	// Starting again mid-game would restart the rounds (and their AI turns)
	// as often as the host liked.
	if g.State.Phase != PhaseLobby {
		g.sendError(playerID, "game already started")
		return
	}
	if g.State.PlayerCount() < 2 {
		g.send(playerID, OutgoingMessage{Type: MsgError, Data: map[string]string{"message": "need at least 2 players"}})
		return
	}
	log.Printf("[game %s] starting with %d players", g.State.Code, g.State.PlayerCount())
	g.State.Phase = PhasePlaying
	g.State.InitChains()
	g.submitted = make(map[string]bool)

	g.broadcast(OutgoingMessage{Type: MsgGameStarted, Data: nil})
	g.startTurn()
}

func (g *Game) startTurn() {
	if g.stopped {
		return
	}
	g.turnSeq++
	seq := g.turnSeq
	turnType := "draw"
	if g.State.Round%2 == 1 {
		turnType = "guess"
	}
	log.Printf("[game %s] round %d/%d starting (%s)", g.State.Code, g.State.Round+1, g.State.TotalRounds, turnType)

	g.submitted = make(map[string]bool)
	infos := g.State.GetTurnInfos()

	for _, info := range infos {
		p := g.State.FindPlayer(info.PlayerID)
		if p == nil {
			continue
		}

		turnData := map[string]interface{}{
			"round":       g.State.Round,
			"totalRounds": g.State.TotalRounds,
			"turnType":    info.TurnType,
			"prompt":      info.Prompt,
			"timeLimit":   g.State.TurnTime,
		}

		if p.Type == AIPlayer {
			go g.handleAITurn(info, seq)
		} else {
			g.send(info.PlayerID, OutgoingMessage{Type: MsgTurnStart, Data: turnData})
		}
	}

	// Start turn timer
	g.startTimer()
}

func (g *Game) stopTimer() {
	if g.timer != nil {
		g.timer.Stop()
		g.timer = nil
	}
	if g.tickCancel != nil {
		close(g.tickCancel)
		g.tickCancel = nil
	}
}

// submitGrace is how long after a turn's deadline the server still accepts
// submissions, so a drawing sent as the clock runs out isn't lost to the
// blank the timer would otherwise fill in.
const submitGrace = 3 * time.Second

func (g *Game) startTimer() {
	g.stopTimer()

	turn := time.Duration(g.State.TurnTime) * time.Second
	g.turnDeadline = time.Now().Add(turn)
	// Clients send whatever they have when the countdown reaches zero, so
	// wait a little past the deadline for those submissions to arrive before
	// filling the rest with blanks.
	g.timer = time.AfterFunc(turn+submitGrace, func() {
		defer g.recoverPanic("turn timer")
		g.mu.Lock()
		defer g.mu.Unlock()
		g.forceSubmitAll()
		g.checkRoundComplete()
	})

	// Tick every second — exits when tickCancel is closed
	done := make(chan struct{})
	g.tickCancel = done
	remaining := g.State.TurnTime
	go func() {
		defer g.recoverPanic("turn ticker")
		for remaining > 0 {
			select {
			case <-done:
				return
			case <-time.After(1 * time.Second):
			}
			remaining--
			g.mu.Lock()
			if g.State.Phase != PhasePlaying {
				g.mu.Unlock()
				return
			}
			g.broadcast(OutgoingMessage{Type: MsgTurnTick, Data: map[string]int{"remaining": remaining}})
			g.mu.Unlock()
		}
	}()
}

// forceSubmitAll submits a blank entry for every chain still waiting for one
// this round. It goes by the chains rather than by who has submitted, so the
// round always completes, even if players leaving mid-game have shifted
// which chain each player is assigned.
func (g *Game) forceSubmitAll() {
	for _, p := range g.State.Players {
		chainIdx, turnType := g.State.GetAssignment(p.Index)
		if chainIdx < 0 || chainIdx >= len(g.State.Chains) {
			continue
		}
		if len(g.State.Chains[chainIdx].Entries) > g.State.Round {
			g.submitted[p.ID] = true
			continue
		}
		if turnType == TurnDraw {
			g.State.Chains[chainIdx].Entries = append(g.State.Chains[chainIdx].Entries, ChainEntry{
				PlayerID: p.ID, Type: TurnDraw, Drawing: "",
			})
		} else {
			g.State.Chains[chainIdx].Entries = append(g.State.Chains[chainIdx].Entries, ChainEntry{
				PlayerID: p.ID, Type: TurnGuess, Guess: "???",
			})
		}
		g.submitted[p.ID] = true
	}
}

// handleAITurn plays one turn for an AI player. The AI call can take a long
// time, so it runs without the game lock, and its result is only recorded if
// the same turn is still in progress.
func (g *Game) handleAITurn(info TurnInfo, seq int) {
	defer g.recoverPanic("AI turn")

	g.mu.Lock()
	ai := g.ai
	round := g.State.Round
	playerName := "unknown"
	var character *Character
	if p := g.State.FindPlayer(info.PlayerID); p != nil {
		playerName = p.Name
		character = p.Character
	}
	g.mu.Unlock()

	var result string
	var err error
	if ai != nil {
		if info.TurnType == TurnGuess {
			log.Printf("[game %s] AI %q guessing drawing (round %d, chain %d, prompt_size=%d)",
				g.State.Code, playerName, round, info.ChainIdx, len(info.Prompt))
			result, err = ai.GuessDrawing(info.Prompt, character)
		} else {
			log.Printf("[game %s] AI %q drawing prompt=%q (round %d, chain %d)",
				g.State.Code, playerName, info.Prompt, round, info.ChainIdx)
			result, err = ai.DrawPrompt(info.Prompt, character)
		}
	}

	g.mu.Lock()
	defer g.mu.Unlock()
	if g.turnSeq != seq || g.State.Phase != PhasePlaying || g.submitted[info.PlayerID] {
		log.Printf("[game %s] AI %q result arrived after its turn ended, discarding", g.State.Code, playerName)
		return
	}

	switch {
	case ai == nil:
		// No AI handler: submit a placeholder.
		if info.TurnType == TurnDraw {
			result = ""
		} else {
			result = "???"
		}
	case err != nil && info.TurnType == TurnGuess:
		log.Printf("[game %s] AI %q guess failed, using original prompt: %v", g.State.Code, playerName, err)
		// Fall back to the chain's original word
		result = g.State.Chains[info.ChainIdx].OriginalWord
	case err != nil:
		log.Printf("[game %s] AI %q draw failed, using fallback: %v", g.State.Code, playerName, err)
		// Fall back to the most recent drawing in the chain, or a placeholder
		result = aiFallbackDrawing(g.State.Chains[info.ChainIdx])
	}

	if info.TurnType == TurnDraw {
		g.State.SubmitDrawing(info.PlayerID, result)
	} else {
		g.State.SubmitGuess(info.PlayerID, Truncate(strings.TrimSpace(result), MaxGuessLen))
	}
	g.submitted[info.PlayerID] = true
	g.checkRoundComplete()
}

// aiFallbackDrawing returns the most recent drawing in the chain, or a
// small placeholder SVG of a broken robot if no previous drawing exists.
func aiFallbackDrawing(chain *Chain) string {
	for i := len(chain.Entries) - 1; i >= 0; i-- {
		if chain.Entries[i].Type == TurnDraw && chain.Entries[i].Drawing != "" {
			return chain.Entries[i].Drawing
		}
	}
	// Minimal inline SVG placeholder
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="200" height="200" viewBox="0 0 200 200">` +
		`<rect width="200" height="200" fill="#fff"/>` +
		`<rect x="60" y="40" width="80" height="60" rx="10" fill="#888"/>` +
		`<rect x="70" y="110" width="60" height="50" rx="5" fill="#888"/>` +
		`<circle cx="82" cy="65" r="8" fill="#fff"/>` +
		`<circle cx="118" cy="65" r="8" fill="#fff"/>` +
		`<line x1="82" y1="82" x2="118" y2="82" stroke="#fff" stroke-width="3" stroke-dasharray="6,4"/>` +
		`<line x1="55" y1="120" x2="40" y2="145" stroke="#888" stroke-width="6" stroke-linecap="round"/>` +
		`<line x1="145" y1="120" x2="155" y2="100" stroke="#888" stroke-width="6" stroke-linecap="round"/>` +
		`<line x1="155" y1="100" x2="165" y2="115" stroke="#888" stroke-width="6" stroke-linecap="round"/>` +
		`<text x="100" y="185" text-anchor="middle" font-size="14" fill="#888">AI broke</text>` +
		`</svg>`
	return "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(svg))
}

type submitDrawingData struct {
	Drawing string `json:"drawing"`
}

func (g *Game) handleSubmitDrawing(playerID string, data json.RawMessage) {
	if g.submitted[playerID] {
		return
	}
	var d submitDrawingData
	if err := json.Unmarshal(data, &d); err != nil {
		g.sendError(playerID, "invalid data")
		return
	}
	if len(d.Drawing) > MaxDrawingBytes {
		g.sendError(playerID, "drawing too large")
		return
	}
	if !ValidDrawing(d.Drawing) {
		g.sendError(playerID, "invalid drawing")
		return
	}
	if g.State.Phase != PhasePlaying || !g.State.SubmitDrawing(playerID, d.Drawing) {
		g.sendError(playerID, "cannot submit drawing now")
		return
	}
	g.submitted[playerID] = true
	g.send(playerID, OutgoingMessage{Type: MsgWaiting, Data: nil})
	g.checkRoundComplete()
}

type submitGuessData struct {
	Guess string `json:"guess"`
}

func (g *Game) handleSubmitGuess(playerID string, data json.RawMessage) {
	if g.submitted[playerID] {
		return
	}
	var d submitGuessData
	if err := json.Unmarshal(data, &d); err != nil {
		g.sendError(playerID, "invalid data")
		return
	}
	d.Guess = Truncate(strings.TrimSpace(d.Guess), MaxGuessLen)
	if d.Guess == "" {
		// Sent when time ran out with nothing typed; same as a missed turn.
		d.Guess = "???"
	}
	if g.State.Phase != PhasePlaying || !g.State.SubmitGuess(playerID, d.Guess) {
		g.sendError(playerID, "cannot submit guess now")
		return
	}
	g.submitted[playerID] = true
	g.send(playerID, OutgoingMessage{Type: MsgWaiting, Data: nil})
	g.checkRoundComplete()
}

func (g *Game) checkRoundComplete() {
	if !g.State.AllSubmitted() {
		return
	}
	log.Printf("[game %s] round %d complete, all submitted", g.State.Code, g.State.Round+1)
	g.stopTimer()

	g.broadcast(OutgoingMessage{Type: MsgRoundComplete, Data: map[string]int{
		"round": g.State.Round,
	}})

	if g.State.AdvanceRound() {
		// Game over — enter reveal phase, prepare for voting
		g.State.Votes = make(map[string]*PlayerVote)
		g.State.VotesSubmitted = make(map[string]bool)
		g.votingResult = nil

		// AI players auto-submit empty votes
		for _, p := range g.State.Players {
			if p.Type == AIPlayer {
				g.State.VotesSubmitted[p.ID] = true
				g.State.Votes[p.ID] = &PlayerVote{}
			}
		}

		g.broadcast(OutgoingMessage{Type: MsgGameOver, Data: map[string]interface{}{
			"chains": g.State.GetChains(),
			"scores": g.State.Scores,
		}})
		return
	}

	// Small delay before next turn
	time.AfterFunc(500*time.Millisecond, func() {
		defer g.recoverPanic("next turn")
		g.mu.Lock()
		defer g.mu.Unlock()
		if g.State.Phase == PhasePlaying {
			g.startTurn()
		}
	})
}

func (g *Game) checkAllVotesIn() {
	for _, p := range g.State.HumanPlayers() {
		if !g.State.VotesSubmitted[p.ID] {
			return
		}
	}
	log.Printf("[game %s] all votes in", g.State.Code)

	// Tally success votes: each thumbs-up on a chain gives 1 point to the chain owner
	for _, vote := range g.State.Votes {
		for _, chainIdx := range vote.SuccessChains {
			if chainIdx >= 0 && chainIdx < len(g.State.Chains) {
				ownerID := g.State.Chains[chainIdx].OwnerID
				g.State.Scores[ownerID]++
			}
		}
	}

	// Tally favourite drawing votes: most-picked drawing's author gets bonus point
	favCounts := make(map[string]int)
	for _, vote := range g.State.Votes {
		if vote.FavDrawing != "" {
			favCounts[vote.FavDrawing]++
		}
	}
	bestKey := ""
	bestCount := 0
	for key, count := range favCounts {
		if count > bestCount {
			bestCount = count
			bestKey = key
		}
	}
	if bestKey != "" {
		// Keys were validated when the votes were submitted.
		if ci, ei, ok := g.parseFavKey(bestKey); ok {
			authorID := g.State.Chains[ci].Entries[ei].PlayerID
			g.State.Scores[authorID]++
		}
	}

	g.votingResult = map[string]interface{}{
		"scores":     g.State.Scores,
		"favDrawing": bestKey,
		"votingDone": true,
	}
	g.broadcast(OutgoingMessage{Type: MsgScoreUpdate, Data: g.votingResult})
}

type kickData struct {
	PlayerID string `json:"playerId"`
}

func (g *Game) handleKickPlayer(playerID string, data json.RawMessage) {
	if playerID != g.State.HostID {
		g.sendError(playerID, "only host can kick")
		return
	}
	// Removing a player mid-game would leave their chain without entries.
	if g.State.Phase != PhaseLobby {
		g.sendError(playerID, "players can only be removed in the lobby")
		return
	}
	var d kickData
	if err := json.Unmarshal(data, &d); err != nil {
		return
	}
	if d.PlayerID == playerID || g.State.FindPlayer(d.PlayerID) == nil {
		return // can't kick yourself, or someone who isn't here
	}
	g.State.RemovePlayer(d.PlayerID)
	g.cancelGrace(d.PlayerID)
	if g.onRemove != nil {
		g.onRemove(d.PlayerID)
	}
	g.broadcast(OutgoingMessage{Type: MsgPlayerLeft, Data: map[string]interface{}{
		"playerId": d.PlayerID,
		"hostId":   g.State.HostID,
	}})
}

type submitVotesData struct {
	SuccessChains []int  `json:"successChains"`
	FavDrawing    string `json:"favDrawing"` // "chainIdx:entryIdx"
}

func (g *Game) handleSubmitVotes(playerID string, data json.RawMessage) {
	if g.State.Phase != PhaseReveal {
		g.sendError(playerID, "not in reveal phase")
		return
	}
	if g.State.VotesSubmitted[playerID] {
		return
	}
	var d submitVotesData
	if err := json.Unmarshal(data, &d); err != nil {
		g.sendError(playerID, "invalid data")
		return
	}

	// Each chain can get at most one vote from each player: without this a
	// player could list the same chain thousands of times in one message.
	seen := make(map[int]bool)
	var chains []int
	for _, ci := range d.SuccessChains {
		if ci >= 0 && ci < len(g.State.Chains) && !seen[ci] {
			seen[ci] = true
			chains = append(chains, ci)
		}
	}
	fav := ""
	if ci, ei, ok := g.parseFavKey(d.FavDrawing); ok {
		fav = strconv.Itoa(ci) + ":" + strconv.Itoa(ei)
	}

	g.State.Votes[playerID] = &PlayerVote{SuccessChains: chains, FavDrawing: fav}
	g.State.VotesSubmitted[playerID] = true
	g.send(playerID, OutgoingMessage{Type: MsgWaiting, Data: nil})
	g.checkAllVotesIn()
}

// parseFavKey parses a favourite-drawing key ("chainIdx:entryIdx") and
// reports whether it names a drawing in this game.
func (g *Game) parseFavKey(key string) (ci, ei int, ok bool) {
	a, b, found := strings.Cut(key, ":")
	if !found {
		return 0, 0, false
	}
	ci, err1 := strconv.Atoi(a)
	ei, err2 := strconv.Atoi(b)
	if err1 != nil || err2 != nil || ci < 0 || ci >= len(g.State.Chains) {
		return 0, 0, false
	}
	entries := g.State.Chains[ci].Entries
	if ei < 0 || ei >= len(entries) || entries[ei].Type != TurnDraw {
		return 0, 0, false
	}
	return ci, ei, true
}

func (g *Game) handlePlayAgain(playerID string) {
	if playerID != g.State.HostID {
		g.sendError(playerID, "only host can restart")
		return
	}
	if g.State.Phase != PhaseReveal {
		g.sendError(playerID, "game is not over yet")
		return
	}
	log.Printf("[game %s] play again requested by host", g.State.Code)
	g.stopTimer()
	g.turnSeq++
	g.State.ResetForNewGame()
	g.submitted = make(map[string]bool)
	g.votingResult = nil
	g.broadcast(OutgoingMessage{Type: MsgReturnToLobby, Data: map[string]interface{}{
		"players": g.State.Players,
		"scores":  g.State.Scores,
		"hostId":  g.State.HostID,
	}})
}

func (g *Game) IsEmpty() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	humanCount := 0
	for _, p := range g.State.Players {
		if p.Type == HumanPlayer {
			humanCount++
		}
	}
	return humanCount == 0
}
