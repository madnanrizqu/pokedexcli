package main

import (
	"fmt"
	"github.com/madnanrizqu/pokedexcli/internal/pokeapi"
	"github.com/madnanrizqu/pokedexcli/internal/pokedex"
	"math/rand"
	"os"
	"time"
)

func main() {
	client := pokeapi.NewClient(5*time.Second, 5*time.Minute)
	dex := pokedex.NewPokedex(pokedex.WithEvolveAfter(evolveAfterFromEnv()))

	cfg := &config{
		Commands:      getCommands(),
		pokeapiClient: client,
		pokedex:       dex,
		out:           os.Stdout,
		rng:           rand.New(rand.NewSource(time.Now().UnixNano())),
	}
	startRepl(cfg)
}

// evolveAfterFromEnv lets POKEDEX_EVOLVE_AFTER (a Go duration like "30s" or
// "10m") override the evolution timer. Unset or invalid falls back to the
// default rather than failing to start.
func evolveAfterFromEnv() time.Duration {
	raw := os.Getenv("POKEDEX_EVOLVE_AFTER")
	if raw == "" {
		return pokedex.DefaultEvolveAfter
	}
	d, err := time.ParseDuration(raw)
	if err != nil || d <= 0 {
		fmt.Fprintf(os.Stderr, "ignoring invalid POKEDEX_EVOLVE_AFTER=%q: %v\n", raw, err)
		return pokedex.DefaultEvolveAfter
	}
	return d
}
