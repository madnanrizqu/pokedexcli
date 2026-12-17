package main

import (
	"errors"
	"fmt"
)

func commandExplore(cfg *config, args ...string) error {
	if len(args) != 1 {
		return errors.New("you must provide a location name")
	}

	name := args[0]
	res, err := cfg.pokeapiClient.Location(name)
	if err != nil {
		return err
	}

	fmt.Fprintf(cfg.out, "Exploring %s...\n", name)
	if len(res.PokemonEncounters) == 0 {
		fmt.Fprintln(cfg.out, "No pokemon found :(")
		fmt.Fprintln(cfg.out, "Pick another location by using map command")
	}
	fmt.Fprintln(cfg.out, "Found Pokemon:")
	for _, enc := range res.PokemonEncounters {
		fmt.Fprintf(cfg.out, "- %s\n", enc.Pokemon.Name)
	}

	return nil
}
