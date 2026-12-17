package main

import (
	"errors"
	"fmt"
	"sort"
)

func commandInspect(cfg *config, args ...string) error {
	if len(args) != 1 {
		return errors.New("you must provide a pokemon name")
	}

	name := args[0]
	pokemon, ok := cfg.pokedex.Get(name)
	if !ok {
		return errors.New("you have not caught that pokemon")
	}

	fmt.Fprintf(cfg.out, "Name: %v\n", pokemon.Name)
	fmt.Fprintf(cfg.out, "Height: %v\n", pokemon.Height)
	fmt.Fprintf(cfg.out, "Weight: %v\n", pokemon.Weight)
	fmt.Fprintln(cfg.out, "Stats:")

	// Stats is a map, so iterate its keys in sorted order for stable output.
	for _, stat := range sortedKeys(pokemon.Stats) {
		fmt.Fprintf(cfg.out, "   - %s: %v\n", stat, pokemon.Stats[stat])
	}

	fmt.Fprintln(cfg.out, "Types:")
	for _, v := range pokemon.Types {
		fmt.Fprintf(cfg.out, "   - %v\n", v)
	}

	return nil
}

// sortedKeys returns a map's keys in ascending order.
func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
