package stage_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/stevemiketa/rubiks-tutor/internal/engine"
	"github.com/stevemiketa/rubiks-tutor/internal/puzzles/pyraminx"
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

// On the Pyraminx each tip has the colors of the center beneath it, so two
// Pieces have the same colors, as the 4×4's edges and centers will.
var pyraminxPieces = stage.PiecesOf[int](pyraminx.Puzzle())

// tipColors are the colors of the Pyraminx's first tip, and of the center
// beneath it.
var tipColors = func() []int {
	p := pyraminx.Puzzle()
	var cs []int
	for _, s := range p.Definition().Pieces[0].Stickers {
		cs = append(cs, p.Solved().Color(s))
	}
	return cs
}()

// panics reports whether f panics.
func panics(f func()) (panicked bool) {
	defer func() { panicked = recover() != nil }()
	f()
	return false
}

func TestALookupForOnePieceOrSlotPanicsWhenSeveralMatch(t *testing.T) {
	ps, solved := pyraminxPieces, pyraminx.Puzzle().Solved()
	if !panics(func() { ps.NameOf(tipColors...) }) {
		t.Error("NameOf did not panic, though a tip and a center have its colors")
	}
	if !panics(func() { ps.Where(solved, tipColors...) }) {
		t.Error("Where did not panic, though a tip and a center have its colors")
	}
	for _, s := range ps.SlotsHolding(solved, tipColors...) {
		if !panics(func() { ps.In(solved, s) }) {
			t.Errorf("In(%s) did not panic, though a tip and a center have its colors", s.Name)
		}
	}
}

func TestSlotsHaveUniqueNames(t *testing.T) {
	seen := map[string]bool{}
	for _, s := range pyraminxPieces.Slots() {
		if seen[s.Name] {
			t.Errorf("two of the Pyraminx's Slots are named %q", s.Name)
		}
		seen[s.Name] = true
		if got := pyraminxPieces.MustSlot(s.Name); !slices.Equal(got.Stickers, s.Stickers) {
			t.Errorf("MustSlot(%q) has the Stickers %v, want %v", s.Name, got.Stickers, s.Stickers)
		}
	}
	// A Slot that is alone in touching its faces is named by them alone.
	if got := stage.PiecesOf[color](puzzle).Slots()[6].Name; got != "UF" {
		t.Errorf("the 3×3's first edge Slot is named %q, want UF", got)
	}
}

func TestPlacesAreTheSlotsGroupedByTheFacesTheyTouch(t *testing.T) {
	// On the 3×3 every place holds one Slot, named as the place is.
	ps := stage.PiecesOf[color](puzzle)
	places := ps.Places()
	if len(places) != len(ps.Slots()) {
		t.Fatalf("the 3×3 has %d places, want one for each of its %d Slots", len(places), len(ps.Slots()))
	}
	for i, pl := range places {
		if len(pl.Slots) != 1 || pl.Name != ps.Slots()[i].Name || pl.Slots[0].Name != pl.Name {
			t.Errorf("the 3×3's place %d is %+v, want its Slot %s alone", i, pl, ps.Slots()[i].Name)
		}
	}

	// On the Pyraminx a tip and the center beneath it touch the same three
	// faces, so they share a place, which holds both their Slots.
	solved := pyraminx.Puzzle().Solved()
	places = pyraminxPieces.Places()
	if len(places) != 4+6 {
		t.Fatalf("the Pyraminx has %d places, want one at each of its 4 vertices and 6 edges", len(places))
	}
	vertex := places[0]
	want := pyraminxPieces.SlotsHolding(solved, tipColors...)
	if !slices.EqualFunc(vertex.Slots, want, func(a, b stage.Slot) bool { return a.Name == b.Name }) {
		t.Errorf("the Pyraminx's first place holds %+v, want the first tip's and center's Slots %+v", vertex.Slots, want)
	}
	if !strings.HasPrefix(vertex.Slots[0].Name, vertex.Name) || vertex.Slots[0].Name == vertex.Name {
		t.Errorf("a Slot sharing the place %s is named %q, want the place's name and more", vertex.Name, vertex.Slots[0].Name)
	}
}

func TestLookupsForEveryMatchFindEachPieceAndSlot(t *testing.T) {
	ps, solved := pyraminxPieces, pyraminx.Puzzle().Solved()
	names := ps.NamesOf(tipColors...)
	slices.Sort(names)
	if want := []string{"green-red-blue center", "green-red-blue tip"}; !slices.Equal(names, want) {
		t.Errorf("NamesOf(the first tip's colors) = %q, want %q", names, want)
	}
	if slots := ps.SlotsHolding(solved, tipColors...); len(slots) != 2 {
		t.Errorf("SlotsHolding(the first tip's colors) = %+v, want the tip's and the center's", slots)
	}
	// On the 3×3, each lookup finds one.
	threes := stage.PiecesOf[color](puzzle)
	if got := threes.NamesOf(green, white); !slices.Equal(got, []string{"white-green edge"}) {
		t.Errorf("NamesOf(green, white) on the 3×3 = %q, want the white-green edge", got)
	}
	if got := threes.SlotsHolding(puzzle.Solved().Apply(moves("F")...), white, green); len(got) != 1 || got[0].Name != "FR" {
		t.Errorf("after F the white-green edge is in %+v, want FR alone", got)
	}
}
