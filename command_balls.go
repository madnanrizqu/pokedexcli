package main

import (
	"fmt"

	"github.com/madnanrizqu/pokedexcli/internal/pokedex"
)

func commandBalls(cfg *config, args ...string) error {
	inventory := cfg.pokedex.Balls()
	if len(inventory) == 0 {
		return fmt.Errorf("you have no balls")
	}

	fmt.Fprintln(cfg.out, "Your balls:")
	for _, ball := range pokedex.BallTypes() {
		fmt.Fprintf(cfg.out, "  %-10s x%-3d %s\n", ball.Name, inventory[ball.Name], ball.Description)
	}
	return nil
}
