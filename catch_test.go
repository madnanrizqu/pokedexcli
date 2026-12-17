package main

import (
	"math/rand"
	"testing"

	"github.com/madnanrizqu/pokedexcli/internal/pokedex"
)

// seededRng returns a generator pinned to a fixed seed so a test that asserts
// on randomness can never flake.
func seededRng() *rand.Rand {
	return rand.New(rand.NewSource(42))
}

func ball(t *testing.T, name string) pokedex.Ball {
	t.Helper()
	b, ok := pokedex.LookupBall(name)
	if !ok {
		t.Fatalf("no ball named %q", name)
	}
	return b
}

func TestCatchPokemonImpossibleForAbsurdBaseExperience(t *testing.T) {
	// difficulty = 1 - baseExp/345 is hugely negative, so even a 2x ball
	// cannot clear the threshold no matter what the dice say.
	pokeball := ball(t, "pokeball")
	ultraball := ball(t, "ultraball")

	for i := 0; i < 1000; i++ {
		if catchPokemon(100_000, pokeball, seededRng()) {
			t.Fatal("catchPokemon(pokeball) = true, want false")
		}
		if catchPokemon(100_000, ultraball, seededRng()) {
			t.Fatal("catchPokemon(ultraball) = true, want false")
		}
	}
}

func TestCatchPokemonAlmostAlwaysSucceedsForZeroBaseExperience(t *testing.T) {
	// difficulty = 1.0, so any luck > 0 wins. rand.Float64() returns [0,1),
	// which is 0 only with probability ~0 — so a 1000-run streak is a solid
	// signal, not a flaky test.
	misses := 0
	for i := 0; i < 1000; i++ {
		if !catchPokemon(0, ball(t, "pokeball"), seededRng()) {
			misses++
		}
	}
	if misses > 10 {
		t.Errorf("missed %d/1000 catches at base experience 0, want almost none", misses)
	}
}

func TestCatchPokemonIsProbabilistic(t *testing.T) {
	// A middling base experience must sometimes succeed and sometimes fail,
	// otherwise the "random" in the catch is fake. A different seed per run
	// samples many points of the stream instead of repeating one sequence.
	succeeded := 0
	const runs = 2000
	for i := 0; i < runs; i++ {
		if catchPokemon(172, ball(t, "pokeball"), rand.New(rand.NewSource(int64(i)))) {
			succeeded++
		}
	}
	if succeeded == 0 || succeeded == runs {
		t.Errorf("succeeded %d/%d times, want a mix of both outcomes", succeeded, runs)
	}
}

func TestABetterBallRaisesTheCatchRate(t *testing.T) {
	// Same base experience, same seeds: only the ball differs, so the
	// better ball must win at least as often — and here, strictly more.
	const baseExp = 172
	const runs = 2000

	count := func(name string) int {
		caught := 0
		for i := 0; i < runs; i++ {
			if catchPokemon(baseExp, ball(t, name), rand.New(rand.NewSource(int64(i)))) {
				caught++
			}
		}
		return caught
	}

	pokeball := count("pokeball")
	greatball := count("greatball")
	ultraball := count("ultraball")

	if !(pokeball < greatball && greatball < ultraball) {
		t.Errorf("catch rates not monotonic: pokeball=%d greatball=%d ultraball=%d",
			pokeball, greatball, ultraball)
	}
}

func TestMasterBallAlwaysCatches(t *testing.T) {
	master := ball(t, "masterball")
	for i := 0; i < 1000; i++ {
		if !catchPokemon(100_000, master, seededRng()) {
			t.Fatal("the master ball must never fail")
		}
	}
}

func TestCatchPokemonIsReproducibleForAGivenSeed(t *testing.T) {
	target := ball(t, "greatball")
	run := func() []bool {
		rng := rand.New(rand.NewSource(7))
		out := make([]bool, 50)
		for i := range out {
			out[i] = catchPokemon(172, target, rng)
		}
		return out
	}

	a, b := run(), run()
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("roll %d differed between identical seeds: %v vs %v", i, a[i], b[i])
		}
	}
}
