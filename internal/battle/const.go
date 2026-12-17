package battle

import "errors"

// Tuning knobs for the damage formula, kept together so they can be reasoned
// about (and adjusted) in one place.
const (
	level      = 50   // all battles are treated as level 50
	movePower  = 60.0 // power of the single move everyone knows
	critChance = 1.0 / 16.0
	maxTurns   = 1000 // safety valve against an infinite fight
)

var (
	// ErrAlreadyFainted means a fighter started at 0 HP.
	ErrAlreadyFainted = errors.New("battle: a fighter has already fainted")
	// ErrTooManyTurns means neither side could finish the fight.
	ErrTooManyTurns = errors.New("battle: reached the turn limit")
)
