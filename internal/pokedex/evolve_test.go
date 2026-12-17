package pokedex

import (
	"strings"
	"testing"
	"time"
)

// fakeClock returns a clock the test can advance by hand, so no test ever
// sleeps. This is the payoff for injecting the time source.
type fakeClock struct {
	now time.Time
}

func (c *fakeClock) advance(d time.Duration) { c.now = c.now.Add(d) }

func newEvolvingPokedex(t *testing.T, wait time.Duration) (*Pokedex, *fakeClock) {
	t.Helper()
	clock := &fakeClock{now: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
	p := NewPokedex(WithEvolveAfter(wait), WithClock(func() time.Time { return clock.now }))
	return p, clock
}

func TestEvolveIsRefusedBeforeTheTimerElapses(t *testing.T) {
	p, _ := newEvolvingPokedex(t, 5*time.Minute)
	p.Add(pokemonResponse("charmander", 1, 1, 1, 1))

	_, did, err := p.Evolve("charmander")
	if err != nil {
		t.Fatalf("Evolve() error = %v, want nil", err)
	}
	if did {
		t.Fatal("Evolve() reported success before the timer elapsed")
	}
}

func TestEvolveSucceedsOnceTheTimerElapses(t *testing.T) {
	p, clock := newEvolvingPokedex(t, 5*time.Minute)
	p.Add(pokemonResponse("charmander", 1, 1, 1, 1))

	clock.advance(5 * time.Minute)

	evolved, did, err := p.Evolve("charmander")
	if err != nil {
		t.Fatalf("Evolve() error = %v", err)
	}
	if !did {
		t.Fatal("Evolve() reported no change after the timer elapsed")
	}
	if evolved.Name != "charmeleon" {
		t.Errorf("Name = %q, want charmeleon", evolved.Name)
	}
}

func TestEvolveMovesTheMapKey(t *testing.T) {
	p, clock := newEvolvingPokedex(t, time.Second)
	p.Add(pokemonResponse("charmander", 1, 1, 1, 1))
	clock.advance(time.Second)

	if _, _, err := p.Evolve("charmander"); err != nil {
		t.Fatalf("Evolve() error = %v", err)
	}

	if _, ok := p.Get("charmander"); ok {
		t.Error("the old species should no longer be in the pokedex")
	}
	if _, ok := p.Get("charmeleon"); !ok {
		t.Error("the evolved species should be in the pokedex")
	}
}

func TestEvolveUpdatesThePartySlot(t *testing.T) {
	// Evolution renames the pokemon; the party stores names, so the slot
	// must be rewritten or the member silently disappears from the party.
	p, clock := newEvolvingPokedex(t, time.Second)
	p.Add(pokemonResponse("charmander", 1, 1, 1, 1))
	p.AddToParty("charmander")
	clock.advance(time.Second)

	if _, _, err := p.Evolve("charmander"); err != nil {
		t.Fatalf("Evolve() error = %v", err)
	}

	members := p.Party()
	if len(members) != 1 {
		t.Fatalf("Party() has %d members, want 1", len(members))
	}
	if members[0].Name != "charmeleon" {
		t.Errorf("party member = %q, want charmeleon", members[0].Name)
	}
}

func TestEvolveBoostsStats(t *testing.T) {
	p, clock := newEvolvingPokedex(t, time.Second)
	p.Add(pokemonResponse("charmander", 39, 52, 43, 65))
	clock.advance(time.Second)

	evolved, _, err := p.Evolve("charmander")
	if err != nil {
		t.Fatalf("Evolve() error = %v", err)
	}

	// 39 * 1.25 = 48.75 -> truncated to 48.
	if got := evolved.Stats["hp"]; got != 48 {
		t.Errorf("hp = %d, want 48 after a 1.25x boost", got)
	}
	if got := evolved.Stats["attack"]; got != 65 {
		t.Errorf("attack = %d, want 65 after a 1.25x boost", got)
	}
}

func TestEvolvePreservesLevelAndXP(t *testing.T) {
	p, clock := newEvolvingPokedex(t, time.Second)
	p.Add(pokemonResponse("charmander", 39, 52, 43, 65))
	p.AwardXP("charmander", 500) // now level 6
	clock.advance(time.Second)

	evolved, _, err := p.Evolve("charmander")
	if err != nil {
		t.Fatalf("Evolve() error = %v", err)
	}

	if evolved.Level != 6 {
		t.Errorf("Level = %d, want 6 — evolution must not reset progress", evolved.Level)
	}
}

func TestEvolveRestartsTheTimerForTheNextStage(t *testing.T) {
	p, clock := newEvolvingPokedex(t, time.Second)
	p.Add(pokemonResponse("charmander", 1, 1, 1, 1))

	clock.advance(time.Second)
	if _, _, err := p.Evolve("charmander"); err != nil {
		t.Fatalf("first Evolve() error = %v", err)
	}

	// Immediately trying again must fail: charmeleon needs its own wait.
	if _, did, err := p.Evolve("charmeleon"); err != nil {
		t.Fatalf("second Evolve() error = %v", err)
	} else if did {
		t.Error("second stage evolved instantly; the timer should have restarted")
	}

	clock.advance(time.Second)
	if _, did, err := p.Evolve("charmeleon"); err != nil {
		t.Fatalf("third Evolve() error = %v", err)
	} else if !did {
		t.Error("second stage should evolve after its own wait")
	} else {
		// charmeleon -> charizard
		if mon, _ := p.Get("charizard"); mon.Name != "charizard" {
			t.Errorf("final form = %q, want charizard", mon.Name)
		}
	}
}

func TestEvolveErrorsForAnUnknownPokemon(t *testing.T) {
	p, _ := newEvolvingPokedex(t, time.Second)

	if _, _, err := p.Evolve("mewtwo"); err == nil {
		t.Fatal("Evolve() error = nil for a pokemon never caught")
	}
}

func TestEvolveErrorsForASpeciesWithNoNextForm(t *testing.T) {
	p, clock := newEvolvingPokedex(t, time.Second)
	p.Add(pokemonResponse("raichu", 1, 1, 1, 1)) // final form
	clock.advance(time.Hour)

	_, _, err := p.Evolve("raichu")
	if err == nil {
		t.Fatal("Evolve() error = nil for a pokemon that cannot evolve")
	}
	if !strings.Contains(err.Error(), "cannot evolve") {
		t.Errorf("error = %q, want a 'cannot evolve' message", err)
	}
}

func TestReadyToEvolveListsOnlyWhatIsDue(t *testing.T) {
	p, clock := newEvolvingPokedex(t, time.Minute)
	p.Add(pokemonResponse("charmander", 1, 1, 1, 1))
	p.Add(pokemonResponse("pikachu", 1, 1, 1, 1))
	p.Add(pokemonResponse("raichu", 1, 1, 1, 1)) // cannot evolve at all

	clock.advance(30 * time.Second)
	if got := len(p.ReadyToEvolve()); got != 0 {
		t.Errorf("ReadyToEvolve() = %d entries before the timer, want 0", got)
	}

	clock.advance(30 * time.Second)
	ready := p.ReadyToEvolve()

	// Sorted, so the order is stable: charmander before pikachu.
	if len(ready) != 2 || ready[0] != "charmander" || ready[1] != "pikachu" {
		t.Errorf("ReadyToEvolve() = %v, want [charmander pikachu]", ready)
	}
}
