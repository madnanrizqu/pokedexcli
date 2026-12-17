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

	if winner.Name != yourFighter.Name {
		fmt.Fprintf(cfg.out, "%s lost the battle...\n", yourFighter.Name)
		return nil
	}

	fmt.Fprintf(cfg.out, "%s won the battle!\n", winner.Name)

	// Winning pays out a flat XP grant; level-ups come from the threshold in
	// GainXP. A level-up is reported loudly because it changes stats.
	mon, levels, err := cfg.pokedex.AwardXP(yours.Name, xpPerWin)
	if err != nil {
		return err
	}
	fmt.Fprintf(cfg.out, "%s gained %d XP (%d/%d to the next level)\n",
		mon.Name, xpPerWin, mon.XP, mon.XPToNextLevel())
	if levels > 0 {
		fmt.Fprintf(cfg.out, "%s grew to level %d!\n", mon.Name, mon.Level)
	}
	awardBall(cfg, "for winning the battle")
	cfg.savePokedex()
	return nil
}

// awardBall hands the player a random ball. Excluding the master ball keeps
// guaranteed catches rare; without a steady supply of balls the player could
// run dry and be unable to catch anything again.
func awardBall(cfg *config, reason string) {
	ball := pokedex.RandomBall(cfg.rng.Float64(), true)
	cfg.pokedex.AddBalls(ball.Name, 1)
	fmt.Fprintf(cfg.out, "You found a %s %s!\n", ball.Name, reason)
}
