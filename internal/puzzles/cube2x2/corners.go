package cube2x2

import (
	"github.com/stevemiketa/rubiks-tutor/internal/engine"
	"github.com/stevemiketa/rubiks-tutor/internal/stage"
)

// Stage 1, the white corners. A 2×2 has no centers, so the Stage picks one
// white corner to build the white layer round, the one that leaves the
// fewest Moves, and rotates the Cube so that corner has white on top. Then it
// puts the other three in one at a time, the one taking the fewest Moves
// first, each where it belongs beside the first. For each, it rotates the
// Cube about y so the corner's place is at front-right, turns the bottom
// Layer to bring the corner below it, and repeats the corner trigger until
// the corner is in place. A corner on top in the wrong place, or twisted in
// its own, is first rotated to front-right: one corner trigger takes it out,
// and repeating it twists one in its place round.
var whiteCorners = stage.Spec{
	ID:       "white-corners",
	Name:     "White corners",
	Goal:     "Fill in the white corners to finish the first layer.",
	Pieces:   pieces.NamesWhere(func(p stage.Piece[color]) bool { return p.Has(white) }),
	Finished: func(st engine.State) bool { _, done := whiteLayer(st); return done },
	Solve:    solveWhiteCorners,
}

var cornerTrigger = algorithm("Corner trigger", "R' D' R D")

func solveWhiteCorners(b *stage.Builder) {
	first := stage.Cheapest(b, sidePairs, buildWhiteLayer)
	buildWhiteLayer(b, sidePairs[first])
}

// buildWhiteLayer builds the white layer on top, round the white corner with
// these side colors.
func buildWhiteLayer(b *stage.Builder, first [2]color) {
	anchor := whiteCorner(first)
	frameOf := func(st engine.State) frame { return frameAround(st, anchor...) }

	rotate(b, up, frameOf(b.State()).faceColored(white), "the "+pieces.NameOf(anchor...)+" has white on top")

	todo := [][2]color{}
	for _, pair := range sidePairs {
		if !inPlace(b.State(), frameOf(b.State()), pieces.Where(b.State(), whiteCorner(pair)...)) {
			todo = append(todo, pair)
		}
	}
	insert := func(b *stage.Builder, pair [2]color) { insertWhiteCorner(b, frameOf, pair) }
	for len(todo) > 0 {
		next := stage.Cheapest(b, todo, insert)
		insert(b, todo[next])
		todo = append(todo[:next], todo[next+1:]...)
	}
}

// insertWhiteCorner puts the white corner with these side colors in place,
// in the frame frameOf gives, with white on top, leaving the rest of the top
// layer as it was.
func insertWhiteCorner(b *stage.Builder, frameOf func(engine.State) frame, pair [2]color) {
	pieceColors := whiteCorner(pair)
	name := pieces.NameOf(pieceColors...)
	frontRight, belowFrontRight := slotUFR, slotDFR
	placeAtFrontRight := func(st engine.State) bool { return belongsAt(frameOf(st), frontRight, pieceColors...) }

	if at := pieces.Where(b.State(), pieceColors...); top(at) {
		note := "rotate so the " + name + " is at front-right, to take it out of the wrong place"
		if belongsAt(frameOf(b.State()), at, pieceColors...) {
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
		if inPlace(b.State(), frameOf(b.State()), frontRight) {
			return
		}
		b.Use(cornerTrigger)
	}
	if !inPlace(b.State(), frameOf(b.State()), frontRight) {
		panic("cube2x2: the corner trigger did not put the " + name + " in place")
	}
}
