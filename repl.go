package main

import (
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
	// rng is shared so every command draws from one stream, and tests can
	// inject a fixed seed to make battles reproducible.
	rng *rand.Rand
}

func startRepl(cfg *config) {
	reader := newLineReader(os.Stdin, os.Stdout)
	for {
		line, err := reader.readLine()
		if err == io.EOF {
			fmt.Println()
			return
		}
		if err != nil {
			fmt.Println(err)
			return
		}

		words := cleanInput(line)
		if len(words) == 0 {
			continue
		}

		command, ok := cfg.Commands[words[0]]
		if ok == false {
			fmt.Println("Unknown command")
			continue
		}

		args := []string{}
		if len(words) > 1 {
			args = words[1:]
		}
		err = command.callback(cfg, args...)
		if err != nil {
			fmt.Println(err)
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
			name:        "explore <location_name>",
			description: "Explore an area looking for pokemons",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch <pokemon_name>",
			description: "Catching a pokemon",
			callback:    commandCatch,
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
	}
}
