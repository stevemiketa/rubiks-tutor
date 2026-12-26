package cube2x2

import (
	"slices"

	"github.com/stevemiketa/rubiks-tutor/internal/engine"
	"github.com/stevemiketa/rubiks-tutor/internal/stage"
)

// What the Method's Stages share for finding Pieces on a State: the colors
// and faces of the definition, its Slots and Pieces through the shared
// [stage.Pieces], and whether a Piece is in place.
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

// pieces finds the 2×2's eight Pieces and Slots.
var pieces = stage.PiecesOf[color](puzzle)

// top reports whether Slot s is in the top layer.
func top(s stage.Slot) bool { return s.Position[1] > 0 }

// opposite[f] is the face opposite face f.
var opposite = func() []int {
	def := puzzle.Definition()
	opposite := make([]int, len(def.Faces))
	for f, face := range def.Faces {
		opposite[f] = slices.IndexFunc(def.Faces, func(g engine.Face) bool { return g.Normal.Add(face.Normal) == engine.Vec{} })
	}
	return opposite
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

// The Slots the Stages name.
var (
	slotUFR, slotUFL, slotUBR, slotUBL = pieces.MustSlot("UFR"), pieces.MustSlot("UFL"), pieces.MustSlot("UBR"), pieces.MustSlot("UBL")
	slotDFR                            = pieces.MustSlot("DFR")
)

// frame gives, for each face, the color a Piece's Sticker on that face has
// when the Piece is in place.
type frame [6]color

// on returns the color fr gives face f.
func (fr frame) on(f int) color { return fr[f] }

// frameAround returns the frame in which the Piece with these colors is in
// place, wherever it is and however it is twisted: each face it touches has
// the color of its Sticker there, and the face opposite has the opposite
// color.
func frameAround(st engine.State, cs ...color) frame {
	var fr frame
	for _, x := range pieces.Where(st, cs...).Stickers {
		c, f := colorAt(st, x), pieces.FaceOf(x)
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
		if !inPlace(st, fr, pieces.Where(st, whiteCorner(pair)...)) {
			return fr, false
		}
	}
	return fr, true
}

// inPlace reports whether the Piece in Slot s is in place in frame fr: each
// of its Stickers has the color fr gives the face it is on.
func inPlace(st engine.State, fr frame, s stage.Slot) bool { return pieces.InPlace(st, s, fr.on) }

// belongsAt reports whether the Piece with these colors belongs in Slot s in
// frame fr: fr gives the faces s touches its colors.
func belongsAt(fr frame, s stage.Slot, cs ...color) bool { return pieces.BelongsAt(s, fr.on, cs...) }

// sidePairs are the four pairs of side colors that meet: the side colors of
// a white corner, or of a yellow one. Each pair is in the order Piece names
// list colors in.
var sidePairs = [][2]color{{green, red}, {green, orange}, {blue, red}, {blue, orange}}

func whiteCorner(pair [2]color) []color { return []color{white, pair[0], pair[1]} }
