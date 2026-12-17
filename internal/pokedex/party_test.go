package pokedex

import (
	"errors"
	"testing"
)

func TestPartyStartsEmpty(t *testing.T) {
	p := NewPokedex()

	if got := len(p.Party()); got != 0 {
		t.Errorf("Party() has %d members, want 0", got)
	}
}

func TestAddToPartyRequiresACaughtPokemon(t *testing.T) {
	p := NewPokedex()

	if err := p.AddToParty("pikachu"); err == nil {
		t.Fatal("AddToParty() error = nil for a pokemon never caught")
	}
}

func TestAddToPartyThenReadItBack(t *testing.T) {
	p := NewPokedex()
	p.Add(pokemonResponse("pikachu", 35, 55, 40, 90))

	if err := p.AddToParty("pikachu"); err != nil {
		t.Fatalf("AddToParty() error = %v", err)
	}

	members := p.Party()
	if len(members) != 1 {
		t.Fatalf("Party() has %d members, want 1", len(members))
	}
	if members[0].Name != "pikachu" {
		t.Errorf("member = %q, want pikachu", members[0].Name)
	}
	if !p.InParty("pikachu") {
		t.Error("InParty() = false for a pokemon that was just added")
	}
}

func TestAddToPartyIsIdempotent(t *testing.T) {
	p := NewPokedex()
	p.Add(pokemonResponse("pikachu", 35, 55, 40, 90))

	if err := p.AddToParty("pikachu"); err != nil {
		t.Fatalf("first AddToParty() error = %v", err)
	}
	if err := p.AddToParty("pikachu"); err != nil {
		t.Fatalf("second AddToParty() error = %v, want a no-op", err)
	}

	if got := len(p.Party()); got != 1 {
		t.Errorf("Party() has %d members after a duplicate add, want 1", got)
	}
}

func TestAddToPartyEnforcesTheSixPokemonLimit(t *testing.T) {
	p := NewPokedex()
	names := []string{"a", "b", "c", "d", "e", "f", "g"}
	for _, name := range names {
		p.Add(pokemonResponse(name, 1, 1, 1, 1))
	}

	for _, name := range names[:PartySize] {
		if err := p.AddToParty(name); err != nil {
			t.Fatalf("AddToParty(%q) error = %v, want it to fit", name, err)
		}
	}

	err := p.AddToParty(names[PartySize])
	if !errors.Is(err, ErrPartyFull) {
		t.Fatalf("AddToParty(7th) error = %v, want %v", err, ErrPartyFull)
	}
	if got := len(p.Party()); got != PartySize {
		t.Errorf("Party() has %d members, want %d", got, PartySize)
	}
}

func TestRemoveFromPartyKeepsThePokemonCaught(t *testing.T) {
	p := NewPokedex()
	p.Add(pokemonResponse("pikachu", 35, 55, 40, 90))
	p.AddToParty("pikachu")

	if err := p.RemoveFromParty("pikachu"); err != nil {
		t.Fatalf("RemoveFromParty() error = %v", err)
	}

	if got := len(p.Party()); got != 0 {
		t.Errorf("Party() has %d members, want 0", got)
	}
	// Leaving the party must not release the pokemon.
	if _, ok := p.Get("pikachu"); !ok {
		t.Error("removing from the party should not remove it from the pokedex")
	}
}

func TestRemoveFromPartyErrorsWhenNotAMember(t *testing.T) {
	p := NewPokedex()

	if err := p.RemoveFromParty("pikachu"); !errors.Is(err, ErrNotInParty) {
		t.Errorf("RemoveFromParty() error = %v, want %v", err, ErrNotInParty)
	}
}

func TestPartyKeepsSlotOrder(t *testing.T) {
	p := NewPokedex()
	p.Add(pokemonResponse("charmander", 1, 1, 1, 1))
	p.Add(pokemonResponse("bulbasaur", 1, 1, 1, 1))
	p.AddToParty("charmander")
	p.AddToParty("bulbasaur")

	members := p.Party()
	if members[0].Name != "charmander" || members[1].Name != "bulbasaur" {
		t.Errorf("Party() order = [%s %s], want [charmander bulbasaur]",
			members[0].Name, members[1].Name)
	}
}
