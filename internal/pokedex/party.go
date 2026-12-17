package pokedex

import (
	"errors"
	"fmt"
)

// PartySize mirrors the games: a trainer carries at most six pokemon.
const PartySize = 6

// XP tuning. XP is spent on level-ups; anything left over carries forward so
// a big reward can skip several levels at once.
const (
	defaultLevel   = 5
	xpPerLevel     = 100
	statGainPerLvl = 5
)

var (
	// ErrPartyFull means the party already holds PartySize pokemon.
	ErrPartyFull = errors.New("your party is full")
	// ErrNotInParty means the pokemon isn't in the party.
	ErrNotInParty = errors.New("that pokemon is not in your party")
)

// AddToParty puts a caught pokemon into the party, oldest slot first.
// It reports whether the party was already at capacity so the caller can
// tell the user why nothing happened.
func (p *Pokedex) AddToParty(name string) error {
	if _, ok := p.pokemons[name]; !ok {
		return fmt.Errorf("you have not caught %s", name)
	}
	if p.inParty(name) {
		return nil // already there; adding twice is a no-op
	}
	if len(p.party) >= PartySize {
		return ErrPartyFull
	}
	p.party = append(p.party, name)
	return nil
}

// RemoveFromParty takes a pokemon out of the party. It stays in the pokedex —
// leaving the party is not the same as being released.
func (p *Pokedex) RemoveFromParty(name string) error {
	for i, member := range p.party {
		if member == name {
			p.party = append(p.party[:i], p.party[i+1:]...)
			return nil
		}
	}
	return ErrNotInParty
}

// Party returns the current party in slot order, resolved to full pokemon.
// Members that somehow vanished from the pokedex are skipped rather than
// panicking, so a stale slot can't crash the REPL.
func (p *Pokedex) Party() []Pokemon {
	members := make([]Pokemon, 0, len(p.party))
	for _, name := range p.party {
		if mon, ok := p.pokemons[name]; ok {
			members = append(members, mon)
		}
	}
	return members
}

func (p *Pokedex) inParty(name string) bool {
	for _, member := range p.party {
		if member == name {
			return true
		}
	}
	return false
}

// InParty reports whether a pokemon currently holds a party slot.
func (p *Pokedex) InParty(name string) bool {
	return p.inParty(name)
}

// XPToNextLevel is the XP threshold for the pokemon's current level. The cost
// grows with level, so late levels take proportionally more work.
func (mon *Pokemon) XPToNextLevel() int {
	return mon.Level * xpPerLevel
}

// GainXP awards experience and applies every level-up it earns, returning how
// many levels were gained. Stats grow on each level, which raises MaxHP too
// since the battle derives HP from the hp stat.
func (mon *Pokemon) GainXP(amount int) int {
	mon.XP += amount

	levels := 0
	for mon.XP >= mon.XPToNextLevel() {
		mon.XP -= mon.XPToNextLevel()
		mon.Level++
		levels++

		for stat := range mon.Stats {
			mon.Stats[stat] += statGainPerLvl
		}
	}
	return levels
}

// AwardXP grants experience to a caught pokemon by name. It reports the
// pokemon, how many levels it gained, and an error if it was never caught.
func (p *Pokedex) AwardXP(name string, amount int) (Pokemon, int, error) {
	mon, ok := p.pokemons[name]
	if !ok {
		return Pokemon{}, 0, fmt.Errorf("you have not caught %s", name)
	}

	levels := mon.GainXP(amount)
	p.pokemons[name] = mon // map values are not addressable, so write it back
	return mon, levels, nil
}
