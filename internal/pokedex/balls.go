package pokedex

import (
	"fmt"
	"sort"
)

// Ball is a capture device. Multiplier scales the catch difficulty; a
// Guaranteed ball ignores the odds entirely (the master ball).
type Ball struct {
	Name        string
	Multiplier  float64
	Guaranteed  bool
	Description string
}

// ballTypes is the catalogue. Kept as a map for O(1) lookup by the name the
// player typed; BallTypes() exposes a sorted slice for display.
var ballTypes = map[string]Ball{
	"pokeball": {
		Name:        "pokeball",
		Multiplier:  1.0,
		Description: "The standard ball",
	},
	"greatball": {
		Name:        "greatball",
		Multiplier:  1.5,
		Description: "1.5x easier to catch",
	},
	"ultraball": {
		Name:        "ultraball",
		Multiplier:  2.0,
		Description: "2x easier to catch",
	},
	"masterball": {
		Name:        "masterball",
		Guaranteed:  true,
		Description: "Never fails",
	},
}

// DefaultBall is used when the player does not name one.
const DefaultBall = "pokeball"

// starterKit is what a new player (or a save from before balls existed) gets.
// The generous pokeball count matters: running dry with no pokemon left
// would leave the player unable to earn their way back, i.e. soft-locked.
func starterKit() map[string]int {
	return map[string]int{
		"pokeball":   10,
		"greatball":  5,
		"ultraball":  3,
		"masterball": 1,
	}
}

// BallTypes returns every ball in alphabetical order, so listings are stable
// across runs (Go randomises map iteration).
func BallTypes() []Ball {
	names := make([]string, 0, len(ballTypes))
	for name := range ballTypes {
		names = append(names, name)
	}
	sort.Strings(names)

	balls := make([]Ball, 0, len(names))
	for _, name := range names {
		balls = append(balls, ballTypes[name])
	}
	return balls
}

// LookupBall finds a ball by the name the player typed.
func LookupBall(name string) (Ball, bool) {
	ball, ok := ballTypes[name]
	return ball, ok
}

// BallCount reports how many of a ball the player holds.
func (p *Pokedex) BallCount(name string) int {
	return p.balls[name]
}

// Balls returns a copy of the inventory, so a caller cannot reach in and
// mutate the pokedex without going through AddBalls/UseBall.
func (p *Pokedex) Balls() map[string]int {
	out := make(map[string]int, len(p.balls))
	for name, count := range p.balls {
		out[name] = count
	}
	return out
}

// UseBall consumes one ball. It reports false (and consumes nothing) when
// the player is out, so a caller must check before promising a throw.
func (p *Pokedex) UseBall(name string) bool {
	if p.balls[name] <= 0 {
		return false
	}
	p.balls[name]--
	return true
}

// AddBalls grants balls. Unknown names are ignored rather than panicking,
// so a bad value from a future save file cannot crash the game.
func (p *Pokedex) AddBalls(name string, n int) {
	if _, ok := ballTypes[name]; !ok {
		return
	}
	p.balls[name] += n
}

// RandomBall picks a ball to award. excludeMaster keeps the guaranteed ball
// out of random rewards, since handing those out freely would make every
// other ball pointless.
func RandomBall(roll float64, excludeMaster bool) Ball {
	// BallTypes() is alphabetical, so the slice order is an implementation
	// detail; filtering first keeps the index arithmetic honest.
	candidates := []Ball{}
	for _, ball := range BallTypes() {
		if excludeMaster && ball.Guaranteed {
			continue
		}
		candidates = append(candidates, ball)
	}

	index := int(roll * float64(len(candidates)))
	if index >= len(candidates) {
		index = len(candidates) - 1 // roll can be exactly 1.0
	}
	return candidates[index]
}

// String renders a ball for messages.
func (b Ball) String() string {
	if b.Guaranteed {
		return fmt.Sprintf("%s (%s)", b.Name, b.Description)
	}
	return fmt.Sprintf("%s (x%.1f)", b.Name, b.Multiplier)
}
