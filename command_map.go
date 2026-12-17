package main

import (
	"errors"
	"fmt"
)

func commandMap(cfg *config, args ...string) error {
	if cfg.prevUrl != nil && cfg.nextUrl == nil {
		return errors.New("you're on the last page")
	}

	res, err := cfg.pokeapiClient.ListLocations(cfg.nextUrl)
	if err != nil {
		return err
	}

	cfg.nextUrl = res.Next
	cfg.prevUrl = res.Previous

	for _, loc := range res.Results {
		fmt.Fprintln(cfg.out, loc.Name)
	}

	return nil
}

func commandMapB(cfg *config, args ...string) error {
	if cfg.prevUrl == nil {
		return errors.New("you're on the first page")
	}

	res, err := cfg.pokeapiClient.ListLocations(cfg.prevUrl)
	if err != nil {
		return err
	}

	cfg.nextUrl = res.Next
	cfg.prevUrl = res.Previous

	for _, loc := range res.Results {
		fmt.Fprintln(cfg.out, loc.Name)
	}

	return nil
}
