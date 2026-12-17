package main

import (
	"errors"
	"fmt"
	"github.com/madnanrizqu/pokedexcli/internal/pokeapi"
	"github.com/madnanrizqu/pokedexcli/internal/pokedex"
	"io"
	"math/rand"
	"os"
	"strings"
)

type config struct {
	Commands      map[string]cliCommand
	nextUrl       *string
	prevUrl       *string
	pokeapiClient *pokeapi.Client
	pokedex       *pokedex.Pokedex
	// out is where every command prints. It is a field rather than a direct
	// os.Stdout reference so tests can pass a buffer and assert on output.
	out io.Writer
	// rng is shared so every command draws from one stream, and tests can
	// inject a fixed seed to make battles and catches reproducible.
	rng *rand.Rand
	// savePath is where progress is written; empty disables persistence,
	// which is what tests want so they never touch the real save file.
	savePath string
	// readLine lets a command prompt for input itself (the explore chooser).
	// It is a function field so tests can supply scripted answers instead
	// of a real terminal.
	readLine func() (string, error)
	// encounterChance is the probability that exploring an area triggers a
	// wild encounter. Kept on config so tests can force (or forbid) one
	// instead of hoping the dice land a certain way.
	encounterChance float64
}

// savePokedex persists progress if a path is configured. A failure is
// reported as a warning rather than an error: the game action already
// succeeded, and refusing to report it would be misleading.
func (c *config) savePokedex() {
	if c.savePath == "" {
		return
	}
	if err := c.pokedex.Save(c.savePath); err != nil {
		fmt.Fprintf(c.out, "warning: could not save your pokedex: %v\n", err)
	}
}

// errExit is returned by the exit command. The REPL loop treats it as a
// normal shutdown; returning it instead of calling os.Exit keeps the process
// (and any deferred cleanup, like restoring the terminal) under the caller's
// control, which is what makes the loop testable.
var errExit = errors.New("exit requested")

func startRepl(cfg *config) {
	reader := newLineReader(os.Stdin, cfg.out)
	cfg.readLine = reader.readLine
	for {
		line, err := reader.readLine()
		if err == io.EOF {
			fmt.Fprintln(cfg.out)
			return
		}
		if err != nil {
			fmt.Fprintln(cfg.out, err)
			return
		}

		words := cleanInput(line)
		if len(words) == 0 {
			continue
		}

		command, ok := cfg.Commands[words[0]]
		if !ok {
			fmt.Fprintln(cfg.out, "Unknown command")
			continue
		}

		args := []string{}
		if len(words) > 1 {
			args = words[1:]
		}
		err = command.callback(cfg, args...)
		if err == errExit {
			cfg.savePokedex() // safety net for anything not saved inline
			return
		}
		if err != nil {
			fmt.Fprintln(cfg.out, err)
		}
	}
}

func cleanInput(text string) []string {
	lowered := strings.ToLower(text)
	return strings.Fields(lowered)
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config, ...string) error
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Display a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Display first/next location area",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Display prev location area",
			callback:    commandMapB,
		},
		"explore": {
			name:        "explore [location_name]",
			description: "Browse areas, or explore one directly",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch <pokemon_name> [ball]",
			description: "Throw a ball at a pokemon",
			callback:    commandCatch,
		},
		"balls": {
			name:        "balls",
			description: "Show your ball inventory",
			callback:    commandBalls,
		},
		"inspect": {
			name:        "inspect <pokemon_name>",
			description: "Inspect a caught pokemon",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "List every caught pokemons",
			callback:    commandPokedex,
		},
		"battle": {
			name:        "battle <your_pokemon> <wild_pokemon>",
			description: "Fight a wild pokemon with one you have caught",
			callback:    commandBattle,
		},
		"party": {
			name:        "party",
			description: "Show the pokemon travelling with you",
			callback:    commandParty,
		},
		"add": {
			name:        "add <pokemon_name>",
			description: "Add a caught pokemon to your party",
			callback:    commandAdd,
		},
		"remove": {
			name:        "remove <pokemon_name>",
			description: "Remove a pokemon from your party",
			callback:    commandRemove,
		},
		"evolve": {
			name:        "evolve [pokemon_name]",
			description: "Evolve pokemon whose timer has elapsed",
			callback:    commandEvolve,
		},
	}
}
