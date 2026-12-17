package main

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/madnanrizqu/pokedexcli/internal/pokeapi"
	"github.com/madnanrizqu/pokedexcli/internal/pokedex"
)

// ballFindChance is how often exploring turns up a discarded ball.
const ballFindChance = 0.15

// commandExplore with an argument goes straight to a location; with no
// argument it opens a chooser so the player never has to type (or know) an
// area's name.
func commandExplore(cfg *config, args ...string) error {
	if len(args) > 1 {
		return errors.New("usage: explore [location_name]")
	}
	if len(args) == 1 {
		return exploreArea(cfg, args[0])
	}
	return browseAreas(cfg)
}

// browseAreas pages through location areas and lets the player pick one by
// number. It reads input itself, which is why config carries a readLine
// function: tests can hand it a scripted sequence of answers.
func browseAreas(cfg *config) error {
	if cfg.readLine == nil {
		return errors.New("interactive browsing is not available here")
	}

	var pageURL *string
	for {
		res, err := cfg.pokeapiClient.ListLocations(pageURL)
		if err != nil {
			return err
		}
		if len(res.Results) == 0 {
			return errors.New("no areas found")
		}

		fmt.Fprintf(cfg.out, "Areas (%d shown):\n", len(res.Results))
		for i, loc := range res.Results {
			fmt.Fprintf(cfg.out, "  %d. %s\n", i+1, loc.Name)
		}
		fmt.Fprintln(cfg.out, "Type a number to explore, left/right to page, or q to stop.")

		line, err := cfg.readLine()
		if err == io.EOF {
			fmt.Fprintln(cfg.out)
			return nil
		}
		if err != nil {
			return err
		}

		choice := strings.ToLower(strings.TrimSpace(line))
		switch choice {
		case "q", "quit", "exit", "":
			return nil

		case "left", "l", "back", "b":
			if res.Previous == nil {
				fmt.Fprintln(cfg.out, "You're already on the first page.")
				continue
			}
			pageURL = res.Previous
			continue

		case "right", "r", "next", "n":
			if res.Next == nil {
				fmt.Fprintln(cfg.out, "You're already on the last page.")
				continue
			}
			pageURL = res.Next
			continue
		}

		// Anything else is either an index into the current page or a typo.
		index, err := strconv.Atoi(choice)
		if err != nil || index < 1 || index > len(res.Results) {
			fmt.Fprintf(cfg.out, "Pick a number between 1 and %d, or left/right.\n", len(res.Results))
			continue
		}
		return exploreArea(cfg, res.Results[index-1].Name)
	}
}

// exploreArea prints what lives in a location. Shared by the direct
// `explore <name>` form and the chooser, so the output cannot drift apart.
func exploreArea(cfg *config, name string) error {
	res, err := cfg.pokeapiClient.Location(name)
	if err != nil {
		return err
	}

	fmt.Fprintf(cfg.out, "Exploring %s...\n", name)
	if len(res.PokemonEncounters) == 0 {
		fmt.Fprintln(cfg.out, "No pokemon found :(")
		fmt.Fprintln(cfg.out, "Pick another location by using map command")
	}
	fmt.Fprintln(cfg.out, "Found Pokemon:")
	for _, enc := range res.PokemonEncounters {
		fmt.Fprintf(cfg.out, "- %s\n", enc.Pokemon.Name)
	}

	// Scavenging needs no pokemon at all, so a player who has spent their
	// whole supply can still recover instead of being soft-locked out of
	// ever catching again.
	if cfg.rng.Float64() < ballFindChance {
		ball := pokedex.RandomBall(cfg.rng.Float64(), true)
		cfg.pokedex.AddBalls(ball.Name, 1)
		fmt.Fprintf(cfg.out, "You found a %s on the ground!\n", ball.Name)
		cfg.savePokedex()
	}

	return rollForEncounter(cfg, res.PokemonEncounters)
}

// rollForEncounter gives exploring a chance to end in a wild pokemon jumping
// out at the player, with a prompt to act on it immediately.
func rollForEncounter(cfg *config, encounters []pokeapi.PokemonEncounter) error {
	if len(encounters) == 0 {
		return nil
	}
	if cfg.rng.Float64() >= cfg.encounterChance {
		return nil
	}

	// Pick uniformly from what actually lives here, so the encounter is
	// plausible for the area rather than a global random species.
	wild := encounters[cfg.rng.Intn(len(encounters))].Pokemon.Name
	fmt.Fprintf(cfg.out, "A wild %s appeared!\n", wild)

	if cfg.readLine == nil {
		// Nothing to prompt with (tests, or a scripted pipe): just report
		// the sighting and let the player type catch/battle themselves.
		return nil
	}

	fmt.Fprintln(cfg.out, "What will you do? (catch / battle / run)")
	answer, err := cfg.readLine()
	if err != nil {
		// End of input: leave the encounter announced but unanswered.
		return nil
	}

	switch strings.ToLower(strings.TrimSpace(answer)) {
	case "catch", "c":
		return commandCatch(cfg, wild)

	case "battle", "b":
		return startEncounterBattle(cfg, wild)

	case "run", "r", "":
		fmt.Fprintf(cfg.out, "You got away from %s\n", wild)
		return nil

	default:
		fmt.Fprintln(cfg.out, "You hesitated and it got away.")
		return nil
	}
}

// startEncounterBattle fights the wild pokemon with the first party member,
// which is the party's lead — the same convention the games use.
func startEncounterBattle(cfg *config, wild string) error {
	members := cfg.pokedex.Party()
	if len(members) == 0 {
		return errors.New("you have no pokemon in your party to battle with")
	}
	return commandBattle(cfg, members[0].Name, wild)
}
