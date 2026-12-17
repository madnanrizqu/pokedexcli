package main

import (
	"errors"
	"fmt"
)

func commandInspect(cfg *config, args ...string) error {
	if len(args) != 1 {
		return errors.New("you must provide a pokemon name")
	}

	name := args[0]
	pokemon, ok := cfg.pokedex.Get(name)
	if !ok {
		return fmt.Errorf("you have not caught that pokemon")
	}
	
	fmt.Printf("Name: %v\n", pokemon.Name)
	fmt.Printf("Height: %v\n", pokemon.Height)
	fmt.Printf("Weight: %v\n", pokemon.Weight)
	fmt.Printf("Stats: \n")
	for k, v := range pokemon.Stats {
		fmt.Printf("   - %s: %v\n", k, v)
	}
	fmt.Printf("Types: \n",)
	for _, v := range pokemon.Types {
		fmt.Printf("   - %v \n", v)
	}

	return nil
}