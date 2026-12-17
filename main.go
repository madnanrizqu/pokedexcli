package main

import (
	"github.com/madnanrizqu/pokedexcli/internal/pokeapi"
	"github.com/madnanrizqu/pokedexcli/internal/pokedex"
	"time"
)

func main() {
	client := pokeapi.NewClient(5*time.Second, 5*time.Minute)
	pokedex := pokedex.NewPokedex()

	cfg := &config{
		Commands:      getCommands(),
		pokeapiClient: client,
		pokedex:       pokedex,
	}
	startRepl(cfg)
}
