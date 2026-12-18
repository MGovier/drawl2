package game

import "math/rand"

// RobotAvatars are the robot portraits AI players appear as, one per
// character. A game can be all AI apart from the host, so there are
// MaxPlayers of them.
var RobotAvatars = []string{"teal", "gold", "steel", "sky", "peach", "slate", "tangerine", "berry"}

// HumanAvatars are the portraits human players appear as. A game can be all
// humans, so there are MaxPlayers of them too. The two sets share no names,
// so no two players in a game ever look alike.
var HumanAvatars = []string{"overalls", "smock", "headscarf", "hoodie", "apron", "stripes", "beanie", "cardigan"}

// Character is an AI player's persona. Each one owns an avatar, so an AI
// player always looks like itself, and its quirks are written into the
// prompts it draws and guesses with.
type Character struct {
	Name   string
	Avatar string
	// Tagline is a one-line description shown to players.
	Tagline string
	// DrawStyle and GuessStyle are added to the image and vision prompts.
	// They flavour the result without stopping it being a genuine attempt.
	DrawStyle  string
	GuessStyle string
}

// Characters is the roster of AI players, one per avatar.
var Characters = []Character{
	{
		Name:       "Bristle",
		Avatar:     "teal",
		Tagline:    "Eager. Very eager. Paints with gusto.",
		DrawStyle:  "The artist is wildly enthusiastic: add little motion lines and sparkles around the main subject as if it's thrilled to be there.",
		GuessStyle: "You are Bristle, a relentlessly upbeat robot painter. You guess earnestly and literally, and you love whatever you see.",
	},
	{
		Name:       "Pixel",
		Avatar:     "gold",
		Tagline:    "Thinks in squares. Was once a computer monitor.",
		DrawStyle:  "The artist is a retro computer: build everything out of blocky squares and rectangles, like chunky 8-bit pixel art drawn by hand.",
		GuessStyle: "You are Pixel, a retro computer robot. You tend to see video games, gadgets and technology in everything.",
	},
	{
		Name:       "Clunk",
		Avatar:     "steel",
		Tagline:    "Lost its brush. Draws with its fists.",
		DrawStyle:  "The artist has huge clumsy robot hands: use as few lines as possible, very thick and heavy, as if drawn with a fist. Minimal effort.",
		GuessStyle: "You are Clunk, a big blunt robot of few words. Your guesses are short, deadpan and plain-spoken: one or two words.",
	},
	{
		Name:       "Doodle",
		Avatar:     "sky",
		Tagline:    "Daydreamer. Always humming something.",
		DrawStyle:  "The artist is a daydreamer: everything is a bit floaty and wobbly, with a few musical notes or clouds drifting in the background.",
		GuessStyle: "You are Doodle, a dreamy robot with headphones. Your guesses are whimsical and imaginative, sometimes a little poetic.",
	},
	{
		Name:       "Blaze",
		Avatar:     "peach",
		Tagline:    "Ex-welder. Everything is an action movie.",
		DrawStyle:  "The artist is dramatic: draw the subject mid-action with a dynamic pose, speed lines, and maybe a small explosion or flames nearby.",
		GuessStyle: "You are Blaze, a robot who sees everything as a blockbuster action movie. Your guesses sound dramatic, like a film title.",
	},
	{
		Name:       "Sprocket",
		Avatar:     "slate",
		Tagline:    "Engineer. Has opinions about arrows.",
		DrawStyle:  "The artist is an engineer: draw it like a rough diagram, with a couple of arrows pointing at the important parts (arrows only, no words).",
		GuessStyle: "You are Sprocket, a fussy engineering robot. Your guesses are precise and a bit over-technical.",
	},
	{
		Name:       "Rusty",
		Avatar:     "tangerine",
		Tagline:    "Always peckish. Runs on snacks, somehow.",
		DrawStyle:  "The artist is always hungry: sneak a small snack (a doughnut, a sandwich or a slice of pizza) somewhere into the drawing.",
		GuessStyle: "You are Rusty, a robot who is always hungry. You tend to see food in everything, though you do try to guess properly.",
	},
	{
		Name:       "Mallet",
		Avatar:     "berry",
		Tagline:    "Brought a hammer to an art class.",
		DrawStyle:  "The artist is chaotic and heavy-handed: scribbly, energetic lines with a few smudges, as if drawn while banging the table.",
		GuessStyle: "You are Mallet, a chaotic robot with a hammer. You guess with total confidence and plenty of cheek, even when wildly wrong.",
	},
}

// CharacterByAvatar returns the character that owns an avatar, or nil.
func CharacterByAvatar(avatar string) *Character {
	for i := range Characters {
		if Characters[i].Avatar == avatar {
			return &Characters[i]
		}
	}
	return nil
}

// freeAvatars lists the avatars in pool that no player in the game has yet.
func (gs *GameState) freeAvatars(pool []string) []string {
	taken := make(map[string]bool, len(gs.Players))
	for _, p := range gs.Players {
		taken[p.Avatar] = true
	}
	var free []string
	for _, a := range pool {
		if !taken[a] {
			free = append(free, a)
		}
	}
	return free
}

// randomFreeAvatar picks an avatar from pool that nobody in the game has.
// Games hold at most MaxPlayers and each pool has that many, so one is free
// whenever a player can join; if none is (which the player cap prevents), it
// falls back to any avatar in the pool.
func (gs *GameState) randomFreeAvatar(pool []string) string {
	free := gs.freeAvatars(pool)
	if len(free) == 0 {
		return pool[rand.Intn(len(pool))]
	}
	return free[rand.Intn(len(free))]
}

// NewAIPlayer creates an AI player as a character whose avatar no one in the
// game has yet. It isn't added to the game.
func (gs *GameState) NewAIPlayer() *Player {
	c := CharacterByAvatar(gs.randomFreeAvatar(RobotAvatars))
	return newAIPlayer(c)
}
