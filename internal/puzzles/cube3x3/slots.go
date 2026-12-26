package cube3x3

import (
	"fmt"
	"slices"
	"strings"

	"github.com/stevemiketa/rubiks-tutor/internal/engine"
)

// What the Method's Stages share for finding Pieces on a State: the colors,
// faces and Slots of the definition, and whether a Piece is in place, by the
// centers.

// color is a Sticker color, as its index in the definition's colors.
type color int

// The six colors, in the order colors lists them.
const (
	white color = iota
	yellow
	green
	blue
	red
	orange
)

// String returns the color's name, such as "white".
func (c color) String() string { return colors[c].Name }

// colorAt returns the color of Sticker s.
func colorAt(st engine.State, s int) color { return color(st.Color(s)) }

// The six faces, as their index in the definition's faces.
const (
	faceU = iota
	faceR
	faceF
	faceD
	faceL
	faceB
)

// faceOf[s] is the face Sticker s is on, and centerOn[f] the center Sticker
// on face f.
var faceOf, centerOn = func() ([]int, []int) {
	def := puzzle.Definition()
	faceOf := make([]int, len(def.Stickers))
	for s, st := range def.Stickers {
		faceOf[s] = slices.IndexFunc(def.Faces, func(f engine.Face) bool { return f.Name == st.Face })
	}
	centerOn := make([]int, len(def.Faces))
	for _, piece := range def.Pieces {
		if len(piece.Stickers) == 1 {
			centerOn[faceOf[piece.Stickers[0]]] = piece.Stickers[0]
		}
	}
	return faceOf, centerOn
}()

// center returns the color of the center on face f.
func center(st engine.State, f int) color { return colorAt(st, centerOn[f]) }

// slot is one of the 26 places a Piece can be: where one of the definition's
// Pieces is on the solved 3×3, named by the faces its Stickers are on, such
// as "U", "UF" or "UFR".
type slot struct {
	name     string
	stickers []int  // the Slot's Sticker on each face in name, in that order
	position [3]int // x toward R, y toward U, z toward F; each -1, 0 or 1
}

// slots are the Slots, in the definition's Piece order.
var slots = func() []slot {
	def := puzzle.Definition()
	all := make([]slot, len(def.Pieces))
	for i, piece := range def.Pieces {
		var name strings.Builder
		for _, s := range piece.Stickers {
			name.WriteString(def.Stickers[s].Face)
		}
		var position [3]int
		for k, x := range piece.Position {
			position[k] = int(x)
		}
		all[i] = slot{name: name.String(), stickers: piece.Stickers, position: position}
	}
	return all
}()

// mustSlot returns the Slot with this name, such as "UFR". It panics if there
// is none, so a misspelt name in the source panics when the package loads.
func mustSlot(name string) slot {
	i := slices.IndexFunc(slots, func(s slot) bool { return s.name == name })
	if i < 0 {
		panic(fmt.Sprintf("cube3x3: unknown Slot %q", name))
	}
	return slots[i]
}

// The Slots the Stages name.
var (
	slotUF, slotUR, slotUB, slotUL     = mustSlot("UF"), mustSlot("UR"), mustSlot("UB"), mustSlot("UL")
	slotFR, slotFL                     = mustSlot("FR"), mustSlot("FL")
	slotUFR, slotUFL, slotUBR, slotUBL = mustSlot("UFR"), mustSlot("UFL"), mustSlot("UBR"), mustSlot("UBL")
	slotDFR                            = mustSlot("DFR")
)

// piece is one of the 26 Pieces, known by its colors.
type piece struct {
	name   string  // as the definition names it, such as "white-green-red corner"
	colors []color // its Stickers' colors, in the order name lists them
}

// pieces are the Pieces, in the definition's order.
var pieces = func() []piece {
	def, solved := puzzle.Definition(), puzzle.Solved()
	all := make([]piece, len(def.Pieces))
	for i, p := range def.Pieces {
		var cs []color
		for _, s := range p.Stickers {
			cs = append(cs, colorAt(solved, s))
		}
		slices.Sort(cs)
		all[i] = piece{name: p.Name, colors: cs}
	}
	return all
}()

func (p piece) has(c color) bool { return slices.Contains(p.colors, c) }
func (p piece) isEdge() bool     { return len(p.colors) == 2 }
func (p piece) isCorner() bool   { return len(p.colors) == 3 }

// pieceNamesWhere lists the names of the Pieces that keep picks, in the
// definition's order.
func pieceNamesWhere(keep func(piece) bool) []string {
	var names []string
	for _, p := range pieces {
		if keep(p) {
			names = append(names, p.name)
		}
	}
	return names
}

// nameOf names the Piece with these colors, given in any order, such as
// "white-green-red corner".
func nameOf(cs ...color) string {
	names := make([]string, len(cs))
	for i, c := range cs {
		names[i] = c.String()
	}
	return pieceName(names)
}

// pieceIn names the Piece in Slot s.
func pieceIn(st engine.State, s slot) string {
	cs := make([]color, len(s.stickers))
	for i, x := range s.stickers {
		cs[i] = colorAt(st, x)
	}
	return nameOf(cs...)
}

// inPlace reports whether the Piece in Slot s is in place: each of its
// Stickers matches the center of the face it is on. The centers say where
// every Piece belongs, whichever way the Cube faces.
func inPlace(st engine.State, s slot) bool {
	for _, x := range s.stickers {
		if colorAt(st, x) != center(st, faceOf[x]) {
			return false
		}
	}
	return true
}

// allInPlace reports whether every Piece in the Slots that in picks is in
// place.
func allInPlace(st engine.State, in func(slot) bool) bool {
	for _, s := range slots {
		if in(s) && !inPlace(st, s) {
			return false
		}
	}
	return true
}

// holds reports whether Slot s holds the Piece with these colors, however it
// is twisted.
func holds(st engine.State, s slot, cs ...color) bool {
	return len(s.stickers) == len(cs) && sameColors(len(cs), func(i int) color { return colorAt(st, s.stickers[i]) }, cs)
}

// belongsAt reports whether the Piece with these colors belongs in Slot s:
// the centers of the faces s touches have its colors.
func belongsAt(st engine.State, s slot, cs ...color) bool {
	return len(s.stickers) == len(cs) && sameColors(len(cs), func(i int) color { return center(st, faceOf[s.stickers[i]]) }, cs)
}

// sameColors reports whether each of the n colors colorOf gives is one of
// cs.
func sameColors(n int, colorOf func(int) color, cs []color) bool {
	for i := range n {
		if !slices.Contains(cs, colorOf(i)) {
			return false
		}
	}
	return true
}

// where returns the Slot that holds the Piece with these colors. Every State
// the Method is given has every Piece, so it panics if there is none.
func where(st engine.State, cs ...color) slot {
	for _, s := range slots {
		if holds(st, s, cs...) {
			return s
		}
	}
	panic("cube3x3: the " + nameOf(cs...) + " is missing from the Cube")
}

// sidePairs are the four pairs of side colors that meet: the side colors of
// a white corner, and the colors of a middle-layer edge. Each pair is in the
// order Piece names list colors in.
var sidePairs = [][2]color{{green, red}, {green, orange}, {blue, red}, {blue, orange}}
