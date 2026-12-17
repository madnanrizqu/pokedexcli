package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/madnanrizqu/pokedexcli/internal/pokeapi"
)

// newEncounterConfig serves an area that always yields exactly one wild
// pokemon, forces the encounter roll to succeed, and answers prompts from a
// scripted input.
func newEncounterConfig(t *testing.T, answers ...string) (*config, *bytes.Buffer) {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Route by path so /pokemon/... returns a pokemon, not the area.
		switch {
		case strings.HasPrefix(r.URL.Path, "/pokemon/"):
			json.NewEncoder(w).Encode(map[string]any{
				"name":            "pikachu",
				"base_experience": 112,
				"stats": []map[string]any{
					{"base_stat": 35, "stat": map[string]string{"name": "hp"}},
					{"base_stat": 55, "stat": map[string]string{"name": "attack"}},
					{"base_stat": 40, "stat": map[string]string{"name": "defense"}},
					{"base_stat": 90, "stat": map[string]string{"name": "speed"}},
				},
			})
		default:
			json.NewEncoder(w).Encode(map[string]any{
				"name": "test-area",
				"pokemon_encounters": []map[string]any{
					{"pokemon": map[string]string{"name": "pikachu"}},
				},
			})
		}
	}))
	t.Cleanup(srv.Close)

	cfg, out := newTestConfig()
	cfg.pokeapiClient = pokeapi.NewClient(2*time.Second, time.Minute,
		pokeapi.WithBaseURL(srv.URL))
	cfg.encounterChance = 1.0 // always encounter, so no test depends on luck
	withScriptedInput(cfg, answers...)
	return cfg, out
}

func TestExploreAnnouncesAWildEncounter(t *testing.T) {
	cfg, out := newEncounterConfig(t, "run")

	if err := commandExplore(cfg, "test-area"); err != nil {
		t.Fatalf("commandExplore() error = %v", err)
	}

	text := out.String()
	if !strings.Contains(text, "A wild pikachu appeared!") {
		t.Errorf("output never announced the encounter:\n%s", text)
	}
	if !strings.Contains(text, "catch / battle / run") {
		t.Errorf("output never offered choices:\n%s", text)
	}
}

func TestExploreSkipsTheEncounterWhenTheRollFails(t *testing.T) {
	cfg, out := newEncounterConfig(t, "run")
	cfg.encounterChance = 0 // never encounter

	if err := commandExplore(cfg, "test-area"); err != nil {
		t.Fatalf("commandExplore() error = %v", err)
	}

	if strings.Contains(out.String(), "A wild") {
		t.Errorf("an encounter fired at chance 0:\n%s", out.String())
	}
}

func TestExploreRunFleeesWithoutFighting(t *testing.T) {
	cfg, out := newEncounterConfig(t, "run")

	if err := commandExplore(cfg, "test-area"); err != nil {
		t.Fatalf("commandExplore() error = %v", err)
	}

	text := out.String()
	if !strings.Contains(text, "got away") {
		t.Errorf("running should confirm the escape:\n%s", text)
	}
	if strings.Contains(text, "A battle begins") {
		t.Errorf("running should not start a battle:\n%s", text)
	}
}

func TestExploreCatchFromAnEncounterCatches(t *testing.T) {
	cfg, out := newEncounterConfig(t, "catch")

	// A seeded rng decides the catch, so assert on whichever branch it took
	// rather than assuming success.
	if err := commandExplore(cfg, "test-area"); err != nil {
		t.Fatalf("commandExplore() error = %v", err)
	}

	text := out.String()
	if !strings.Contains(text, "was caught") && !strings.Contains(text, "escaped") {
		t.Errorf("catching from an encounter should attempt a catch:\n%s", text)
	}
}

func TestExploreBattleFromAnEncounterUsesTheLeadPartyMember(t *testing.T) {
	cfg, out := newEncounterConfig(t, "battle")
	cfg.pokedex.Add(pokeapi.RespShallowPokemon{Name: "machop"})
	cfg.pokedex.AddToParty("machop")

	if err := commandExplore(cfg, "test-area"); err != nil {
		t.Fatalf("commandExplore() error = %v", err)
	}

	if !strings.Contains(out.String(), "A battle begins: machop") {
		t.Errorf("battle should use the party's lead pokemon:\n%s", out.String())
	}
	if !strings.Contains(out.String(), "vs pikachu") {
		t.Errorf("battle opponent should be the wild pokemon, not the area:\n%s", out.String())
	}
}

func TestExploreBattleFromAnEncounterNeedsAParty(t *testing.T) {
	cfg, _ := newEncounterConfig(t, "battle")

	err := commandExplore(cfg, "test-area")
	if err == nil {
		t.Fatal("commandExplore() error = nil with no party to battle with")
	}
	if !strings.Contains(err.Error(), "no pokemon in your party") {
		t.Errorf("error = %q, want a 'no pokemon in your party' message", err)
	}
}

func TestExploreIgnoresAnUnrecognisedAnswer(t *testing.T) {
	cfg, out := newEncounterConfig(t, "freeze")

	if err := commandExplore(cfg, "test-area"); err != nil {
		t.Fatalf("commandExplore() error = %v", err)
	}

	if !strings.Contains(out.String(), "hesitated") {
		t.Errorf("an unknown answer should be handled gracefully:\n%s", out.String())
	}
}

func TestExploreSurvivesEndOfInputDuringAnEncounter(t *testing.T) {
	cfg, _ := newEncounterConfig(t) // no answers -> EOF at the prompt

	if err := commandExplore(cfg, "test-area"); err != nil {
		t.Fatalf("commandExplore() error = %v, want a clean exit on EOF", err)
	}
}

func TestExploreWithNoEncountersSkipsTheRoll(t *testing.T) {
	// An area with nothing in it cannot produce an encounter, and must not
	// block waiting for input.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{
			"name":               "empty-area",
			"pokemon_encounters": []map[string]any{},
		})
	}))
	t.Cleanup(srv.Close)

	cfg, _ := newTestConfig()
	cfg.pokeapiClient = pokeapi.NewClient(2*time.Second, time.Minute,
		pokeapi.WithBaseURL(srv.URL))
	cfg.encounterChance = 1.0
	withScriptedInput(cfg) // would EOF immediately if anything asked

	if err := commandExplore(cfg, "empty-area"); err != nil {
		t.Fatalf("commandExplore() error = %v", err)
	}
}

func TestEncounterChanceDefaultsToZeroInTests(t *testing.T) {
	// newTestConfig must leave encounterChance at 0 so unrelated tests can
	// never be disturbed by a wild pokemon mid-assertion.
	cfg, _ := newTestConfig()
	if cfg.encounterChance != 0 {
		t.Errorf("encounterChance = %v, want 0 by default in tests", cfg.encounterChance)
	}
}
