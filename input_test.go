package main

import "testing"

func TestCommandHistoryNavigation(t *testing.T) {
	var h commandHistory
	h.add("map")
	h.add("explore forest")

	// Start on a fresh line (pos == len(items)).
	h.reset()

	// Up twice walks back through both entries.
	got, ok := h.up("")
	if !ok || got != "explore forest" {
		t.Fatalf("first up: got %q, ok=%v", got, ok)
	}
	got, ok = h.up(got)
	if !ok || got != "map" {
		t.Fatalf("second up: got %q, ok=%v", got, ok)
	}

	// A third up has nowhere to go.
	if _, ok := h.up(got); ok {
		t.Fatal("up past the oldest entry should report no movement")
	}

	// Down walks forward, then lands on the draft.
	got, ok = h.down()
	if !ok || got != "explore forest" {
		t.Fatalf("first down: got %q, ok=%v", got, ok)
	}
	got, ok = h.down()
	if !ok || got != "" {
		t.Fatalf("second down: got %q, ok=%v", got, ok)
	}
	if _, ok = h.down(); ok {
		t.Fatal("down past the newest entry should report no movement")
	}
}

func TestCommandHistoryKeepsDraft(t *testing.T) {
	var h commandHistory
	h.add("map")

	// Type a half-finished line, then browse history.
	got, ok := h.up("exp")
	if !ok || got != "map" {
		t.Fatalf("up: got %q, ok=%v", got, ok)
	}
	// Coming back down restores what was being typed, not a blank line.
	got, ok = h.down()
	if !ok || got != "exp" {
		t.Fatalf("down should restore the draft, got %q", got)
	}
}

func TestCommandHistorySkipsDuplicates(t *testing.T) {
	var h commandHistory
	h.add("map")
	h.add("map") // consecutive duplicate
	h.add("")    // empty line
	h.add("help")

	if len(h.items) != 2 {
		t.Fatalf("expected 2 entries, got %d: %v", len(h.items), h.items)
	}
}

func TestCommandHistoryResetBetweenLines(t *testing.T) {
	var h commandHistory
	h.add("map")
	h.add("help")

	// A new input line starts at the newest position again.
	h.reset()
	if h.pos != len(h.items) {
		t.Fatalf("expected pos %d after reset, got %d", len(h.items), h.pos)
	}
	if _, ok := h.down(); ok {
		t.Fatal("down on a fresh line should do nothing")
	}
}
