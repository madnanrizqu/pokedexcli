package pokedex

import "testing"

func caughtPokemon(name string) *Pokedex {
	p := NewPokedex()
	p.Add(pokemonResponse(name, 35, 55, 40, 90))
	return p
}

func TestNewlyCaughtPokemonStartsAtTheDefaultLevel(t *testing.T) {
	p := caughtPokemon("pikachu")

	got, ok := p.Get("pikachu")
	if !ok {
		t.Fatal("Get() could not find the pokemon that was just added")
	}
	if got.Level != defaultLevel {
		t.Errorf("Level = %d, want %d", got.Level, defaultLevel)
	}
	if got.XP != 0 {
		t.Errorf("XP = %d, want 0 for a fresh catch", got.XP)
	}
}

func TestXPToNextLevelGrowsWithLevel(t *testing.T) {
	mon := Pokemon{Level: 5}
	if got := mon.XPToNextLevel(); got != 5*100 {
		t.Errorf("XPToNextLevel() = %d, want %d", got, 5*100)
	}

	mon.Level = 10
	if got := mon.XPToNextLevel(); got != 10*100 {
		t.Errorf("XPToNextLevel() = %d, want %d — higher levels should cost more", got, 10*100)
	}
}

func TestGainXPBelowTheThresholdDoesNotLevel(t *testing.T) {
	mon := Pokemon{Level: 5, Stats: map[string]int{"hp": 35}}

	if levels := mon.GainXP(99); levels != 0 {
		t.Errorf("GainXP(99) gained %d levels, want 0", levels)
	}
	if mon.Level != 5 {
		t.Errorf("Level = %d, want 5", mon.Level)
	}
	if mon.XP != 99 {
		t.Errorf("XP = %d, want 99 to carry over", mon.XP)
	}
}

func TestGainXPExactlyAtTheThresholdLevelsUp(t *testing.T) {
	mon := Pokemon{Level: 5, Stats: map[string]int{"hp": 35}}

	if levels := mon.GainXP(500); levels != 1 {
		t.Fatalf("GainXP(500) gained %d levels, want 1", levels)
	}
	if mon.Level != 6 {
		t.Errorf("Level = %d, want 6", mon.Level)
	}
	if mon.XP != 0 {
		t.Errorf("XP = %d, want 0 after spending it all", mon.XP)
	}
}

func TestGainXPLeveledUpStatsGrow(t *testing.T) {
	mon := Pokemon{Level: 5, Stats: map[string]int{"hp": 35, "attack": 55}}

	mon.GainXP(500)

	if got := mon.Stats["hp"]; got != 35+statGainPerLvl {
		t.Errorf("hp = %d, want %d after a level-up", got, 35+statGainPerLvl)
	}
	if got := mon.Stats["attack"]; got != 55+statGainPerLvl {
		t.Errorf("attack = %d, want %d after a level-up", got, 55+statGainPerLvl)
	}
}

func TestGainXPFromALargeRewardSkipsMultipleLevels(t *testing.T) {
	// Level 5 needs 500 XP, level 6 needs 600: 1200 buys two levels with
	// 100 left over, proving leftover XP carries forward.
	mon := Pokemon{Level: 5, Stats: map[string]int{"hp": 35}}

	if levels := mon.GainXP(1200); levels != 2 {
		t.Fatalf("GainXP(1200) gained %d levels, want 2", levels)
	}
	if mon.Level != 7 {
		t.Errorf("Level = %d, want 7", mon.Level)
	}
	if mon.XP != 100 {
		t.Errorf("XP = %d, want 100 carried over", mon.XP)
	}
}

func TestAwardXPWritesBackIntoThePokedex(t *testing.T) {
	p := caughtPokemon("pikachu")

	mon, levels, err := p.AwardXP("pikachu", 500)
	if err != nil {
		t.Fatalf("AwardXP() error = %v", err)
	}
	if levels != 1 || mon.Level != 6 {
		t.Errorf("AwardXP() = level %d (%d levels up), want 6 (1)", mon.Level, levels)
	}

	// The critical bit: the map entry must be updated, not just the return
	// value. Map values are not addressable, so this needs an explicit write.
	stored, _ := p.Get("pikachu")
	if stored.Level != 6 {
		t.Errorf("stored Level = %d, want 6 — the update was not written back", stored.Level)
	}
}

func TestAwardXPErrorsForAnUnknownPokemon(t *testing.T) {
	p := NewPokedex()

	if _, _, err := p.AwardXP("mewtwo", 100); err == nil {
		t.Fatal("AwardXP() error = nil for a pokemon never caught")
	}
}

func TestPartySeesLevelUpsFromThePokedex(t *testing.T) {
	p := caughtPokemon("pikachu")
	p.AddToParty("pikachu")

	p.AwardXP("pikachu", 500)

	members := p.Party()
	if members[0].Level != 6 {
		t.Errorf("party member Level = %d, want 6 — party must see the level-up", members[0].Level)
	}
}
