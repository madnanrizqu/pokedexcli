// Package battle simulates a turn-based battle between two pokemon.
//
// The rules are pure: given the same fighters and the same random source,
// they always produce the same outcome, and they write their play-by-play to
// an io.Writer instead of stdout. That is what makes them unit testable.
package battle

import (
	"fmt"
	"io"
	"math/rand"
)

// Fighter is one participant. Stats come from the pokemon's base stats; HP is
// derived from the hp stat so battles last a sensible number of turns.
type Fighter struct {
	Name    string
	MaxHP   int
	HP      int
	Attack  int
	Defense int
	Speed   int
}

// NewFighter builds a fighter from base stats. A missing stat reads as 0,
// which keeps this a total function over whatever the API returned.
func NewFighter(name string, stats map[string]int) Fighter {
	maxHP := stats["hp"]*2 + 60
	return Fighter{
		Name:    name,
		MaxHP:   maxHP,
		HP:      maxHP,
		Attack:  stats["attack"],
		Defense: stats["defense"],
		Speed:   stats["speed"],
	}
}

func (f Fighter) Fainted() bool {
	return f.HP <= 0
}

// Damage rolls one hit. It mirrors the mainline games' damage equation in
// simplified form: a base value scaled by attack/defense, jittered by up to
// 15%, with a one-in-sixteen chance of a 1.5x critical hit. Minimum 1 so a
// battle can never stall forever.
func Damage(attacker, defender Fighter, rng *rand.Rand) int {
	defense := defender.Defense
	if defense < 1 {
		defense = 1
	}

	base := (float64(2*level/5+2) * movePower * float64(attacker.Attack)) / float64(defense)
	base = base/50 + 2

	variance := 0.85 + rng.Float64()*0.15
	crit := 1.0
	if rng.Float64() < critChance {
		crit = 1.5
	}

	dmg := int(base * variance * crit)
	// Defensive: the formula's +2 term means this can never fire today, but
	// it keeps a future edit to the formula from stalling a battle at 0 damage.
	if dmg < 1 {
		return 1
	}
	return dmg
}

// Fight runs a battle to completion and returns the winner. The faster
// fighter moves first; ties are broken at random. A copy of each fighter is
// taken so the caller's values are left untouched.
func Fight(a, b Fighter, rng *rand.Rand, log io.Writer) (Fighter, error) {
	if a.Fainted() || b.Fainted() {
		return Fighter{}, ErrAlreadyFainted
	}

	first, second := &a, &b
	if b.Speed > a.Speed || (b.Speed == a.Speed && rng.Intn(2) == 0) {
		first, second = &b, &a
	}

	fmt.Fprintf(log, "A battle begins: %s (HP %d) vs %s (HP %d)\n",
		a.Name, a.HP, b.Name, b.HP)

	for turn := 1; turn <= maxTurns; turn++ {
		for _, pair := range [][2]*Fighter{{first, second}, {second, first}} {
			attacker, defender := pair[0], pair[1]
			// Defensive: Fight returns as soon as anyone faints, so an
			// attacker is never already down when its turn starts.
			if attacker.Fainted() {
				continue
			}

			dmg := Damage(*attacker, *defender, rng)
			defender.HP -= dmg
			if defender.HP < 0 {
				defender.HP = 0
			}

			fmt.Fprintf(log, "%s hits %s for %d damage (%d/%d HP left)\n",
				attacker.Name, defender.Name, dmg, defender.HP, defender.MaxHP)

			if defender.Fainted() {
				fmt.Fprintf(log, "%s fainted! %s wins the battle\n",
					defender.Name, attacker.Name)
				return *attacker, nil
			}
		}
	}

	return Fighter{}, ErrTooManyTurns
}
