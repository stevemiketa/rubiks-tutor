package cube2x2

import (
	"fmt"
	"slices"
	"strings"

	"github.com/stevemiketa/rubiks-tutor/internal/engine"
)

// What the Method's Stages share for finding Pieces on a State: the colors,
// faces and Slots of the definition, and whether a Piece is in place.
//
// A 2×2 has no centers to say where a Piece belongs, so the Stages say it
// with a frame: the color each face has once the 2×2 is solved, worked out
// from one white corner wherever it is. The white corners Stage builds the
// white layer round the corner it picks, so that corner is always in place;
// the later Stages read the frame off the white layer it leaves, which any of
// its corners gives alike.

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

// faceOf[s] is the face Sticker s is on, and opposite[f] the face opposite
// face f.
var faceOf, opposite = func() ([]int, []int) {
	def := puzzle.Definition()
	faceOf := make([]int, len(def.Stickers))
	for s, st := range def.Stickers {
		faceOf[s] = slices.IndexFunc(def.Faces, func(f engine.Face) bool { return f.Name == st.Face })
	}
	opposite := make([]int, len(def.Faces))
	for f, face := range def.Faces {
		opposite[f] = slices.IndexFunc(def.Faces, func(g engine.Face) bool { return add(g.Normal, face.Normal) == engine.Vec{} })
	}
	return faceOf, opposite
}()

// oppositeColor[c] is the color opposite color c on a solved 2×2, such as
// yellow for white.
var oppositeColor = func() []color {
	def := puzzle.Definition()
	colorOn := func(f int) color {
		return color(slices.IndexFunc(def.Colors, func(c engine.Color) bool { return c.Name == def.Faces[f].Color }))
	}
	opp := make([]color, len(def.Colors))
	for f := range def.Faces {
		opp[colorOn(f)] = colorOn(opposite[f])
	}
	return opp
}()

// slot is one of the eight places a Piece can be: where one of the
// definition's Pieces is on the solved 2×2, named by the faces its Stickers
// are on, such as "UFR".
type slot struct {
	name     string
	stickers []int // the Slot's Sticker on each face in name, in that order
	top      bool  // whether it is in the top layer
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
		all[i] = slot{name: name.String(), stickers: piece.Stickers, top: piece.Position[1] > 0}
	}
	return all
}()

// mustSlot returns the Slot with this name, such as "UFR". It panics if there
// is none, so a misspelt name in the source panics when the package loads.
func mustSlot(name string) slot {
	i := slices.IndexFunc(slots, func(s slot) bool { return s.name == name })
	if i < 0 {
		panic(fmt.Sprintf("cube2x2: unknown Slot %q", name))
	}
	return slots[i]
}

// The Slots the Stages name.
var (
	slotUFR, slotUFL, slotUBR, slotUBL = mustSlot("UFR"), mustSlot("UFL"), mustSlot("UBR"), mustSlot("UBL")
	slotDFR                            = mustSlot("DFR")
)

// piece is one of the eight Pieces, known by its colors.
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

// frame gives, for each face, the color a Piece's Sticker on that face has
// when the Piece is in place.
type frame [6]color

// frameAround returns the frame in which the Piece with these colors is in
// place, wherever it is and however it is twisted: each face it touches has
// the color of its Sticker there, and the face opposite has the opposite
// color.
func frameAround(st engine.State, cs ...color) frame {
	var fr frame
	for _, x := range where(st, cs...).stickers {
		c, f := colorAt(st, x), faceOf[x]
		fr[f], fr[opposite[f]] = c, oppositeColor[c]
	}
	return fr
}

// faceColored returns the face fr gives color c.
func (fr frame) faceColored(c color) int { return slices.Index(fr[:], c) }

// whiteLayer returns the frame the white layer gives, and whether the white
// layer is done: every white corner in place, in the frame one of them
// gives, and so in the frame each of them gives.
func whiteLayer(st engine.State) (frame, bool) {
	fr := frameAround(st, whiteCorner(sidePairs[0])...)
	for _, pair := range sidePairs {
		if !inPlace(st, fr, where(st, whiteCorner(pair)...)) {
			return fr, false
		}
	}
	return fr, true
}

// inPlace reports whether the Piece in Slot s is in place in frame fr: each
// of its Stickers has the color fr gives the face it is on.
func inPlace(st engine.State, fr frame, s slot) bool {
	for _, x := range s.stickers {
		if colorAt(st, x) != fr[faceOf[x]] {
			return false
		}
	}
	return true
}

// holds reports whether Slot s holds the Piece with these colors, however it
// is twisted.
func holds(st engine.State, s slot, cs ...color) bool {
	return sameColors(len(s.stickers), func(i int) color { return colorAt(st, s.stickers[i]) }, cs)
}

// belongsAt reports whether the Piece with these colors belongs in Slot s in
// frame fr: fr gives the faces s touches its colors.
func belongsAt(fr frame, s slot, cs ...color) bool {
	return sameColors(len(s.stickers), func(i int) color { return fr[faceOf[s.stickers[i]]] }, cs)
}

// sameColors reports whether the n colors colorOf gives are cs, in any
// order.
func sameColors(n int, colorOf func(int) color, cs []color) bool {
	if n != len(cs) {
		return false
	}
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
	panic("cube2x2: the " + nameOf(cs...) + " is missing from the 2×2")
}

// sidePairs are the four pairs of side colors that meet: the side colors of
// a white corner, or of a yellow one. Each pair is in the order Piece names
// list colors in.
var sidePairs = [][2]color{{green, red}, {green, orange}, {blue, red}, {blue, orange}}

func whiteCorner(pair [2]color) []color { return []color{white, pair[0], pair[1]} }
