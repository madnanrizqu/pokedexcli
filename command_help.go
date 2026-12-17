package main

import (
	"fmt"
	"sort"
)

func commandHelp(cfg *config, args ...string) error {
	fmt.Fprintln(cfg.out)
	fmt.Fprintln(cfg.out, "Welcome to the Pokedex!")
	fmt.Fprintln(cfg.out, "Usage:")
	fmt.Fprintln(cfg.out)

	// Map iteration order is deliberately randomised in Go, so sort the names
	// to keep help output stable between runs (and assertable in tests).
	names := make([]string, 0, len(cfg.Commands))
	for name := range cfg.Commands {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		cmd := cfg.Commands[name]
		fmt.Fprintf(cfg.out, "%s: %s\n", cmd.name, cmd.description)
	}
	fmt.Fprintln(cfg.out)

	return nil
}
