package main

import (
	"errors"
	"fmt"
	"math/rand"
)

// maxPokemonBaseExp is Eternatus's base experience, the highest that makes sense.
const maxPokemonBaseExp = 345.0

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

func catchPokemon(baseExp int) bool {
	difficulty := 1.0 - float64(baseExp)/maxPokemonBaseExp
	luck := rand.Float64()

	return difficulty+luck > 1.0
}
