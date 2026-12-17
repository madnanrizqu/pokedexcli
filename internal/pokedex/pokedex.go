package pokedex

import (
	"github.com/madnanrizqu/pokedexcli/internal/pokeapi"
)

type Pokedex struct {
	pokemons map[string]Pokemon
}

func (p *Pokedex) Add(res pokeapi.RespShallowPokemon) {
	pokemon := FromAPI(res)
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
}

func NewPokedex() *Pokedex {
	return &Pokedex{
		pokemons: map[string]Pokemon{},
	}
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
	}
}
