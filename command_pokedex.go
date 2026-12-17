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

	fmt.Println("Your Pokedex: ")
	for k := range pokemons {
		fmt.Printf("  - %v\n", k)
	}

	return nil
}
