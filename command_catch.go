package main

import (
	"errors"
	"fmt"
	"math/rand"
)

func commandCatch(cfg *config, args ...string) error {
	if len(args) != 1 {
		return errors.New("you must provide a pokemon name")
	}

	name := args[0]
	res, err := cfg.pokeapiClient.Pokemon(name)
	if err != nil {
		return err
	}
	
	fmt.Printf("Throwing a Pokeball at %s...\n", name)
	if catchPokemon(res.BaseExperience) {
		fmt.Printf("%s was caught!\n", name)
		cfg.pokedex.Add(res)
	} else {
		fmt.Printf("%s escaped!\n", name)
	}

	return nil
}

// From Eternatus that has highest base experience that makes sense
const MaxPokemonBaseExp = 345.0 
func catchPokemon(pokemonBaseExp int) bool {
	pokemonDifficultyFactor := 1.0 - float64(pokemonBaseExp) / MaxPokemonBaseExp
	luckFactor := rand.Float64()

	return (pokemonDifficultyFactor + luckFactor) / 2 > 0.5
}