package main

import (
	"errors"
	"fmt"
	"math/rand"
)

// maxPokemonBaseExp is Eternatus's base experience, the highest that makes sense.
const maxPokemonBaseExp = 345.0

// xpPerWin is the base experience awarded for winning a battle. The level
// threshold in the pokedex package decides when that turns into a level-up.
const xpPerWin = 120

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

		// Fill an open party slot automatically, but never fail the catch
		// just because the party is already full. Re-catching a pokemon you
		// already travel with is not a rejoin, so only announce a new slot.
		if !cfg.pokedex.InParty(res.Name) {
			if err := cfg.pokedex.AddToParty(res.Name); err == nil {
				fmt.Fprintf(cfg.out, "%s joined your party\n", res.Name)
			}
		}
		cfg.savePokedex()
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
