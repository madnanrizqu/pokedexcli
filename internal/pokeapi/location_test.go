package pokeapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestListLocationsFetchesAndCaches(t *testing.T) {
	hits := 0
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if r.URL.Path != "/location-area" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		json.NewEncoder(w).Encode(map[string]any{
			"count":   2,
			"results": []map[string]string{{"name": "canalave-city"}},
		})
	})

	c, cleanup := newTestClient(t, handler)
	defer cleanup()

	first, err := c.ListLocations(nil)
	if err != nil {
		t.Fatalf("ListLocations() error = %v", err)
	}
	if len(first.Results) != 1 || first.Results[0].Name != "canalave-city" {
		t.Errorf("Results = %+v, want canalave-city", first.Results)
	}

	// A repeat call must come from the cache.
	if _, err := c.ListLocations(nil); err != nil {
		t.Fatalf("cached ListLocations() error = %v", err)
	}
	if hits != 1 {
		t.Errorf("server hit %d times, want 1", hits)
	}
}

func TestListLocationsFollowsAPaginationURL(t *testing.T) {
	// When pageUrl is set it replaces the base URL outright, which is how the
	// REPL pages forwards and backwards.
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/some-other-page" {
			t.Errorf("unexpected path %q — pageUrl should have been used verbatim", r.URL.Path)
		}
		json.NewEncoder(w).Encode(map[string]any{"results": []map[string]string{}})
	})

	c, cleanup := newTestClient(t, handler)
	defer cleanup()

	page := c.baseURL + "/some-other-page"
	if _, err := c.ListLocations(&page); err != nil {
		t.Fatalf("ListLocations(page) error = %v", err)
	}
}

func TestListLocationsErrorsOnANon2xxStatus(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusInternalServerError)
	})

	c, cleanup := newTestClient(t, handler)
	defer cleanup()

	if _, err := c.ListLocations(nil); err == nil {
		t.Fatal("ListLocations() error = nil, want an error for a 500")
	}
}

func TestLocationFetchesASingleArea(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/location-area/pallet-town" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		json.NewEncoder(w).Encode(map[string]any{
			"name": "pallet-town",
			"pokemon_encounters": []map[string]any{
				{"pokemon": map[string]string{"name": "pikachu"}},
			},
		})
	})

	c, cleanup := newTestClient(t, handler)
	defer cleanup()

	got, err := c.Location("pallet-town")
	if err != nil {
		t.Fatalf("Location() error = %v", err)
	}
	if len(got.PokemonEncounters) != 1 {
		t.Fatalf("PokemonEncounters has %d entries, want 1", len(got.PokemonEncounters))
	}
	if got.PokemonEncounters[0].Pokemon.Name != "pikachu" {
		t.Errorf("encounter = %q, want pikachu", got.PokemonEncounters[0].Pokemon.Name)
	}

	// Second call should be served from the cache with no extra request.
	if _, err := c.Location("pallet-town"); err != nil {
		t.Fatalf("cached Location() error = %v", err)
	}
}

func TestLocationErrorsOnMissingArea(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "not found", http.StatusNotFound)
	})

	c, cleanup := newTestClient(t, handler)
	defer cleanup()

	if _, err := c.Location("nowhere"); err == nil {
		t.Fatal("Location() error = nil, want an error for a 404")
	}
}

// TestClientTimeoutIsConfigured guards the wiring in NewClient: without a
// timeout a hung server would freeze the REPL forever.
func TestClientTimeoutIsConfigured(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(500 * time.Millisecond)
	}))
	defer srv.Close()

	c := NewClient(50*time.Millisecond, time.Minute)
	c.baseURL = srv.URL

	start := time.Now()
	if _, err := c.Location("slow"); err == nil {
		t.Fatal("Location() error = nil, want a timeout error")
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Errorf("took %v, want it to give up around 50ms", elapsed)
	}
}

// TestLocationReportsCorruptCacheEntries covers the cache-hit branch: a
// poisoned cache must surface an error, not silently return a zero-value area.
func TestLocationReportsCorruptCacheEntries(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"name": "pallet-town"})
	})

	c, cleanup := newTestClient(t, handler)
	defer cleanup()

	url := c.baseURL + "/location-area/pallet-town"
	c.cache.Add(url, []byte("{not json"))

	if _, err := c.Location("pallet-town"); err == nil {
		t.Fatal("Location() error = nil, want an error for a corrupt cache entry")
	}
}

// TestPokemonReportsCorruptCacheEntries is the pokemon-side equivalent.
func TestPokemonReportsCorruptCacheEntries(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"name": "pikachu"})
	})

	c, cleanup := newTestClient(t, handler)
	defer cleanup()

	c.cache.Add(c.baseURL+"/pokemon/pikachu", []byte("\x00\x01\x02"))

	if _, err := c.Pokemon("pikachu"); err == nil {
		t.Fatal("Pokemon() error = nil, want an error for a corrupt cache entry")
	}
}

// TestPokemonRejectsA2xxWithAnUnreadableBody: a 200 that isn't valid JSON is
// still a failure — otherwise the REPL would show an empty pokemon.
func TestPokemonRejectsA2xxWithAnUnreadableBody(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("<html>not json</html>"))
	})

	c, cleanup := newTestClient(t, handler)
	defer cleanup()

	if _, err := c.Pokemon("pikachu"); err == nil {
		t.Fatal("Pokemon() error = nil, want an error for a non-JSON 200")
	}
}

// TestPokemonFailsWhenTheServerIsUnreachable covers the transport error path.
func TestPokemonFailsWhenTheServerIsUnreachable(t *testing.T) {
	c := NewClient(100*time.Millisecond, time.Minute)
	c.baseURL = "http://127.0.0.1:1" // nothing listens here

	if _, err := c.Pokemon("pikachu"); err == nil {
		t.Fatal("Pokemon() error = nil, want a connection error")
	}
}

// TestListLocationsRejectsANonJSONBody covers the fresh-response unmarshal path.
func TestListLocationsRejectsANonJSONBody(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("<html>oops</html>"))
	})

	c, cleanup := newTestClient(t, handler)
	defer cleanup()

	if _, err := c.ListLocations(nil); err == nil {
		t.Fatal("ListLocations() error = nil, want an error for a non-JSON body")
	}
}

// TestListLocationsReportsCorruptCacheEntries covers the cache-hit error path.
func TestListLocationsReportsCorruptCacheEntries(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"results": []map[string]string{}})
	})

	c, cleanup := newTestClient(t, handler)
	defer cleanup()

	c.cache.Add(c.baseURL+"/location-area", []byte("}broken{"))

	if _, err := c.ListLocations(nil); err == nil {
		t.Fatal("ListLocations() error = nil, want an error for a corrupt cache entry")
	}
}

// TestListLocationsFailsWhenTheServerIsUnreachable covers the Do error path.
func TestListLocationsFailsWhenTheServerIsUnreachable(t *testing.T) {
	c := NewClient(100*time.Millisecond, time.Minute)
	c.baseURL = "http://127.0.0.1:1"

	if _, err := c.ListLocations(nil); err == nil {
		t.Fatal("ListLocations() error = nil, want a connection error")
	}
}

// TestListLocationsRejectsAMalformedPageURL covers http.NewRequest failing,
// which happens when a pagination URL contains characters a URL may not have.
func TestListLocationsRejectsAMalformedPageURL(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})
	c, cleanup := newTestClient(t, handler)
	defer cleanup()

	bad := c.baseURL + "/location-area\x7f" // DEL is illegal in a URL
	if _, err := c.ListLocations(&bad); err == nil {
		t.Fatal("ListLocations() error = nil, want an error for a malformed URL")
	}
}

// TestLocationRejectsANonJSONBody covers the fresh-response unmarshal path.
func TestLocationRejectsANonJSONBody(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("<html>oops</html>"))
	})

	c, cleanup := newTestClient(t, handler)
	defer cleanup()

	if _, err := c.Location("pallet-town"); err == nil {
		t.Fatal("Location() error = nil, want an error for a non-JSON body")
	}
}

// TestLocationRejectsAMalformedName covers http.NewRequest failing.
func TestLocationRejectsAMalformedName(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})
	c, cleanup := newTestClient(t, handler)
	defer cleanup()

	if _, err := c.Location("bad\x7fname"); err == nil {
		t.Fatal("Location() error = nil, want an error for an illegal URL")
	}
}
