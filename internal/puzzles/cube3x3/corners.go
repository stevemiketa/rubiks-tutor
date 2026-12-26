package cube3x3

import (
	"github.com/stevemiketa/rubiks-tutor/internal/engine"
	"github.com/stevemiketa/rubiks-tutor/internal/stage"
)

// Stage 2, the white corners. With white still on top, it puts the four
// white corners in one at a time, the one taking the fewest Moves first. For
// each, it rotates the Cube about y so the corner's place is at front-right,
// turns the bottom Layer to bring the corner below it, and repeats the corner
// trigger until the corner is in place. A corner on top in the wrong place,
// or twisted in its own, is first rotated to front-right: one corner trigger
// takes it out, and repeating it twists one in its place round.
var whiteCorners = stage.Spec{
	ID:       "white-corners",
	Name:     "White corners",
	Goal:     "Fill in the white corners to finish the first layer.",
	Pieces:   pieces.NamesWhere(func(p stage.Piece[color]) bool { return isCorner(p) && p.Has(white) }),
	Finished: func(st engine.State) bool { return firstLayerOnTop(st.Apply(whiteUpRotations(st)...)) },
	Solve:    solveWhiteCorners,
}

var cornerTrigger = algorithm("Corner trigger", "R' D' R D")

// firstLayerOnTop reports whether every Piece of the top layer is in place.
func firstLayerOnTop(st engine.State) bool {
	return allInPlace(st, func(s stage.Slot) bool { return s.Position[1] == 1 })
}

func solveWhiteCorners(b *stage.Builder) {
	putWhiteOnTop(b)
	todo := [][2]color{}
	for _, pair := range sidePairs {
		if !inPlace(b.State(), pieces.Where(b.State(), whiteCorner(pair)...)) {
			todo = append(todo, pair)
		}
	}
	for len(todo) > 0 {
		next := stage.Cheapest(b, todo, insertWhiteCorner)
		insertWhiteCorner(b, todo[next])
		todo = append(todo[:next], todo[next+1:]...)
	}
}

func whiteCorner(pair [2]color) []color { return []color{white, pair[0], pair[1]} }

// insertWhiteCorner puts the white corner with these side colors in place,
// with white on top, leaving the rest of the top layer as it was.
func insertWhiteCorner(b *stage.Builder, pair [2]color) {
	pieceColors := whiteCorner(pair)
	name := pieces.NameOf(pieceColors...)
	frontRight, belowFrontRight := slotUFR, slotDFR
	placeAtFrontRight := func(st engine.State) bool { return belongsAt(st, frontRight, pieceColors...) }

	if at := pieces.Where(b.State(), pieceColors...); at.Position[1] == 1 {
		note := "rotate so the " + name + " is at front-right, to take it out of the wrong place"
		if belongsAt(b.State(), at, pieceColors...) {
			note = "rotate so the " + name + ", twisted in its place, is at front-right"
		}
		setUp(b, "y", func(st engine.State) bool { return pieces.Holds(st, frontRight, pieceColors...) }, note)
		if !placeAtFrontRight(b.State()) {
			b.Use(cornerTrigger) // takes it down to the bottom layer
		}
	}
	setUp(b, "y", placeAtFrontRight, "rotate so the "+name+"'s place is at front-right")
	belowOrInItsPlace := func(st engine.State) bool {
		return pieces.Holds(st, belowFrontRight, pieceColors...) || pieces.Holds(st, frontRight, pieceColors...)
	}
	setUp(b, "D", belowOrInItsPlace, "turn the bottom so the "+name+" is below its place")
	for range 5 {
		if inPlace(b.State(), frontRight) {
			return
		}
		b.Use(cornerTrigger)
	}
	if !inPlace(b.State(), frontRight) {
		panic("cube3x3: the corner trigger did not put the " + name + " in place")
	}
}
