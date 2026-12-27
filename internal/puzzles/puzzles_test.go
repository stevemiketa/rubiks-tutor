package puzzles_test

import (
	"errors"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/stevemiketa/rubiks-tutor/internal/engine"
	"github.com/stevemiketa/rubiks-tutor/internal/puzzles"
)

func TestLookupFindsEachPuzzleByItsID(t *testing.T) {
	for _, id := range []string{"3x3", "2x2", "4x4"} {
		p, ok := puzzles.Lookup(id)
		if !ok {
			t.Fatalf("Lookup(%q) found no Puzzle", id)
		}
		if p.ID() != id {
			t.Errorf("Lookup(%q) gave the Puzzle with id %q", id, p.ID())
		}
	}
}

func TestIDsListsEveryRegisteredPuzzle(t *testing.T) {
	if got, want := puzzles.IDs(), []string{"3x3", "2x2", "4x4"}; !slices.Equal(got, want) {
		t.Errorf("IDs() = %q, want %q", got, want)
	}
}

func TestLookupReadsNoIDAsThe3x3(t *testing.T) {
	// A solve request or Snapshot with no type is a 3x3 (ADR 0005).
	p, ok := puzzles.Lookup("")
	if !ok || p.ID() != "3x3" {
		t.Errorf("Lookup(\"\") = %q, %v; want the 3x3", p.ID(), ok)
	}
}

func TestTheDefaultIsThe3x3(t *testing.T) {
	if got := puzzles.Default().ID(); got != "3x3" {
		t.Errorf("Default() is %q, want the 3x3", got)
	}
}

func TestLookupRejectsAnUnknownID(t *testing.T) {
	// The ids replaced the older spellings, which name no Puzzle now.
	for _, id := range []string{"no-such-puzzle", "pyraminx", "cube", "pocket", "3X3", " 3x3"} {
		if _, ok := puzzles.Lookup(id); ok {
			t.Errorf("Lookup(%q) found a Puzzle, want none", id)
		}
	}
}

func TestEachPuzzleParsesOnlyItsOwnMoveNames(t *testing.T) {
	for _, tc := range []struct {
		id, notation string
		ok           bool
	}{
		{"3x3", "R U' F2 M E' S2 x y' z2", true},
		{"2x2", "R U' F2 L D' B2 x y' z2", true},
		// A 2x2 has no middle Layer.
		{"2x2", "R M", false},
		{"2x2", "E'", false},
		{"2x2", "S2", false},
		{"4x4", "R 2R' Rw2 3Rw L 2L Lw 3Lw' M E2 S' x y' z2", true},
		// The 4x4 has no lowercase Turns, and no Layer deeper than three
		// slabs (ADR 0007).
		{"4x4", "r", false},
		{"4x4", "R 4Rw", false},
		{"4x4", "3R", false},
		{"4x4", "2Rw", false},
		// A 3x3 has no Wide Turns, and no Inner slabs.
		{"3x3", "Rw", false},
		{"3x3", "2R", false},
	} {
		p, _ := puzzles.Lookup(tc.id)
		_, err := p.ParseMoves(tc.notation)
		if perr := (*engine.ParseError)(nil); tc.ok != (err == nil) || (err != nil && !errors.As(err, &perr)) {
			t.Errorf("the %s parsing %q: error %v, want ok=%v", tc.id, tc.notation, err, tc.ok)
		}
	}
}

func TestEachPuzzlesMethodSolvesWhatItsMovesReach(t *testing.T) {
	r := rand.New(rand.NewPCG(2026, 56))
	for _, id := range puzzles.IDs() {
		p, _ := puzzles.Lookup(id)
		moves := p.Moves()
		for range 100 {
			reached := make([]engine.Move, 30)
			for i := range reached {
				reached[i] = moves[r.IntN(len(moves))]
			}
			start := p.Solved().Apply(reached...)

			s := p.Method.Solve(start)

			end := start
			for _, st := range s.Stages {
				for _, m := range st.Moves {
					end = end.Apply(m.Move)
				}
			}
			if !end.IsSolved() {
				t.Fatalf("the %s's Solution for %q left it unsolved: %v", id, engine.FormatMoves(reached), end)
			}
			if s.Solved != start.IsSolved() {
				t.Errorf("the %s's Solution for %q says solved=%v", id, engine.FormatMoves(reached), s.Solved)
			}
		}
	}
}
