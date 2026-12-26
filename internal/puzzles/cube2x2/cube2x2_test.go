package cube2x2_test

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/stevemiketa/rubiks-tutor/internal/engine"
	"github.com/stevemiketa/rubiks-tutor/internal/engine/enginetest"
	"github.com/stevemiketa/rubiks-tutor/internal/puzzles/cube2x2"
)

// casesDir holds the 2×2's shared test cases (ADR 0002), which the
// TypeScript engine runs on the 2×2's definition JSON too.
const casesDir = "../../../testdata/puzzles/2x2"

func TestEngine(t *testing.T) { enginetest.Run(t, cube2x2.Puzzle()) }

// TestSharedCases runs every one of the 2×2's shared case files.
func TestSharedCases(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join(casesDir, "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	enginetest.RunCases(t, cube2x2.Puzzle(), paths...)
}

func TestThe2x2IsEightCornersWithFaceTurnsAndRotations(t *testing.T) {
	def := cube2x2.Definition()
	if def.ID != "2x2" {
		t.Errorf("id %q, want 2x2", def.ID)
	}
	if len(def.Stickers) != 24 {
		t.Errorf("%d Stickers, want 24", len(def.Stickers))
	}
	// The Pieces have the 3×3's corner names, by which the Stages name the
	// Pieces they work on.
	var names []string
	for _, p := range def.Pieces {
		names = append(names, p.Name)
		if len(p.Stickers) != 3 {
			t.Errorf("Piece %q has %d Stickers, want a corner's 3", p.Name, len(p.Stickers))
		}
	}
	wantNames := []string{
		"white-green-red corner", "white-green-orange corner", "white-blue-red corner", "white-blue-orange corner",
		"yellow-green-red corner", "yellow-green-orange corner", "yellow-blue-red corner", "yellow-blue-orange corner",
	}
	if !slices.Equal(slices.Sorted(slices.Values(names)), slices.Sorted(slices.Values(wantNames))) {
		t.Errorf("Pieces %q, want the eight corners %q", names, wantNames)
	}
	// The face Turns and Puzzle rotations, with no middle Layer.
	const wantMoves = "R R' R2 L L' L2 U U' U2 D D' D2 F F' F2 B B' B2 x x' x2 y y' y2 z z' z2"
	if got := engine.FormatMoves(cube2x2.Puzzle().Moves()); got != wantMoves {
		t.Errorf("Moves %q, want %q", got, wantMoves)
	}
	for _, l := range def.Layers {
		if len(l.Pieces) != 4 {
			t.Errorf("Layer %s has %d Pieces, want half the 2×2's 8", l.Name, len(l.Pieces))
		}
	}
}
