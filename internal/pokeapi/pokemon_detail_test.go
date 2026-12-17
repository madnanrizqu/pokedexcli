package pokeapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// newTestClient spins up a fake PokeAPI and points a Client at it by
// overriding the baseURL field, so no real network calls happen.
func newTestClient(t *testing.T, handler http.Handler) (*Client, func()) {
	t.Helper()

	srv := httptest.NewServer(handler)

	c := NewClient(2*time.Second, time.Minute)
	c.baseURL = srv.URL

	return c, srv.Close
}

func TestPokemonFetchesAndCaches(t *testing.T) {
	hits := 0
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if r.URL.Path != "/pokemon/pikachu" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		json.NewEncoder(w).Encode(map[string]any{
			"name":            "pikachu",
			"height":          4,
			"weight":          60,
			"base_experience": 112,
		})
	})

	c, cleanup := newTestClient(t, handler)
	defer cleanup()

	first, err := c.Pokemon("pikachu")
	if err != nil {
		t.Fatalf("Pokemon() error = %v", err)
	}
	if first.Name != "pikachu" || first.BaseExperience != 112 {
		t.Errorf("got %+v, want pikachu with base experience 112", first)
	}

	// Second call must be served from the cache: no extra HTTP hit.
	second, err := c.Pokemon("pikachu")
	if err != nil {
		t.Fatalf("Pokemon() cached call error = %v", err)
	}
	if second.Name != "pikachu" {
		t.Errorf("cached call returned %+v", second)
	}
	if hits != 1 {
		t.Errorf("server was hit %d times, want 1 (second call should be cached)", hits)
	}
}

func TestPokemonReturnsAnErrorForANon2xxStatus(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"error":"Not Found"}`, http.StatusNotFound)
	})

	c, cleanup := newTestClient(t, handler)
	defer cleanup()

	if _, err := c.Pokemon("missingno"); err == nil {
		t.Fatal("Pokemon() error = nil, want an error for a 404")
	}
}

func TestPokemonDoesNotCacheFailures(t *testing.T) {
	calls := 0
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		http.Error(w, "boom", http.StatusInternalServerError)
	})

	c, cleanup := newTestClient(t, handler)
	defer cleanup()

	if _, err := c.Pokemon("pikachu"); err == nil {
		t.Fatal("first call should have failed")
	}
	if _, err := c.Pokemon("pikachu"); err == nil {
		t.Fatal("second call should have failed too")
	}
	if calls != 2 {
		t.Errorf("server hit %d times, want 2 — a failure must not be cached", calls)
	}
}

// TestWithBaseURLOverridesTheClientRoot covers the Option path in NewClient,
// which the other tests bypass by setting the field directly.
func TestWithBaseURLOverridesTheClientRoot(t *testing.T) {
	const custom = "https://example.invalid/api/v2"

	if got := NewClient(time.Second, time.Second, WithBaseURL(custom)).baseURL; got != custom {
		t.Errorf("baseURL = %q, want %q", got, custom)
	}
	// With no option the default must still apply.
	if got := NewClient(time.Second, time.Second).baseURL; got != defaultBaseURL {
		t.Errorf("baseURL = %q, want the default %q", got, defaultBaseURL)
	}
}
