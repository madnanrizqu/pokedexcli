package main

import (
	"fmt"
	"github.com/madnanrizqu/pokedexcli/internal/pokeapi"
	"github.com/madnanrizqu/pokedexcli/internal/pokedex"
	"math/rand"
	"os"
	"path/filepath"
	"time"
)

func main() {
	client := pokeapi.NewClient(5*time.Second, 5*time.Minute)

	savePath, err := savePath()
	if err != nil {
		fmt.Fprintf(os.Stderr, "warning: progress will not be saved: %v\n", err)
	}
	dex, err := pokedex.Load(savePath, pokedex.WithEvolveAfter(evolveAfterFromEnv()))
	if err != nil {
		// A corrupt save should not lock the player out of their game.
		fmt.Fprintf(os.Stderr, "warning: could not load save, starting fresh: %v\n", err)
		dex = pokedex.NewPokedex(pokedex.WithEvolveAfter(evolveAfterFromEnv()))
	}

	cfg := &config{
		Commands:      getCommands(),
		pokeapiClient: client,
		pokedex:       dex,
		out:           os.Stdout,
		rng:           rand.New(rand.NewSource(time.Now().UnixNano())),
		savePath:      savePath,
		// Two explores out of five end in something jumping out at you.
		encounterChance: 0.4,
	}
	startRepl(cfg)
}

// savePath locates the save file. POKEDEX_SAVE_FILE overrides it (used by
// tests and demos); otherwise it lives under the user's config directory, so
// it survives running the CLI from different working directories.
func savePath() (string, error) {
	if override := os.Getenv("POKEDEX_SAVE_FILE"); override != "" {
		return override, nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("locate config directory: %w", err)
	}
	return filepath.Join(dir, "pokedexcli", "pokedex.json"), nil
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
