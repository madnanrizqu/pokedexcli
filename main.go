package main

import (
	"github.com/madnanrizqu/pokedexcli/internal/pokeapi"
	"github.com/madnanrizqu/pokedexcli/internal/pokedex"
	"math/rand"
	"os"
	"time"
)

func main() {
	client := pokeapi.NewClient(5*time.Second, 5*time.Minute)
	dex := pokedex.NewPokedex()

	cfg := &config{
		Commands:      getCommands(),
		pokeapiClient: client,
		pokedex:       dex,
		out:           os.Stdout,
		rng:           rand.New(rand.NewSource(time.Now().UnixNano())),
	}
	startRepl(cfg)
}
