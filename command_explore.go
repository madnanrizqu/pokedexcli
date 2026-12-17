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

	fmt.Printf("Exploring %s...\n", name)
	if len(res.PokemonEncounters) == 0 {
		fmt.Println("No pokemon found :(")
		fmt.Println("Pick another location by using map command")
	}
	fmt.Println("Found Pokemon:")
	for _, enc := range res.PokemonEncounters {
		fmt.Printf("- %s\n", enc.Pokemon.Name)
	}

	return nil
}
