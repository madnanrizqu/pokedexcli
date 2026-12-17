package pokedex

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// savedPokedex is the on-disk shape. It exists because Pokedex keeps its
// fields unexported (so callers can't reach in and corrupt them), and json
// silently skips unexported fields — marshalling Pokedex directly would write
// an empty object. This struct is the deliberate, versioned boundary between
// internal state and the file format.
//
// Note what is *not* here: evolveAfter and now. Those are runtime
// configuration, not user data, so they must not be persisted.
type savedPokedex struct {
	Pokemons map[string]Pokemon `json:"pokemons"`
	Party    []string           `json:"party"`
	Balls    map[string]int     `json:"balls"`
}

// MarshalJSON exposes Pokedex as the savedPokedex shape.
func (p Pokedex) MarshalJSON() ([]byte, error) {
	return json.Marshal(savedPokedex{
		Pokemons: p.pokemons,
		Party:    p.party,
		Balls:    p.balls,
	})
}

// UnmarshalJSON restores into an existing Pokedex. It only replaces the data
// fields, leaving evolveAfter and now — set by Options at construction —
// untouched. That is why it reads into a temporary struct instead of
// unmarshalling over the receiver.
func (p *Pokedex) UnmarshalJSON(data []byte) error {
	var saved savedPokedex
	if err := json.Unmarshal(data, &saved); err != nil {
		return err
	}

	p.pokemons = saved.Pokemons
	if p.pokemons == nil {
		p.pokemons = map[string]Pokemon{}
	}
	p.party = saved.Party

	// A nil inventory means either a brand-new save or one written before
	// balls existed. Grant the starter kit in both cases: a player who loads
	// an older save must not be left with no way to catch anything.
	p.balls = saved.Balls
	if p.balls == nil {
		p.balls = starterKit()
	}
	return nil
}

// Save writes the pokedex to path atomically: it writes a temporary file
// first, then renames it over the destination. A crash halfway through can
// therefore never leave a truncated file behind — rename is atomic on POSIX.
func (p *Pokedex) Save(path string) error {
	if path == "" {
		return errors.New("pokedex: no save path configured")
	}

	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal pokedex: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create save directory: %w", err)
	}

	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return fmt.Errorf("write save file: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		return fmt.Errorf("replace save file: %w", err)
	}
	return nil
}

// Load restores a pokedex from path. A missing file is not an error — it
// means a first-time player, so a fresh pokedex is returned. Options are
// applied first so the restored data lands on top of the configured clock
// and evolution delay.
func Load(path string, opts ...Option) (*Pokedex, error) {
	p := NewPokedex(opts...)

	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return p, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read save file: %w", err)
	}

	if err := json.Unmarshal(data, p); err != nil {
		return nil, fmt.Errorf("parse save file: %w", err)
	}
	return p, nil
}
