package main

import (
	"time"
	"github.com/madnanrizqu/pokedexcli/internal/pokeapi"
)

func main() {
	client := pokeapi.NewClient(5 * time.Second)
	cfg := &config{
		Commands:       getCommands(),
		pokeapiClient: client,
	}
	startRepl(cfg)
}

