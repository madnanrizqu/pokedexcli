package pokedex

import (
	"github.com/madnanrizqu/pokedexcli/internal/pokeapi"
)

type Pokedex struct {
	pokemons map[string]Pokemon
}

func (p *Pokedex) Add(res pokeapi.RespShallowPokemon) {
	pokemon := respShallowPokemonToPokemon(res)
	p.pokemons[pokemon.Name] = pokemon
}

func (p *Pokedex) Get(pokeName string) (Pokemon, bool) {
	v, ok := p.pokemons[pokeName]
	if ok {
		return v, true
	} else {
		return Pokemon{}, false
	}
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

func NewPokedex() Pokedex {
	return Pokedex{
		pokemons: map[string]Pokemon{},
	}
}

func respShallowPokemonToPokemon(res pokeapi.RespShallowPokemon) Pokemon {
	stats := map[string]int{}
	for _, s := range res.Stats {
		stats[s.Stat.Name] = s.BaseStat
	}

	types := []string{}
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
