package main

import (
	"errors"
	"fmt"
)

func commandPokedex(cfg *config, args ...string) error {
	pokemons := cfg.pokedex.GetAll()
	if len(pokemons) == 0 {
		return errors.New("you have not caught any pokemon")
	}

	fmt.Fprintln(cfg.out, "Your Pokedex: ")
	for _, name := range sortedKeys(pokemons) {
		fmt.Fprintf(cfg.out, "  - %v\n", name)
	}

	return nil
}
