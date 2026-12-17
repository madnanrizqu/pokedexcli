package main

import "testing"

func TestCatchPokemonImpossibleForAbsurdBaseExperience(t *testing.T) {
	// difficulty = 1 - baseExp/345 is hugely negative, so difficulty + luck
	// can never clear 1 no matter what the dice say.
	for i := 0; i < 1000; i++ {
		if catchPokemon(100_000) {
			t.Fatal("catchPokemon(100000) = true, want false")
		}
	}
}

func TestCatchPokemonAlmostAlwaysSucceedsForZeroBaseExperience(t *testing.T) {
	// difficulty = 1.0, so any luck > 0 wins. rand.Float64() returns [0,1),
	// which is 0 only with probability ~0 — so a 1000-run streak is a solid
	// signal, not a flaky test.
	misses := 0
	for i := 0; i < 1000; i++ {
		if !catchPokemon(0) {
			misses++
		}
	}
	if misses > 10 {
		t.Errorf("missed %d/1000 catches at base experience 0, want almost none", misses)
	}
}

func TestCatchPokemonIsProbabilistic(t *testing.T) {
	// A middling base experience must sometimes succeed and sometimes fail,
	// otherwise the "random" in the catch is fake.
	succeeded := 0
	const runs = 2000
	for i := 0; i < runs; i++ {
		if catchPokemon(172) { // roughly the midpoint of the curve
			succeeded++
		}
	}
	if succeeded == 0 || succeeded == runs {
		t.Errorf("succeeded %d/%d times, want a mix of both outcomes", succeeded, runs)
	}
}
