package pokedex

import (
	"time"

	"github.com/madnanrizqu/pokedexcli/internal/pokeapi"
)

type Pokedex struct {
	pokemons map[string]Pokemon
	// party holds names, not copies, so level-ups seen in the pokedex are
	// the same objects the battle awards XP to.
	party []string
	// balls is the player's capture inventory, persisted with everything else.
	balls map[string]int
	// evolveAfter and now make the evolution clock injectable: tests advance
	// time by swapping the function rather than sleeping.
	evolveAfter time.Duration
	now         func() time.Time
}

func (p *Pokedex) Add(res pokeapi.RespShallowPokemon) {
	pokemon := FromAPI(res)
	pokemon.CaughtAt = p.now() // start the evolution timer at catch time
	p.pokemons[pokemon.Name] = pokemon
}

func (p *Pokedex) Get(pokeName string) (Pokemon, bool) {
	v, ok := p.pokemons[pokeName]
	return v, ok
}

func (p *Pokedex) GetAll() map[string]Pokemon {
	return p.pokemons
}

type Pokemon struct {
	Name   string
	Height int
	Weight int
	Stats  map[string]int
	Types  []string
	// Level and XP track growth; a pokemon caught from the wild starts at
	// defaultLevel rather than 1, matching the games' "you found a real one".
	Level int
	XP    int
	// CaughtAt starts the evolution timer.
	CaughtAt time.Time
}

func NewPokedex(opts ...Option) *Pokedex {
	p := &Pokedex{
		pokemons:    map[string]Pokemon{},
		balls:       starterKit(),
		evolveAfter: DefaultEvolveAfter,
		now:         time.Now,
	}
	for _, opt := range opts {
		opt(p)
	}
	return p
}

// FromAPI flattens a raw PokeAPI response into the domain's Pokemon type.
// Exported so callers holding an API response (like a wild pokemon in a
// battle) can build the same shape as a caught one.
func FromAPI(res pokeapi.RespShallowPokemon) Pokemon {
	stats := map[string]int{}
	for _, s := range res.Stats {
		stats[s.Stat.Name] = s.BaseStat
	}

	var types []string
	for _, t := range res.Types {
		types = append(types, t.Type.Name)
	}

	return Pokemon{
		Name:   res.Name,
		Height: res.Height,
		Weight: res.Weight,
		Stats:  stats,
		Types:  types,
		Level:  defaultLevel,
	}
}
