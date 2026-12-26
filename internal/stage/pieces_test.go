package stage_test

import (
	"slices"
	"testing"

	"github.com/stevemiketa/rubiks-tutor/internal/engine"
	"github.com/stevemiketa/rubiks-tutor/internal/stage"
)

// color is these tests' type for the 3×3's colors, in its definition's
// order: white, yellow, green, blue, red, orange.
type color int

const (
	white color = iota
	yellow
	green
	blue
	red
	orange
)

// solvedOn gives the color of each face of the solved 3×3, in its
// definition's face order: U R F D L B.
func solvedOn(f int) color { return [...]color{white, red, green, yellow, orange, blue}[f] }

func TestMovesOfListsEachLayersAndRotationsMovesInDefinitionOrder(t *testing.T) {
	byName := stage.MovesOf(puzzle)
	for name, want := range map[string]string{"y": "y y' y2", "M": "M M' M2", "R": "R R' R2"} {
		if got := engine.FormatMoves(byName[name]); got != want {
			t.Errorf("MovesOf(the 3×3)[%q] = %q, want %q", name, got, want)
		}
	}
}

func TestPiecesNamesSlotsByTheirFacesAndPiecesByTheirColors(t *testing.T) {
	ps := stage.PiecesOf[color](puzzle)
	if n := len(ps.Slots()); n != 26 {
		t.Fatalf("the 3×3 has %d Slots, want 26", n)
	}
	ufr := ps.MustSlot("UFR")
	if got := ps.FaceOf(ufr.Stickers[1]); got != 2 {
		t.Errorf("the UFR Slot's second Sticker is on face %d, want F's, 2", got)
	}
	if got := ps.NameOf(red, white, green); got != "white-green-red corner" {
		t.Errorf("NameOf(red, white, green) = %q", got)
	}
	if got := ps.In(puzzle.Solved(), ufr); got != "white-green-red corner" {
		t.Errorf("the solved 3×3's UFR Slot holds the %s", got)
	}
	whiteEdges := ps.NamesWhere(func(p stage.Piece[color]) bool { return len(p.Colors) == 2 && p.Has(white) })
	slices.Sort(whiteEdges)
	if want := []string{"white-blue edge", "white-green edge", "white-orange edge", "white-red edge"}; !slices.Equal(whiteEdges, want) {
		t.Errorf("the white edges are %q, want %q", whiteEdges, want)
	}
}

func TestPiecesFindsPiecesWhereMovesTakeThem(t *testing.T) {
	ps := stage.PiecesOf[color](puzzle)
	ufr := ps.MustSlot("UFR")
	// R takes the white-green-red corner from UFR to UBR, and brings the
	// yellow-green-red one up from DFR.
	st := puzzle.Solved().Apply(moves("R")...)
	if at := ps.Where(st, white, green, red); at.Name != "UBR" {
		t.Errorf("after R the white-green-red corner is at %s, want UBR", at.Name)
	}
	if ps.Holds(st, ufr, white, green, red) || !ps.Holds(st, ufr, red, yellow, green) {
		t.Errorf("after R the UFR Slot holds the %s, want the yellow-green-red corner", ps.In(st, ufr))
	}
	if !ps.InPlace(puzzle.Solved(), ufr, solvedOn) || ps.InPlace(st, ufr, solvedOn) {
		t.Error("the UFR corner should be in place on the solved 3×3 and out of place after R")
	}
	if !ps.BelongsAt(ufr, solvedOn, green, red, white) || ps.BelongsAt(ufr, solvedOn, yellow, green, red) {
		t.Error("the white-green-red corner, and no other, should belong in the UFR Slot")
	}
}
