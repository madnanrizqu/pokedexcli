package pokedex

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func tempSavePath(t *testing.T) string {
	t.Helper()
	return filepath.Join(t.TempDir(), "pokedex.json")
}

func TestSaveThenLoadRoundTripsThePokedex(t *testing.T) {
	path := tempSavePath(t)

	saved := NewPokedex(WithEvolveAfter(42 * time.Second))
	saved.Add(pokemonResponse("machop", 70, 80, 50, 35))
	saved.AddToParty("machop")
	saved.AwardXP("machop", 500) // level 6

	if err := saved.Save(path); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	loaded, err := Load(path, WithEvolveAfter(42*time.Second))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	mon, ok := loaded.Get("machop")
	if !ok {
		t.Fatal("the saved pokemon did not survive the round trip")
	}
	if mon.Level != 6 {
		t.Errorf("Level = %d, want 6", mon.Level)
	}
	// 80 base, +5 from the level-up that AwardXP(500) triggered.
	if mon.Stats["attack"] != 85 {
		t.Errorf("Stats[attack] = %d, want 85 (80 base + 5 for the level-up)", mon.Stats["attack"])
	}
	// The fixture always tags its types as electric.
	if len(mon.Types) != 1 || mon.Types[0] != "electric" {
		t.Errorf("Types = %v, want [electric]", mon.Types)
	}
}

func TestSaveThenLoadKeepsTheParty(t *testing.T) {
	path := tempSavePath(t)

	saved := NewPokedex()
	saved.Add(pokemonResponse("machop", 1, 1, 1, 1))
	saved.Add(pokemonResponse("zubat", 1, 1, 1, 1))
	saved.AddToParty("machop")
	saved.AddToParty("zubat")
	saved.RemoveFromParty("machop")

	if err := saved.Save(path); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	members := loaded.Party()
	if len(members) != 1 || members[0].Name != "zubat" {
		t.Fatalf("Party() = %v, want just zubat", members)
	}
}

func TestLoadReturnsAFreshPokedexWhenNoFileExists(t *testing.T) {
	loaded, err := Load(filepath.Join(t.TempDir(), "nothing-here.json"))
	if err != nil {
		t.Fatalf("Load() on a missing file error = %v, want nil — this is a first-time player", err)
	}
	if got := len(loaded.GetAll()); got != 0 {
		t.Errorf("GetAll() = %d entries, want 0", got)
	}
}

func TestLoadRejectsACorruptSave(t *testing.T) {
	path := tempSavePath(t)
	if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := Load(path); err == nil {
		t.Fatal("Load() error = nil for a corrupt file")
	}
}

func TestLoadDoesNotOverwriteTheEvolutionClock(t *testing.T) {
	// Options are applied before the data is restored, so a save file must
	// not be able to reset the delay the caller configured.
	path := tempSavePath(t)

	saved := NewPokedex(WithEvolveAfter(time.Second))
	saved.Add(pokemonResponse("charmander", 1, 1, 1, 1))
	if err := saved.Save(path); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	loaded, err := Load(path, WithEvolveAfter(99*time.Hour))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if loaded.evolveAfter != 99*time.Hour {
		t.Errorf("evolveAfter = %v, want the caller's 99h, not the saved value", loaded.evolveAfter)
	}
}

func TestSaveWritesAtomicallyAndLeavesNoTempFile(t *testing.T) {
	path := tempSavePath(t)

	saved := NewPokedex()
	saved.Add(pokemonResponse("pikachu", 1, 1, 1, 1))
	if err := saved.Save(path); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		names := []string{}
		for _, e := range entries {
			names = append(names, e.Name())
		}
		t.Errorf("directory holds %v, want only the save file (no leftover .tmp)", names)
	}
}

func TestSaveCreatesMissingParentDirectories(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a", "b", "c", "pokedex.json")

	saved := NewPokedex()
	if err := saved.Save(path); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("save file was not created: %v", err)
	}
}

func TestSaveErrorsWithoutAPath(t *testing.T) {
	saved := NewPokedex()
	if err := saved.Save(""); err == nil {
		t.Fatal("Save(\"\") error = nil, want an error")
	}
}

func TestMarshalJSONDoesNotExposeInternalOnlyFields(t *testing.T) {
	// The clock and delay are runtime config, not user data — persisting
	// them would let an old save file override the caller's settings.
	p := NewPokedex(WithEvolveAfter(7 * time.Hour))

	data, err := json.Marshal(p)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}

	text := string(data)
	if strings.Contains(text, "evolveAfter") {
		t.Errorf("save data leaks evolveAfter: %s", text)
	}
	if strings.Contains(text, "now") {
		t.Errorf("save data leaks the clock: %s", text)
	}
}

func TestMarshalJSONIsNotEmpty(t *testing.T) {
	// Regression guard: Pokedex keeps its fields unexported, and encoding/json
	// skips unexported fields, so without a custom marshaller this writes {}.
	p := NewPokedex()
	p.Add(pokemonResponse("pikachu", 1, 1, 1, 1))

	data, err := json.Marshal(p)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	if string(data) == "{}" {
		t.Fatal("marshalled to {} — the custom marshaller is not being used")
	}
	if !strings.Contains(string(data), "pikachu") {
		t.Errorf("save data is missing the pokemon: %s", data)
	}
}

func TestLoadKeepsAStalePartySlotFromCrashingTheGame(t *testing.T) {
	// A hand-edited or older save may name a party member that is not in the
	// pokedex. Party() skips it rather than panicking.
	path := tempSavePath(t)
	raw := `{"pokemons":{},"party":["ghost"]}`
	if err := os.WriteFile(path, []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got := len(loaded.Party()); got != 0 {
		t.Errorf("Party() = %d members, want 0 (the stale slot should be skipped)", got)
	}
}

func TestUnmarshalJSONRejectsATypeMismatch(t *testing.T) {
	// Well-formed JSON, wrong shape: pokemons should be an object.
	p := NewPokedex()
	if err := json.Unmarshal([]byte(`{"pokemons": "not-a-map"}`), p); err == nil {
		t.Fatal("UnmarshalJSON() error = nil for a type mismatch")
	}
}

func TestLoadTreatsAnEmptyObjectAsAFreshPokedex(t *testing.T) {
	// `{}` decodes to a nil map; leaving it nil would panic on the first
	// catch, so it must be replaced with an initialised one.
	path := tempSavePath(t)
	if err := os.WriteFile(path, []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	// Must not panic, and must be able to accept a catch.
	loaded.Add(pokemonResponse("pikachu", 1, 1, 1, 1))
	if _, ok := loaded.Get("pikachu"); !ok {
		t.Error("a pokedex loaded from {} could not accept a pokemon")
	}
}

func TestLoadReportsAReadErrorThatIsNotJustAMissingFile(t *testing.T) {
	// Pointing at a directory is a real I/O failure, not "no save yet", so
	// it must not be silently treated as a fresh start.
	if _, err := Load(t.TempDir()); err == nil {
		t.Fatal("Load() on a directory error = nil, want a read error")
	}
}
