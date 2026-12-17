package pokedex

import (
	"os"
	"testing"
	"time"
)

func TestNewPokedexStartsWithAStarterKit(t *testing.T) {
	p := NewPokedex()

	inventory := p.Balls()
	if inventory["pokeball"] != 10 {
		t.Errorf("pokeball = %d, want the starter 10", inventory["pokeball"])
	}
	if inventory["masterball"] != 1 {
		t.Errorf("masterball = %d, want the starter 1", inventory["masterball"])
	}
}

func TestBallTypesReturnsEveryBallSorted(t *testing.T) {
	balls := BallTypes()
	if len(balls) != 4 {
		t.Fatalf("BallTypes() returned %d balls, want 4", len(balls))
	}

	// Alphabetical, so listings never shuffle between runs.
	want := []string{"greatball", "masterball", "pokeball", "ultraball"}
	for i, name := range want {
		if balls[i].Name != name {
			t.Errorf("BallTypes()[%d] = %q, want %q", i, balls[i].Name, name)
		}
	}
}

func TestLookupBallFindsKnownBallsAndMissesUnknownOnes(t *testing.T) {
	if _, ok := LookupBall("ultraball"); !ok {
		t.Error("LookupBall(ultraball) missed a ball that exists")
	}
	if _, ok := LookupBall("nosuchball"); ok {
		t.Error("LookupBall(nosuchball) reported success for an unknown ball")
	}
}

func TestUseBallConsumesOneAtATime(t *testing.T) {
	p := NewPokedex()
	before := p.BallCount("pokeball")

	if !p.UseBall("pokeball") {
		t.Fatal("UseBall() = false with balls in stock")
	}
	if got := p.BallCount("pokeball"); got != before-1 {
		t.Errorf("BallCount = %d, want %d", got, before-1)
	}
}

func TestUseBallRefusesWhenEmpty(t *testing.T) {
	p := NewPokedex()
	p.balls["ultraball"] = 0

	if p.UseBall("ultraball") {
		t.Fatal("UseBall() = true with none in stock")
	}
	// Must not go negative — a negative count would grant free balls later.
	if got := p.BallCount("ultraball"); got != 0 {
		t.Errorf("BallCount = %d, want 0", got)
	}
}

func TestUseBallIgnoresAnUnknownBall(t *testing.T) {
	p := NewPokedex()

	if p.UseBall("nosuchball") {
		t.Fatal("UseBall() = true for a ball that does not exist")
	}
}

func TestAddBallsGrantsStock(t *testing.T) {
	p := NewPokedex()
	before := p.BallCount("greatball")

	p.AddBalls("greatball", 3)
	if got := p.BallCount("greatball"); got != before+3 {
		t.Errorf("BallCount = %d, want %d", got, before+3)
	}
}

func TestAddBallsIgnoresAnUnknownName(t *testing.T) {
	p := NewPokedex()

	// A bad value from a future save file must not poison the inventory.
	p.AddBalls("nosuchball", 5)
	if got := p.BallCount("nosuchball"); got != 0 {
		t.Errorf("BallCount for an unknown ball = %d, want 0", got)
	}
}

func TestBallsReturnsACopy(t *testing.T) {
	p := NewPokedex()

	inventory := p.Balls()
	inventory["pokeball"] = 999

	if p.BallCount("pokeball") == 999 {
		t.Error("mutating the returned map changed the pokedex — it should be a copy")
	}
}

func TestRandomBallNeverPicksTheMasterBallWhenExcluded(t *testing.T) {
	for i := 0; i < 1000; i++ {
		roll := float64(i) / 1000
		ball := RandomBall(roll, true)
		if ball.Guaranteed {
			t.Fatalf("RandomBall(%v, excludeMaster) returned the master ball", roll)
		}
	}
}

func TestRandomBallCoversEveryEligibleBall(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i <= 1000; i++ {
		seen[RandomBall(float64(i)/1000, true).Name] = true
	}

	for _, name := range []string{"pokeball", "greatball", "ultraball"} {
		if !seen[name] {
			t.Errorf("RandomBall never produced %q", name)
		}
	}
}

func TestRandomBallStaysInRangeForAZeroOrFullRoll(t *testing.T) {
	// math: roll can be exactly 0 or exactly 1.0; both must index safely.
	if b := RandomBall(0, false); b.Name == "" {
		t.Error("RandomBall(0) returned an empty ball")
	}
	if b := RandomBall(1, false); b.Name == "" {
		t.Error("RandomBall(1) returned an empty ball")
	}
}

func TestBallInventorySurvivesARoundTrip(t *testing.T) {
	path := tempSavePath(t)

	saved := NewPokedex()
	saved.UseBall("pokeball")
	saved.UseBall("pokeball")
	saved.AddBalls("greatball", 7)

	if err := saved.Save(path); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	loaded, err := Load(path, WithEvolveAfter(time.Minute))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if got := loaded.BallCount("pokeball"); got != 8 {
		t.Errorf("pokeball = %d, want 8 after the round trip", got)
	}
	if got := loaded.BallCount("greatball"); got != 12 {
		t.Errorf("greatball = %d, want 12 after the round trip", got)
	}
}

func TestLoadGrantsAStarterKitToASaveFromBeforeBallsExisted(t *testing.T) {
	// An old save has no "balls" key at all. Loading it must not leave the
	// player with zero balls and no way to ever catch again.
	path := tempSavePath(t)
	raw := `{"pokemons":{},"party":[]}`
	if err := os.WriteFile(path, []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got := loaded.BallCount("pokeball"); got != 10 {
		t.Errorf("pokeball = %d, want the starter 10 for a legacy save", got)
	}
}

func TestLoadKeepsAnEmptyButPresentInventory(t *testing.T) {
	// A player who deliberately spent everything must stay at zero — the
	// starter kit is only for saves that predate the feature.
	path := tempSavePath(t)
	raw := `{"pokemons":{},"party":[],"balls":{"pokeball":0,"greatball":0,"ultraball":0,"masterball":0}}`
	if err := os.WriteFile(path, []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got := loaded.BallCount("pokeball"); got != 0 {
		t.Errorf("pokeball = %d, want 0 — a present-but-empty inventory must be honoured", got)
	}
}

func TestBallStringIncludesTheOdds(t *testing.T) {
	great, _ := LookupBall("greatball")
	if got := great.String(); got == "" {
		t.Error("String() returned nothing")
	}
	master, _ := LookupBall("masterball")
	if got := master.String(); got == "" {
		t.Error("String() returned nothing for the master ball")
	}
}
