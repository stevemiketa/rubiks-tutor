package cube3x3

import (
	"github.com/stevemiketa/rubiks-tutor/internal/engine"
	"github.com/stevemiketa/rubiks-tutor/internal/stage"
)

// Stage 3, the middle layer. It rotates the Cube so white is on the bottom,
// then puts the four middle-layer edges in one at a time, the one taking the
// fewest Moves first. For each edge on top, it rotates the Cube about y so
// the center matching the edge's side color is in front, turns the top to
// bring the edge above that center, and inserts it to the right or to the
// left, toward the center matching its top color. An edge in the middle
// layer in the wrong place, or flipped in its own, is first rotated to
// front-right and taken out with a right insert.
var middleEdges = stage.Spec{
	ID:   "middle-edges",
	Name: "Middle layer",
	Goal: "Rotate the Cube so white is on the bottom, then place the four middle-layer edges.",
	Pieces: pieces.NamesWhere(func(p stage.Piece[color]) bool {
		return isEdge(p) && !p.Has(white) && !p.Has(yellow)
	}),
	Finished: func(st engine.State) bool {
		return firstTwoLayersOnBottom(st.Apply(whiteRotations(st, whiteDownFrom)...))
	},
	Solve: solveMiddleEdges,
}

var (
	rightInsert = algorithm("Right insert", "U R U' R' U' F' U F")
	leftInsert  = algorithm("Left insert", "U' L' U L U F U' F'")
)

// firstTwoLayersOnBottom reports whether every Piece of the bottom and middle
// layers is in place.
func firstTwoLayersOnBottom(st engine.State) bool {
	return allInPlace(st, func(s stage.Slot) bool { return s.Position[1] <= 0 })
}

func solveMiddleEdges(b *stage.Builder) {
	putWhiteOnBottom(b)
	todo := [][2]color{}
	for _, pair := range sidePairs {
		if !inPlace(b.State(), pieces.Where(b.State(), pair[:]...)) {
			todo = append(todo, pair)
		}
	}
	for len(todo) > 0 {
		next := stage.Cheapest(b, todo, insertMiddleEdge)
		insertMiddleEdge(b, todo[next])
		todo = append(todo[:next], todo[next+1:]...)
	}
}

// insertMiddleEdge puts the middle-layer edge with these colors in place,
// with white on the bottom, leaving the first layer and the other
// middle-layer edges as they were.
func insertMiddleEdge(b *stage.Builder, pair [2]color) {
	pieceColors := pair[:]
	name := "the " + pieces.NameOf(pieceColors...)
	frontRight, upFront := slotFR, slotUF

	if at := pieces.Where(b.State(), pieceColors...); at.Position[1] == 0 {
		note := "rotate so " + name + " is at front-right, to take it out of the wrong place"
		if belongsAt(b.State(), at, pieceColors...) {
			note = "rotate so " + name + ", flipped in its place, is at front-right, to take it out"
		}
		setUp(b, "y", func(st engine.State) bool { return pieces.Holds(st, frontRight, pieceColors...) }, note)
		b.Use(rightInsert) // takes it up to the top layer
	}

	// The edge is on top: side is the color of its Sticker facing the side,
	// top the color of the one facing up.
	at := pieces.Where(b.State(), pieceColors...)
	top, side := colorAt(b.State(), at.Stickers[0]), colorAt(b.State(), at.Stickers[1])
	setUp(b, "y", func(st engine.State) bool { return center(st, faceF) == side },
		"rotate so the "+side.String()+" center is in front, for "+name)
	setUp(b, "U", func(st engine.State) bool { return pieces.Holds(st, upFront, pieceColors...) },
		"turn the top so "+name+" is above the "+side.String()+" center")
	insert, into := leftInsert, slotFL
	if center(b.State(), faceR) == top {
		insert, into = rightInsert, frontRight
	}
	b.Use(insert)
	if !inPlace(b.State(), into) {
		panic("cube3x3: the " + insert.Name + " did not put " + name + " in place")
	}
}
