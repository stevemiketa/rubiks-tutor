package stage

import (
	"fmt"
	"slices"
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

// Slot is one of the places a Piece can be: where one of the definition's
// Pieces is on the solved Puzzle, named by the faces its Stickers are on,
// such as "UFR".
type Slot struct {
	Name     string
	Stickers []int      // the Slot's Sticker on each face in Name, in that order
	Position engine.Vec // where the definition puts the Piece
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
// its States, all read from the definition: its Slots, the face each Sticker
// is on, and each Piece's name and colors. Whether a Piece is in place is
// each Method's own business; InPlace and BelongsAt take the color the
// Method wants on each face.
type Pieces[C ~int] struct {
	slots  []Slot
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
	}
	return ps
}

// Slots returns every Slot, in the definition's Piece order.
func (ps *Pieces[C]) Slots() []Slot { return ps.slots }

// MustSlot returns the Slot with this name, such as "UFR". It panics if there
// is none, so a misspelt name in a Method's source panics when its package
// loads.
func (ps *Pieces[C]) MustSlot(name string) Slot {
	i := slices.IndexFunc(ps.slots, func(s Slot) bool { return s.Name == name })
	if i < 0 {
		panic(fmt.Sprintf("stage: unknown Slot %q", name))
	}
	return ps.slots[i]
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

// NameOf names the Piece with these colors, given in any order, such as
// "white-green-red corner". It panics if no Piece has them.
func (ps *Pieces[C]) NameOf(cs ...C) string {
	sorted := slices.Sorted(slices.Values(cs))
	for _, p := range ps.pieces {
		if slices.Equal(p.Colors, sorted) {
			return p.Name
		}
	}
	panic(fmt.Sprintf("stage: no Piece has the colors %v", cs))
}

// In names the Piece in Slot s.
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

// Where returns the Slot that holds the Piece with these colors. Every State
// a Method is given has every Piece, so it panics if there is none.
func (ps *Pieces[C]) Where(st engine.State, cs ...C) Slot {
	for _, s := range ps.slots {
		if ps.Holds(st, s, cs...) {
			return s
		}
	}
	panic("stage: the " + ps.NameOf(cs...) + " is missing from the Puzzle")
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
