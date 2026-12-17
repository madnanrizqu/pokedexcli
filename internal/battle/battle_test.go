package battle

import (
	"bytes"
	"math/rand"
	"strings"
	"testing"
)

// fighter is a convenient fixture with sensible, readable stats.
func fighter(name string, hp, atk, def, spd int) Fighter {
	return Fighter{Name: name, MaxHP: hp, HP: hp, Attack: atk, Defense: def, Speed: spd}
}

func TestNewFighterDerivesHPFromStats(t *testing.T) {
	f := NewFighter("pikachu", map[string]int{"hp": 35, "attack": 55, "defense": 40, "speed": 90})

	if f.MaxHP != 35*2+60 {
		t.Errorf("MaxHP = %d, want %d", f.MaxHP, 35*2+60)
	}
	if f.HP != f.MaxHP {
		t.Errorf("HP = %d, want a fresh fighter at full health %d", f.HP, f.MaxHP)
	}
	if f.Name != "pikachu" {
		t.Errorf("Name = %q, want %q", f.Name, "pikachu")
	}
}

func TestNewFighterHandlesMissingStats(t *testing.T) {
	// The API might omit a stat; NewFighter must not panic and must still be
	// usable (defense 0 is clamped inside Damage).
	f := NewFighter("mew", map[string]int{})

	if f.MaxHP != 60 {
		t.Errorf("MaxHP = %d, want the base 60", f.MaxHP)
	}
	if f.Fainted() {
		t.Error("a fighter built from no stats should not start fainted")
	}
}

func TestDamageIsAtLeastOne(t *testing.T) {
	// Even a 0-attack pokemon against a wall must still make progress, or a
	// battle could never end.
	rng := rand.New(rand.NewSource(1))
	attacker := fighter("weak", 10, 0, 1, 1)
	defender := fighter("wall", 10, 1, 10_000, 1)

	for i := 0; i < 100; i++ {
		if got := Damage(attacker, defender, rng); got < 1 {
			t.Fatalf("Damage() = %d, want at least 1", got)
		}
	}
}

func TestDamageClampsADivisionByZeroDefense(t *testing.T) {
	// A defender with no defense stat must not produce a division by zero
	// (which in Go would be +Inf, then an implementation-defined int cast).
	rng := rand.New(rand.NewSource(1))
	attacker := fighter("a", 10, 50, 50, 50)
	wall := fighter("wall", 10, 50, 0, 50)

	if got := Damage(attacker, wall, rng); got < 1 {
		t.Errorf("Damage() = %d, want at least 1 against 0 defense", got)
	}
}

func TestFightHitsTheTurnLimitInsteadOfLoopingForever(t *testing.T) {
	// Two unkillable walls: damage is real but dwarfed by HP, so the fight
	// must end with an error rather than hang.
	var log bytes.Buffer
	a := Fighter{Name: "a", MaxHP: 5_000_000, HP: 5_000_000, Attack: 1, Defense: 1, Speed: 1}
	b := Fighter{Name: "b", MaxHP: 5_000_000, HP: 5_000_000, Attack: 1, Defense: 1, Speed: 1}

	if _, err := Fight(a, b, rand.New(rand.NewSource(1)), &log); err != ErrTooManyTurns {
		t.Errorf("Fight() error = %v, want %v", err, ErrTooManyTurns)
	}
}

func TestDamageIsDeterministicForAGivenSeed(t *testing.T) {
	attacker := fighter("a", 100, 60, 50, 50)
	defender := fighter("b", 100, 50, 50, 50)

	run := func() int {
		rng := rand.New(rand.NewSource(42))
		total := 0
		for i := 0; i < 10; i++ {
			total += Damage(attacker, defender, rng)
		}
		return total
	}

	if run() != run() {
		t.Error("same seed should produce the same damage rolls")
	}
}

func TestDamageScalesWithAttack(t *testing.T) {
	// Fix the seed so variance and crits cancel out across both rolls, then
	// confirm a stronger attacker deals more.
	strong := Damage(fighter("strong", 100, 120, 50, 50), fighter("b", 100, 50, 50, 50), rand.New(rand.NewSource(7)))
	weak := Damage(fighter("weak", 100, 30, 50, 50), fighter("b", 100, 50, 50, 50), rand.New(rand.NewSource(7)))

	if strong <= weak {
		t.Errorf("stronger attacker dealt %d, weaker dealt %d; expected more", strong, weak)
	}
}

func TestFightReturnsWinnerAndDefeatsTheLoser(t *testing.T) {
	var log bytes.Buffer
	// Equal stats -> the tie-break decides who moves first, but either way one
	// side must end up at 0 HP.
	a := fighter("a", 50, 100, 10, 50)
	b := fighter("b", 50, 100, 10, 50)

	winner, err := Fight(a, b, rand.New(rand.NewSource(3)), &log)
	if err != nil {
		t.Fatalf("Fight() error = %v", err)
	}
	if winner.Name != "a" && winner.Name != "b" {
		t.Fatalf("winner = %q, want one of the two fighters", winner.Name)
	}
	if !strings.Contains(log.String(), "wins the battle") {
		t.Errorf("log never announced a winner:\n%s", log.String())
	}
}

func TestFightFasterFighterMovesFirst(t *testing.T) {
	var log bytes.Buffer
	// Both are equally strong, so initiative alone decides the first blow.
	// HP is sized to finish well inside maxTurns.
	slow := fighter("slow", 200, 50, 50, 1)
	fast := fighter("fast", 200, 50, 50, 999)

	if _, err := Fight(slow, fast, rand.New(rand.NewSource(1)), &log); err != nil {
		t.Fatalf("Fight() error = %v", err)
	}

	firstHit := strings.Index(log.String(), " hits ")
	if firstHit == -1 {
		t.Fatalf("no hits recorded:\n%s", log.String())
	}
	// The log opens with "A battle begins: slow (HP 200) vs fast (HP 200)",
	// so the name immediately before " hits " is whoever struck first.
	if attacker := log.String()[:firstHit]; !strings.HasSuffix(attacker, "fast") {
		t.Errorf("expected the faster fighter to strike first, log was:\n%s", log.String())
	}
}

func TestFightDoesNotMutateTheCallersFighters(t *testing.T) {
	var log bytes.Buffer
	a := fighter("a", 50, 100, 10, 50)
	b := fighter("b", 50, 100, 10, 50)

	if _, err := Fight(a, b, rand.New(rand.NewSource(1)), &log); err != nil {
		t.Fatalf("Fight() error = %v", err)
	}

	// Go passes structs by value, so these must be untouched. That's the
	// contract letting a trainer reuse a pokemon after a battle.
	if a.HP != 50 || b.HP != 50 {
		t.Errorf("callers' fighters were modified: a.HP=%d b.HP=%d", a.HP, b.HP)
	}
}

func TestFightRejectsAnAlreadyFaintedFighter(t *testing.T) {
	var log bytes.Buffer
	dead := fighter("dead", 0, 10, 10, 10)
	alive := fighter("alive", 50, 10, 10, 10)

	if _, err := Fight(dead, alive, rand.New(rand.NewSource(1)), &log); err != ErrAlreadyFainted {
		t.Errorf("Fight() error = %v, want %v", err, ErrAlreadyFainted)
	}
}

func TestFightIsReproducibleWithTheSameSeed(t *testing.T) {
	run := func() string {
		var log bytes.Buffer
		a := fighter("a", 80, 55, 45, 60)
		b := fighter("b", 80, 55, 45, 50)
		if _, err := Fight(a, b, rand.New(rand.NewSource(99)), &log); err != nil {
			t.Fatalf("Fight() error = %v", err)
		}
		return log.String()
	}

	if run() != run() {
		t.Error("the same seed should replay the identical battle")
	}
}
