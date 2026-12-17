package main

import (
	"errors"
	"fmt"

	"github.com/madnanrizqu/pokedexcli/internal/pokedex"
)

// commandEvolve promotes a pokemon to its next form once its timer is up:
//
//	evolve            evolve everything that is ready
//	evolve <name>     evolve one specific pokemon
func commandEvolve(cfg *config, args ...string) error {
	if len(args) > 1 {
		return errors.New("usage: evolve [pokemon_name]")
	}

	// Single-target form: evolve exactly the pokemon asked for.
	if len(args) == 1 {
		oldName := args[0]
		evolved, did, err := cfg.pokedex.Evolve(oldName)
		if err != nil {
			return err
		}
		if !did {
			fmt.Fprintf(cfg.out, "%s is not ready to evolve yet\n", oldName)
			return nil
		}
		announceEvolution(cfg, oldName, evolved)
		cfg.savePokedex()
		return nil
	}

	// No argument: promote everything whose timer has elapsed.
	ready := cfg.pokedex.ReadyToEvolve()
	if len(ready) == 0 {
		return errors.New("none of your pokemon are ready to evolve yet")
	}

	for _, oldName := range ready {
		evolved, did, err := cfg.pokedex.Evolve(oldName)
		if err != nil {
			return err
		}
		if did {
			announceEvolution(cfg, oldName, evolved)
		}
	}
	cfg.savePokedex()
	return nil
}

func announceEvolution(cfg *config, oldName string, evolved pokedex.Pokemon) {
	fmt.Fprintf(cfg.out, "Congratulations! Your %s evolved into %s!\n", oldName, evolved.Name)
}
