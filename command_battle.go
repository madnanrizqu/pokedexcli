package main

import (
	"errors"
	"fmt"

	"github.com/madnanrizqu/pokedexcli/internal/battle"
	"github.com/madnanrizqu/pokedexcli/internal/pokedex"
)

// commandBattle fights a caught pokemon against a wild one:
//
//	battle <your_pokemon> <wild_pokemon>
func commandBattle(cfg *config, args ...string) error {
	if len(args) != 2 {
		return errors.New("usage: battle <your_pokemon> <wild_pokemon>")
	}

	yours, ok := cfg.pokedex.Get(args[0])
	if !ok {
		return fmt.Errorf("you have not caught %s", args[0])
	}

	wildRes, err := cfg.pokeapiClient.Pokemon(args[1])
	if err != nil {
		return err
	}
	wild := pokedex.FromAPI(wildRes)

	yourFighter := battle.NewFighter(yours.Name, yours.Stats)
	wildFighter := battle.NewFighter(wild.Name, wild.Stats)

	winner, err := battle.Fight(yourFighter, wildFighter, cfg.rng, cfg.out)
	if err != nil {
		return err
	}

	if winner.Name == yourFighter.Name {
		fmt.Fprintf(cfg.out, "%s won the battle!\n", winner.Name)
	} else {
		fmt.Fprintf(cfg.out, "%s lost the battle...\n", yourFighter.Name)
	}
	return nil
}
