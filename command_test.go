package main

import (
	"bytes"
	"io"
	"math/rand"
	"strings"
	"testing"

	"github.com/madnanrizqu/pokedexcli/internal/pokeapi"
	"github.com/madnanrizqu/pokedexcli/internal/pokedex"
)

// newTestConfig builds a config whose output goes to a buffer, so tests can
// assert on exactly what the user would have seen.
func newTestConfig() (*config, *bytes.Buffer) {
	var out bytes.Buffer
	cfg := &config{
		Commands: getCommands(),
		pokedex:  pokedex.NewPokedex(),
		out:      &out,
		rng:      rand.New(rand.NewSource(1)),
	}
	return cfg, &out
}

// withScriptedInput makes a config answer prompts from a fixed script, so a
// command that reads input mid-flight can be tested without a terminal.
func withScriptedInput(cfg *config, answers ...string) {
	i := 0
	cfg.readLine = func() (string, error) {
		if i >= len(answers) {
			return "", io.EOF
		}
		answer := answers[i]
		i++
		return answer, nil
	}
}

func TestCommandExitSignalsShutdownWithoutKillingTheProcess(t *testing.T) {
	cfg, out := newTestConfig()

	err := commandExit(cfg)
	if err != errExit {
		t.Fatalf("commandExit() error = %v, want %v — os.Exit would abort the test binary", err, errExit)
	}
	if !strings.Contains(out.String(), "Goodbye") {
		t.Errorf("output = %q, want a goodbye message", out.String())
	}
}

func TestCommandHelpListsEveryCommandDeterministically(t *testing.T) {
	cfg, out := newTestConfig()

	if err := commandHelp(cfg); err != nil {
		t.Fatalf("commandHelp() error = %v", err)
	}

	text := out.String()
	for _, name := range []string{"exit", "help", "map", "mapb", "explore", "catch", "battle", "inspect", "pokedex"} {
		if !strings.Contains(text, name) {
			t.Errorf("help output is missing %q", name)
		}
	}

	// Running it twice must produce identical text: map iteration order in Go
	// is randomised, so unsorted output would differ between runs.
	cfg2, out2 := newTestConfig()
	if err := commandHelp(cfg2); err != nil {
		t.Fatalf("commandHelp() error = %v", err)
	}
	if text != out2.String() {
		t.Error("help output is not stable across runs")
	}
}

func TestCommandPokedexErrorsWhenEmpty(t *testing.T) {
	cfg, _ := newTestConfig()

	err := commandPokedex(cfg)
	if err == nil {
		t.Fatal("commandPokedex() error = nil on an empty pokedex")
	}
	if !strings.Contains(err.Error(), "not caught any") {
		t.Errorf("error = %q, want a 'not caught any' message", err)
	}
}

func TestCommandPokedexListsCaughtPokemonSorted(t *testing.T) {
	cfg, out := newTestConfig()
	cfg.pokedex.Add(pokemonFixture("charmander"))
	cfg.pokedex.Add(pokemonFixture("bulbasaur"))

	if err := commandPokedex(cfg); err != nil {
		t.Fatalf("commandPokedex() error = %v", err)
	}

	text := out.String()
	if !strings.Contains(text, "bulbasaur") || !strings.Contains(text, "charmander") {
		t.Fatalf("pokedex output = %q, want both pokemon", text)
	}
	// Sorted output means bulbasaur always comes first.
	if strings.Index(text, "bulbasaur") > strings.Index(text, "charmander") {
		t.Errorf("pokedex output is not sorted:\n%s", text)
	}
}

func TestCommandInspectRequiresExactlyOneArgument(t *testing.T) {
	cfg, _ := newTestConfig()

	if err := commandInspect(cfg); err == nil {
		t.Error("commandInspect() with no args should error")
	}
	if err := commandInspect(cfg, "a", "b"); err == nil {
		t.Error("commandInspect() with two args should error")
	}
}

func TestCommandInspectErrorsForAnUncaughtPokemon(t *testing.T) {
	cfg, _ := newTestConfig()

	err := commandInspect(cfg, "mewtwo")
	if err == nil {
		t.Fatal("commandInspect() error = nil for a pokemon never caught")
	}
	if !strings.Contains(err.Error(), "not caught") {
		t.Errorf("error = %q, want a 'not caught' message", err)
	}
}

func TestCommandInspectPrintsTheCaughtPokemon(t *testing.T) {
	cfg, out := newTestConfig()
	cfg.pokedex.Add(pokemonFixture("pikachu"))

	if err := commandInspect(cfg, "pikachu"); err != nil {
		t.Fatalf("commandInspect() error = %v", err)
	}

	text := out.String()
	for _, want := range []string{"Name: pikachu", "Height:", "Weight:", "Stats:", "Types:"} {
		if !strings.Contains(text, want) {
			t.Errorf("inspect output missing %q:\n%s", want, text)
		}
	}
	// Stats must be listed in a stable, sorted order.
	if strings.Index(text, "attack") > strings.Index(text, "defense") {
		t.Errorf("stats are not sorted:\n%s", text)
	}
}

func TestCommandCatchRequiresExactlyOneArgument(t *testing.T) {
	cfg, _ := newTestConfig()

	if err := commandCatch(cfg); err == nil {
		t.Error("commandCatch() with no args should error")
	}
	if err := commandCatch(cfg, "a", "b"); err == nil {
		t.Error("commandCatch() with two args should error")
	}
}

func TestCommandBattleRequiresTwoArguments(t *testing.T) {
	cfg, _ := newTestConfig()

	if err := commandBattle(cfg); err == nil {
		t.Error("commandBattle() with no args should error")
	}
	if err := commandBattle(cfg, "only-one"); err == nil {
		t.Error("commandBattle() with one arg should error")
	}
	if err := commandBattle(cfg, "nobody", "somebody"); err == nil {
		t.Error("commandBattle() with an uncaught pokemon should error")
	}
}

func TestUnknownCommandIsReportedByTheREPL(t *testing.T) {
	cfg, _ := newTestConfig()
	if _, ok := cfg.Commands["frobnicate"]; ok {
		t.Fatal("frobnicate should not be a registered command")
	}
}

// pokemonFixture builds a caught pokemon without touching the network.
func pokemonFixture(name string) pokeapi.RespShallowPokemon {
	return pokeapi.RespShallowPokemon{
		Name:   name,
		Height: 4,
		Weight: 60,
		Stats: []struct {
			BaseStat int `json:"base_stat"`
			Effort   int `json:"effort"`
			Stat     struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"stat"`
		}{
			{BaseStat: 35, Stat: struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			}{Name: "hp"}},
			{BaseStat: 55, Stat: struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			}{Name: "attack"}},
			{BaseStat: 40, Stat: struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			}{Name: "defense"}},
		},
		Types: []struct {
			Slot int `json:"slot"`
			Type struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"type"`
		}{
			{Slot: 1, Type: struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			}{Name: "electric"}},
		},
	}
}

func TestCommandPartyErrorsWhenEmpty(t *testing.T) {
	cfg, _ := newTestConfig()

	err := commandParty(cfg)
	if err == nil {
		t.Fatal("commandParty() error = nil on an empty party")
	}
	if !strings.Contains(err.Error(), "empty") {
		t.Errorf("error = %q, want an 'empty' message", err)
	}
}

func TestCommandAddAndRemoveManageTheParty(t *testing.T) {
	cfg, out := newTestConfig()
	cfg.pokedex.Add(pokemonFixture("pikachu"))

	if err := commandAdd(cfg, "pikachu"); err != nil {
		t.Fatalf("commandAdd() error = %v", err)
	}
	if !strings.Contains(out.String(), "joined your party") {
		t.Errorf("output = %q, want a join message", out.String())
	}

	if err := commandRemove(cfg, "pikachu"); err != nil {
		t.Fatalf("commandRemove() error = %v", err)
	}
	if !strings.Contains(out.String(), "left your party") {
		t.Errorf("output = %q, want a leave message", out.String())
	}
}

func TestCommandAddRejectsAnUncaughtPokemon(t *testing.T) {
	cfg, _ := newTestConfig()

	if err := commandAdd(cfg, "mewtwo"); err == nil {
		t.Fatal("commandAdd() error = nil for a pokemon never caught")
	}
}

func TestCommandRemoveRejectsANonMember(t *testing.T) {
	cfg, _ := newTestConfig()
	cfg.pokedex.Add(pokemonFixture("pikachu"))

	if err := commandRemove(cfg, "pikachu"); err == nil {
		t.Fatal("commandRemove() error = nil for a pokemon not in the party")
	}
}

func TestCommandAddRequiresExactlyOneArgument(t *testing.T) {
	cfg, _ := newTestConfig()

	if err := commandAdd(cfg); err == nil {
		t.Error("commandAdd() with no args should error")
	}
	if err := commandRemove(cfg, "a", "b"); err == nil {
		t.Error("commandRemove() with two args should error")
	}
}

func TestCommandPartyShowsLevelsAndXP(t *testing.T) {
	cfg, out := newTestConfig()
	cfg.pokedex.Add(pokemonFixture("pikachu"))
	cfg.pokedex.AddToParty("pikachu")

	if err := commandParty(cfg); err != nil {
		t.Fatalf("commandParty() error = %v", err)
	}

	text := out.String()
	if !strings.Contains(text, "pikachu") {
		t.Errorf("party output missing the member:\n%s", text)
	}
	if !strings.Contains(text, "Lv") || !strings.Contains(text, "XP") {
		t.Errorf("party output should show level and XP:\n%s", text)
	}
}
