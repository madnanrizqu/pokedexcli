package main

import (
	"errors"
	"fmt"

	"github.com/madnanrizqu/pokedexcli/internal/pokedex"
)

func commandParty(cfg *config, args ...string) error {
	members := cfg.pokedex.Party()
	if len(members) == 0 {
		return errors.New("your party is empty — use add <pokemon>")
	}

	fmt.Fprintf(cfg.out, "Your party (%d/%d):\n", len(members), pokedex.PartySize)
	for i, mon := range members {
		fmt.Fprintf(cfg.out, "  %d. %s  Lv%d  XP %d/%d\n",
			i+1, mon.Name, mon.Level, mon.XP, mon.XPToNextLevel())
	}
	return nil
}

func commandAdd(cfg *config, args ...string) error {
	if len(args) != 1 {
		return errors.New("you must provide a pokemon name")
	}

	name := args[0]
	if cfg.pokedex.InParty(name) {
		fmt.Fprintf(cfg.out, "%s is already in your party\n", name)
		return nil
	}
	if err := cfg.pokedex.AddToParty(name); err != nil {
		return err
	}
	fmt.Fprintf(cfg.out, "%s joined your party\n", name)
	cfg.savePokedex()
	return nil
}

func commandRemove(cfg *config, args ...string) error {
	if len(args) != 1 {
		return errors.New("you must provide a pokemon name")
	}

	name := args[0]
	if err := cfg.pokedex.RemoveFromParty(name); err != nil {
		return err
	}
	fmt.Fprintf(cfg.out, "%s left your party\n", name)
	cfg.savePokedex()
	return nil
}
