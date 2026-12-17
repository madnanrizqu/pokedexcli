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

	fmt.Fprintf(cfg.out, "Throwing a Pokeball at %s...\n", name)
	if catchPokemon(res.BaseExperience, cfg.rng) {
		fmt.Fprintf(cfg.out, "%s was caught!\n", name)
		cfg.pokedex.Add(res)
	} else {
		fmt.Fprintf(cfg.out, "%s escaped!\n", name)
	}

	return nil
}

// catchPokemon decides whether a throw succeeds. The rng is passed in rather
// than using the global source so tests can pin a seed and assert outcomes.
func catchPokemon(baseExp int, rng *rand.Rand) bool {
	difficulty := 1.0 - float64(baseExp)/maxPokemonBaseExp
	luck := rng.Float64()

	return difficulty+luck > 1.0
}
