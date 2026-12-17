package main

import (
	"errors"
	"fmt"
	"math/rand"
	"strings"

	"github.com/madnanrizqu/pokedexcli/internal/pokedex"
)

// maxPokemonBaseExp is Eternatus's base experience, the highest that makes sense.
const maxPokemonBaseExp = 345.0

// xpPerWin is the base experience awarded for winning a battle. The level
// threshold in the pokedex package decides when that turns into a level-up.
const xpPerWin = 120

func commandCatch(cfg *config, args ...string) error {
	if len(args) < 1 || len(args) > 2 {
		return errors.New("usage: catch <pokemon_name> [ball]")
	}

	name := args[0]
	ballName := pokedex.DefaultBall
	if len(args) == 2 {
		ballName = strings.ToLower(args[1])
	}

	ball, ok := pokedex.LookupBall(ballName)
	if !ok {
		return fmt.Errorf("unknown ball %q — try one of: %s", ballName, ballNames())
	}

	// Look the pokemon up *before* spending anything, so a typo or an API
	// failure does not burn a ball.
	res, err := cfg.pokeapiClient.Pokemon(name)
	if err != nil {
		return err
	}

	if !cfg.pokedex.UseBall(ballName) {
		return fmt.Errorf("you have no %s left", ballName)
	}

	fmt.Fprintf(cfg.out, "Throwing a %s at %s...\n", ball.Name, name)
	if catchPokemon(res.BaseExperience, ball, cfg.rng) {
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
	} else {
		fmt.Fprintf(cfg.out, "%s escaped!\n", name)
	}

	cfg.savePokedex()
	return nil
}

// ballNames lists every ball for an error message.
func ballNames() string {
	names := []string{}
	for _, ball := range pokedex.BallTypes() {
		names = append(names, ball.Name)
	}
	return strings.Join(names, ", ")
}

// catchPokemon decides whether a throw succeeds. The ball's multiplier
// scales the difficulty term, so a better ball clears the same threshold
// with less luck. The rng is passed in rather than using the global source
// so tests can pin a seed and assert outcomes.
func catchPokemon(baseExp int, ball pokedex.Ball, rng *rand.Rand) bool {
	if ball.Guaranteed {
		return true
	}

	difficulty := (1.0 - float64(baseExp)/maxPokemonBaseExp) * ball.Multiplier
	luck := rng.Float64()

	return difficulty+luck > 1.0
}
