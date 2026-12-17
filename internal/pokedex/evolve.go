package pokedex

import (
	"fmt"
	"sort"
	"time"
)

// DefaultEvolveAfter is how long a freshly caught pokemon waits before it can
// evolve. Overridable via WithEvolveAfter so tests (and the demo) can shorten
// it without waiting.
const DefaultEvolveAfter = 5 * time.Minute

// evolutionStatBoost multiplies every base stat on evolution. The real games
// pull the evolved form's stats from the API; multiplying keeps evolution a
// pure function of data we already hold, with no network round-trip.
const evolutionStatBoost = 1.25

// evolutions maps a species to the form it becomes. Deliberately curated
// rather than fetched: the feature is about *when* a pokemon evolves, not
// about mirroring the whole PokeAPI graph.
var evolutions = map[string]string{
	"charmander": "charmeleon",
	"charmeleon": "charizard",
	"bulbasaur":  "ivysaur",
	"ivysaur":    "venusaur",
	"squirtle":   "wartortle",
	"wartortle":  "blastoise",
	"pikachu":    "raichu",
	"caterpie":   "metapod",
	"metapod":    "butterfree",
	"magikarp":   "gyarados",
	"machop":     "machoke",
	"zubat":      "golbat",
	"oddish":     "gloom",
	"gloom":      "vileplume",
}

// Option customises a Pokedex at construction time. Functional options keep
// NewPokedex's signature stable as more knobs are added, instead of growing a
// list of positional arguments.
type Option func(*Pokedex)

// WithEvolveAfter overrides how long evolution takes.
func WithEvolveAfter(d time.Duration) Option {
	return func(p *Pokedex) { p.evolveAfter = d }
}

// WithClock overrides the time source, so a test can advance time without
// actually sleeping.
func WithClock(now func() time.Time) Option {
	return func(p *Pokedex) { p.now = now }
}

// ReadyToEvolve lists the pokemon that have waited long enough *and* have a
// next form. Names are returned because that is the map key the caller needs.
func (p *Pokedex) ReadyToEvolve() []string {
	ready := []string{}
	for name, mon := range p.pokemons {
		if _, hasNext := evolutions[name]; !hasNext {
			continue
		}
		if p.now().Sub(mon.CaughtAt) >= p.evolveAfter {
			ready = append(ready, name)
		}
	}
	// Map iteration is randomised in Go; sort so bulk evolution announces in
	// a stable order (and so tests can assert on it).
	sort.Strings(ready)
	return ready
}

// Evolve promotes a pokemon to its next form if its time is up. It returns
// the evolved pokemon and whether a change happened; false means "not yet",
// which is not an error.
//
// Evolution renames the species, so the map key and any party slot holding it
// must both be rewritten — forgetting either is how a pokemon silently
// vanishes from the party.
func (p *Pokedex) Evolve(name string) (Pokemon, bool, error) {
	mon, ok := p.pokemons[name]
	if !ok {
		return Pokemon{}, false, fmt.Errorf("you have not caught %s", name)
	}

	next, ok := evolutions[name]
	if !ok {
		return Pokemon{}, false, fmt.Errorf("%s cannot evolve", name)
	}
	if p.now().Sub(mon.CaughtAt) < p.evolveAfter {
		return Pokemon{}, false, nil
	}

	evolved := mon
	evolved.Name = next
	evolved.Stats = boostedStats(mon.Stats)
	// Restart the timer so the next stage needs its own wait.
	evolved.CaughtAt = p.now()

	delete(p.pokemons, name)
	p.pokemons[next] = evolved
	p.renameInParty(name, next)

	return evolved, true, nil
}

// renameInParty swaps a party slot to the new species, keeping its position.
func (p *Pokedex) renameInParty(oldName, newName string) {
	for i, member := range p.party {
		if member == oldName {
			p.party[i] = newName
			return
		}
	}
}

// boostedStats returns a copy of stats with every value scaled up. The copy
// matters: mutating mon.Stats in place would also change the pre-evolution
// pokemon if anything still held a reference to it.
func boostedStats(stats map[string]int) map[string]int {
	boosted := make(map[string]int, len(stats))
	for name, value := range stats {
		boosted[name] = int(float64(value) * evolutionStatBoost)
	}
	return boosted
}
