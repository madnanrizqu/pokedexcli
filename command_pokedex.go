package main

import (
	"fmt"
)

func commandPokedex(cfg *config, args ...string) error {
	pokemons := cfg.pokedex.GetAll()
	if len(pokemons) == 0 {
		return fmt.Errorf("you have not caught any pokemon")
	}

	fmt.Println("Your Pokedex: ")
	for k, _ := range pokemons {
		fmt.Printf("  - %v\n", k)
	}

	return nil
}
