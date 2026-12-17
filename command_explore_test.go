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

// newExploreConfig serves a two-page location list plus one explorable area,
// and returns a config wired to a scripted input.
func newExploreConfig(t *testing.T, answers ...string) (*config, *bytes.Buffer) {
	t.Helper()

	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Pagination URLs must be absolute: ListLocations fetches them
		// verbatim, exactly as the real PokeAPI returns them.
		page2 := srv.URL + "/page2"
		page1 := srv.URL + "/location-area"

		switch {
		case r.URL.Path == "/location-area":
			json.NewEncoder(w).Encode(map[string]any{
				"next":     page2,
				"previous": nil,
				"results":  []map[string]string{{"name": "area-one"}, {"name": "area-two"}},
			})
		case r.URL.Path == "/page2":
			json.NewEncoder(w).Encode(map[string]any{
				"next":     nil,
				"previous": page1,
				"results":  []map[string]string{{"name": "area-three"}},
			})
		case r.URL.Path == "/location-area/area-three":
			json.NewEncoder(w).Encode(map[string]any{
				"name": "area-three",
				"pokemon_encounters": []map[string]any{
					{"pokemon": map[string]string{"name": "pikachu"}},
				},
			})
		default:
			// Unmapped names (like area-one) 404, which is how the
			// pick-by-number test proves which area was selected.
			http.Error(w, "not found", http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)

	cfg, out := newTestConfig()
	cfg.pokeapiClient = pokeapi.NewClient(2*time.Second, time.Minute, pokeapi.WithBaseURL(srv.URL))
	withScriptedInput(cfg, answers...)
	return cfg, out
}

func TestExploreWithANameGoesStraightThere(t *testing.T) {
	cfg, out := newExploreConfig(t)

	if err := commandExplore(cfg, "area-three"); err != nil {
		t.Fatalf("commandExplore(area-three) error = %v", err)
	}
	if !strings.Contains(out.String(), "pikachu") {
		t.Errorf("output should list pikachu:\n%s", out.String())
	}
}

func TestExploreRejectsTooManyArguments(t *testing.T) {
	cfg, _ := newExploreConfig(t)

	if err := commandExplore(cfg, "a", "b"); err == nil {
		t.Fatal("commandExplore() with two args should error")
	}
}

func TestBrowseAreasPicksByNumber(t *testing.T) {
	cfg, _ := newExploreConfig(t, "1")

	// Selecting index 1 on page one explores area-one, which the fake server
	// does not map, so the 404 proves exactly which area was requested.
	err := commandExplore(cfg)
	if err == nil || !strings.Contains(err.Error(), "404") {
		t.Errorf("commandExplore() error = %v, want a 404 for the unknown area", err)
	}
}

func TestBrowseAreasPagesRightThenPicks(t *testing.T) {
	cfg, out := newExploreConfig(t, "right", "1")

	if err := commandExplore(cfg); err != nil {
		t.Fatalf("commandExplore() error = %v", err)
	}

	text := out.String()
	if !strings.Contains(text, "area-three") {
		t.Errorf("output never showed the second page:\n%s", text)
	}
	if !strings.Contains(text, "Exploring area-three") {
		t.Errorf("output never explored the picked area:\n%s", text)
	}
}

func TestBrowseAreasStopsAtTheFirstPage(t *testing.T) {
	cfg, out := newExploreConfig(t, "left", "q")

	if err := commandExplore(cfg); err != nil {
		t.Fatalf("commandExplore() error = %v", err)
	}

	if !strings.Contains(out.String(), "already on the first page") {
		t.Errorf("output should warn about the first page:\n%s", out.String())
	}
}

func TestBrowseAreasRejectsABogusChoice(t *testing.T) {
	cfg, out := newExploreConfig(t, "banana", "99", "q")

	if err := commandExplore(cfg); err != nil {
		t.Fatalf("commandExplore() error = %v", err)
	}

	text := out.String()
	// Both the non-numeric and the out-of-range answers must be rejected.
	if got := strings.Count(text, "Pick a number between 1 and"); got != 2 {
		t.Errorf("rejection appeared %d times, want 2:\n%s", got, text)
	}
}

func TestBrowseAreasQuitsOnQ(t *testing.T) {
	cfg, out := newExploreConfig(t, "q")

	if err := commandExplore(cfg); err != nil {
		t.Fatalf("commandExplore() error = %v", err)
	}
	if strings.Contains(out.String(), "Exploring") {
		t.Error("q should exit without exploring")
	}
}

func TestBrowseAreasExitsCleanlyOnEndOfInput(t *testing.T) {
	cfg, _ := newExploreConfig(t) // no answers at all -> immediate EOF

	if err := commandExplore(cfg); err != nil {
		t.Fatalf("commandExplore() error = %v, want a clean exit on EOF", err)
	}
}

func TestBrowseAreasErrorsWithoutAnInputSource(t *testing.T) {
	cfg, _ := newTestConfig() // no readLine configured

	if err := commandExplore(cfg); err == nil {
		t.Fatal("commandExplore() error = nil when no input source is available")
	}
}
