package stage

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/stevemiketa/rubiks-tutor/internal/engine"
)

// MovesOf lists the Moves of each of p's Layers and Puzzle rotations by the
// Layer's or rotation's name, such as "y", in the order the definition lists
// them: the candidates a Stage gives [Builder.SetUp] to set up with one
// Layer or rotation.
func MovesOf(p *engine.Puzzle) map[string][]engine.Move {
	byName := map[string][]engine.Move{}
	for _, m := range p.Moves() {
		name := m.Layer()
		if m.IsRotation() {
			name = m.Rotation()
		}
		byName[name] = append(byName[name], m)
	}
	return byName
}

// Slot is where one of the definition's Pieces is on the solved Puzzle. It
// is named by the faces its Stickers are on, such as "UFR", and if other
// Slots touch the same faces, as a 4×4's edges do in twos, by its Position
// too, such as "UF(-0.5,1.5,1.5)", so that no two Slots share a name.
type Slot struct {
	Name     string
	Stickers []int      // the Slot's Sticker on each face its name starts with, in that order
	Position engine.Vec // where the definition puts the Piece
}

// Place is the Slots that touch the same faces, named by those faces, such
// as "UF": where a Stage puts the Pieces it moves as one. On the 3×3 and
// 2×2 each place holds one Slot. On the 4×4 an edge place holds the two
// Slots of an Edge pair, and a center place the four of a Center block.
type Place struct {
	Name  string
	Slots []Slot // in the definition's Piece order
}

// Piece is one of a Puzzle's Pieces, known by its colors. C is the type a
// Method gives a Sticker's color, its index in the definition's colors.
type Piece[C ~int] struct {
	Name   string // as the definition names it
	Colors []C    // its Stickers' colors on the solved Puzzle, in the order the definition lists colors
}

// Has reports whether one of the Piece's Stickers has color c.
func (p Piece[C]) Has(c C) bool { return slices.Contains(p.Colors, c) }

// Pieces is what a Method's Stages share for finding a Puzzle's Pieces on
// its States, all read from the definition: its Slots and places, the face
// each Sticker is on, and each Piece's name and colors. Whether a Piece is in
// place is each Method's own business; InPlace and BelongsAt take the color
// the Method wants on each face.
type Pieces[C ~int] struct {
	slots  []Slot
	places []Place
	faceOf []int
	pieces []Piece[C]
}

// PiecesOf reads p's definition. C is the type the Method gives a color.
func PiecesOf[C ~int](p *engine.Puzzle) *Pieces[C] {
	def, solved := p.Definition(), p.Solved()
	ps := &Pieces[C]{faceOf: make([]int, len(def.Stickers))}
	for s, st := range def.Stickers {
		ps.faceOf[s] = slices.IndexFunc(def.Faces, func(f engine.Face) bool { return f.Name == st.Face })
	}
	var placeOf []int // placeOf[i] is the place Slot i is in
	byFaces := map[string]int{}
	for _, piece := range def.Pieces {
		var name strings.Builder
		var colors []C
		for _, s := range piece.Stickers {
			name.WriteString(def.Stickers[s].Face)
			colors = append(colors, C(solved.Color(s)))
		}
		slices.Sort(colors)
		ps.slots = append(ps.slots, Slot{Name: name.String(), Stickers: piece.Stickers, Position: piece.Position})
		ps.pieces = append(ps.pieces, Piece[C]{Name: piece.Name, Colors: colors})

		faces := fmt.Sprint(slices.Sorted(slices.Values(ps.facesOf(piece.Stickers))))
		at, ok := byFaces[faces]
		if !ok {
			at = len(ps.places)
			byFaces[faces] = at
			ps.places = append(ps.places, Place{Name: name.String()})
		}
		placeOf = append(placeOf, at)
	}
	shared := make([]int, len(ps.places)) // how many Slots each place holds
	for _, at := range placeOf {
		shared[at]++
	}
	for i, at := range placeOf {
		if shared[at] > 1 {
			ps.slots[i].Name += positionName(ps.slots[i].Position)
		}
		ps.places[at].Slots = append(ps.places[at].Slots, ps.slots[i])
	}
	return ps
}

// facesOf returns the face each of these Stickers is on.
func (ps *Pieces[C]) facesOf(stickers []int) []int {
	faces := make([]int, len(stickers))
	for i, s := range stickers {
		faces[i] = ps.faceOf[s]
	}
	return faces
}

// positionName writes a Position as a Slot's name ends with it, such as
// "(-0.5,1.5,1.5)", with no minus sign on a zero.
func positionName(v engine.Vec) string {
	parts := make([]string, len(v))
	for i, x := range v {
		if x == 0 {
			x = 0 // not -0
		}
		parts[i] = strconv.FormatFloat(x, 'g', -1, 64)
	}
	return "(" + strings.Join(parts, ",") + ")"
}

// Slots returns every Slot, in the definition's Piece order.
func (ps *Pieces[C]) Slots() []Slot { return ps.slots }

// Places returns every place, in the order of their first Slots.
func (ps *Pieces[C]) Places() []Place { return ps.places }

// MustSlot returns the one Slot with this name, such as "UFR". It panics if
// there is none, so a misspelt name in a Method's source panics when its
// package loads, or if there are several.
func (ps *Pieces[C]) MustSlot(name string) Slot {
	var found []Slot
	for _, s := range ps.slots {
		if s.Name == name {
			found = append(found, s)
		}
	}
	if len(found) != 1 {
		panic(fmt.Sprintf("stage: %d Slots are named %q, want one", len(found), name))
	}
	return found[0]
}

// FaceOf returns the face Sticker s is on, as its index in the definition's
// faces.
func (ps *Pieces[C]) FaceOf(s int) int { return ps.faceOf[s] }

// NamesWhere lists the names of the Pieces that keep picks, in the
// definition's order.
func (ps *Pieces[C]) NamesWhere(keep func(Piece[C]) bool) []string {
	var names []string
	for _, p := range ps.pieces {
		if keep(p) {
			names = append(names, p.Name)
		}
	}
	return names
}

// NameOf names the one Piece with these colors, given in any order, such as
// "white-green-red corner". It panics if no Piece has them, or if several
// do, as a 4×4's two edges of an Edge pair do: [Pieces.NamesOf] finds each.
func (ps *Pieces[C]) NameOf(cs ...C) string {
	switch names := ps.NamesOf(cs...); len(names) {
	case 0:
		panic(fmt.Sprintf("stage: no Piece has the colors %v", cs))
	case 1:
		return names[0]
	default:
		panic(fmt.Sprintf("stage: %d Pieces have the colors %v: the %s", len(names), cs, strings.Join(names, ", the ")))
	}
}

// NamesOf names every Piece with these colors, given in any order, in the
// definition's order.
func (ps *Pieces[C]) NamesOf(cs ...C) []string {
	sorted := slices.Sorted(slices.Values(cs))
	return ps.NamesWhere(func(p Piece[C]) bool { return slices.Equal(p.Colors, sorted) })
}

// In names the Piece in Slot s. Like [Pieces.NameOf], it panics if several
// Pieces have its colors.
func (ps *Pieces[C]) In(st engine.State, s Slot) string {
	cs := make([]C, len(s.Stickers))
	for i, x := range s.Stickers {
		cs[i] = C(st.Color(x))
	}
	return ps.NameOf(cs...)
}

// Holds reports whether Slot s holds the Piece with these colors, however it
// is twisted.
func (ps *Pieces[C]) Holds(st engine.State, s Slot, cs ...C) bool {
	return sameColors(s, func(x int) C { return C(st.Color(x)) }, cs)
}

// Where returns the one Slot that holds a Piece with these colors. Every
// State a Method is given has every Piece, so it panics if there is none. It
// panics too if several Slots hold one, as a 4×4's Edge pair takes two:
// [Pieces.SlotsHolding] finds each.
func (ps *Pieces[C]) Where(st engine.State, cs ...C) Slot {
	switch at := ps.SlotsHolding(st, cs...); len(at) {
	case 0:
		panic("stage: the " + ps.NameOf(cs...) + " is missing from the Puzzle")
	case 1:
		return at[0]
	default:
		panic(fmt.Sprintf("stage: %d Slots hold a Piece with the colors %v", len(at), cs))
	}
}

// SlotsHolding returns every Slot that holds a Piece with these colors, in
// the definition's order.
func (ps *Pieces[C]) SlotsHolding(st engine.State, cs ...C) []Slot {
	var at []Slot
	for _, s := range ps.slots {
		if ps.Holds(st, s, cs...) {
			at = append(at, s)
		}
	}
	return at
}

// InPlace reports whether the Piece in Slot s is in place: each of its
// Stickers has the color want gives the face it is on.
func (ps *Pieces[C]) InPlace(st engine.State, s Slot, want func(face int) C) bool {
	for _, x := range s.Stickers {
		if C(st.Color(x)) != want(ps.faceOf[x]) {
			return false
		}
	}
	return true
}

// BelongsAt reports whether the Piece with these colors belongs in Slot s:
// want gives the faces s touches its colors.
func (ps *Pieces[C]) BelongsAt(s Slot, want func(face int) C, cs ...C) bool {
	return sameColors(s, func(x int) C { return want(ps.faceOf[x]) }, cs)
}

// sameColors reports whether the colors colorOf gives the Stickers of Slot s
// are cs, in any order.
func sameColors[C ~int](s Slot, colorOf func(sticker int) C, cs []C) bool {
	if len(s.Stickers) != len(cs) {
		return false
	}
	for _, x := range s.Stickers {
		if !slices.Contains(cs, colorOf(x)) {
			return false
		}
	}
	return true
}
