package cube3x3

import (
	"github.com/stevemiketa/rubiks-tutor/internal/engine"
	"github.com/stevemiketa/rubiks-tutor/internal/stage"
)

// What the Method's Stages share for finding Pieces on a State: the colors
// and faces of the definition, its Slots and Pieces through the shared
// [stage.Pieces], and whether a Piece is in place, by the centers.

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

// pieces finds the 3×3's 26 Pieces and Slots. A Slot's Position is each of
// x toward R, y toward U and z toward F: -1, 0 or 1.
var pieces = stage.PiecesOf[color](puzzle)

// centerOn[f] is the center Sticker on face f.
var centerOn = func() []int {
	centerOn := make([]int, len(puzzle.Definition().Faces))
	for _, s := range pieces.Slots() {
		if len(s.Stickers) == 1 {
			centerOn[pieces.FaceOf(s.Stickers[0])] = s.Stickers[0]
		}
	}
	return centerOn
}()

// center returns the color of the center on face f.
func center(st engine.State, f int) color { return colorAt(st, centerOn[f]) }

// The Slots the Stages name.
var (
	slotUF, slotUR, slotUB, slotUL     = pieces.MustSlot("UF"), pieces.MustSlot("UR"), pieces.MustSlot("UB"), pieces.MustSlot("UL")
	slotFR, slotFL                     = pieces.MustSlot("FR"), pieces.MustSlot("FL")
	slotUFR, slotUFL, slotUBR, slotUBL = pieces.MustSlot("UFR"), pieces.MustSlot("UFL"), pieces.MustSlot("UBR"), pieces.MustSlot("UBL")
	slotDFR                            = pieces.MustSlot("DFR")
)

func isEdge(p stage.Piece[color]) bool   { return len(p.Colors) == 2 }
func isCorner(p stage.Piece[color]) bool { return len(p.Colors) == 3 }

// centers gives, for each face of st, the color of its center: the color a
// Piece's Sticker on that face has when the Piece is in place. The centers
// say where every Piece belongs, whichever way the Cube faces.
func centers(st engine.State) func(face int) color {
	return func(f int) color { return center(st, f) }
}

// inPlace reports whether the Piece in Slot s is in place: each of its
// Stickers matches the center of the face it is on.
func inPlace(st engine.State, s stage.Slot) bool { return pieces.InPlace(st, s, centers(st)) }

// allInPlace reports whether every Piece in the Slots that in picks is in
// place.
func allInPlace(st engine.State, in func(stage.Slot) bool) bool {
	for _, s := range pieces.Slots() {
		if in(s) && !inPlace(st, s) {
			return false
		}
	}
	return true
}

// belongsAt reports whether the Piece with these colors belongs in Slot s:
// the centers of the faces s touches have its colors.
func belongsAt(st engine.State, s stage.Slot, cs ...color) bool {
	return pieces.BelongsAt(s, centers(st), cs...)
}

// sidePairs are the four pairs of side colors that meet: the side colors of
// a white corner, and the colors of a middle-layer edge. Each pair is in the
// order Piece names list colors in.
var sidePairs = [][2]color{{green, red}, {green, orange}, {blue, red}, {blue, orange}}
