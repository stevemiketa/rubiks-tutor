package cube3x3

import (
	"github.com/stevemiketa/rubiks-tutor/internal/engine"
	"github.com/stevemiketa/rubiks-tutor/internal/stage"
)

// Stages 4 to 7, the last layer. Each starts with white on the bottom, as
// Stage 3 leaves it, so the yellow layer is on top. Each repeats one
// Algorithm, setting it up with Turns of the top or rotations about y, until
// its goal holds; the Algorithms change only the top layer.

// Stage 4, the yellow cross. It counts the top edges with yellow facing up:
// none, two side by side (an L), two opposite (a line), or all four. It turns
// the top so a line goes from left to right, or an L is at the back and left,
// and does the edge flip, until all four face up: a line takes one, an L two,
// and none three.
var yellowCross = stage.Spec{
	ID:       "yellow-cross",
	Name:     "Yellow cross",
	Goal:     "Make a yellow cross on top.",
	Pieces:   yellowEdgeNames,
	Finished: lastLayerFinished(yellowCrossOnTop),
	Solve:    solveYellowCross,
}

var edgeFlip = algorithm("Edge flip", "F R U R' U' F'")

// yellowEdgeNames and yellowCornerNames name the last layer's Pieces.
var (
	yellowEdgeNames   = pieces.NamesWhere(func(p stage.Piece[color]) bool { return isEdge(p) && p.Has(yellow) })
	yellowCornerNames = pieces.NamesWhere(func(p stage.Piece[color]) bool { return isCorner(p) && p.Has(yellow) })
)

// lastLayerFinished returns a Stage's finished check for a last-layer Stage:
// with white turned to the bottom, the first two layers are done and done
// holds for the top.
func lastLayerFinished(done func(engine.State) bool) func(engine.State) bool {
	return func(st engine.State) bool {
		st = st.Apply(whiteRotations(st, whiteDownFrom)...)
		return firstTwoLayersOnBottom(st) && done(st)
	}
}

var (
	topEdges   = []stage.Slot{slotUF, slotUR, slotUB, slotUL}
	topCorners = []stage.Slot{slotUFR, slotUFL, slotUBR, slotUBL}
)

// yellowUp reports whether each of these top Slots has yellow facing up.
func yellowUp(st engine.State, top ...stage.Slot) bool { return countYellowUp(st, top) == len(top) }

// countYellowUp counts the Slots among top that have yellow facing up.
func countYellowUp(st engine.State, top []stage.Slot) int {
	n := 0
	for _, s := range top {
		if colorAt(st, s.Stickers[0]) == yellow {
			n++
		}
	}
	return n
}

func yellowCrossOnTop(st engine.State) bool { return yellowUp(st, topEdges...) }

func solveYellowCross(b *stage.Builder) {
	putWhiteOnBottom(b)
	for range 3 {
		st := b.State()
		if yellowCrossOnTop(st) {
			return
		}
		if countYellowUp(st, topEdges) == 2 {
			if yellowUp(st, slotUF, slotUB) || yellowUp(st, slotUL, slotUR) {
				setUp(b, "U", func(st engine.State) bool { return yellowUp(st, slotUL, slotUR) },
					"turn the top so the yellow line goes from left to right")
			} else {
				setUp(b, "U", func(st engine.State) bool { return yellowUp(st, slotUB, slotUL) },
					"turn the top so the yellow L is at the back and left")
			}
		}
		b.Use(edgeFlip)
	}
	if !yellowCrossOnTop(b.State()) {
		panic("cube3x3: the edge flip did not make the yellow cross")
	}
}

// Stage 5, the yellow face. It counts the top corners with yellow facing up.
// With one, it turns the top so that corner is at front-left; with none, so
// the front-left corner has yellow facing left; with two, so the front-left
// corner has yellow facing the front. Then it does Sune, and looks again,
// until all four face up.
var yellowFace = stage.Spec{
	ID:       "yellow-face",
	Name:     "Yellow face",
	Goal:     "Twist the top corners until the whole top is yellow.",
	Pieces:   yellowCornerNames,
	Finished: lastLayerFinished(yellowFaceOnTop),
	Solve:    solveYellowFace,
}

var sune = algorithm("Sune", "R U R' U R U2 R'")

func yellowFaceOnTop(st engine.State) bool {
	return yellowCrossOnTop(st) && yellowUp(st, topCorners...)
}

// frontLeftYellowOn reports whether the front-left corner's yellow Sticker
// is on face f.
func frontLeftYellowOn(st engine.State, f int) bool {
	for _, s := range slotUFL.Stickers {
		if pieces.FaceOf(s) == f {
			return colorAt(st, s) == yellow
		}
	}
	return false
}

func solveYellowFace(b *stage.Builder) {
	putWhiteOnBottom(b)
	for range 3 {
		st := b.State()
		if yellowFaceOnTop(st) {
			return
		}
		switch countYellowUp(st, topCorners) {
		case 1:
			setUp(b, "U", func(st engine.State) bool { return frontLeftYellowOn(st, faceU) },
				"turn the top so the one corner with yellow on top is at front-left")
		case 0:
			setUp(b, "U", func(st engine.State) bool { return frontLeftYellowOn(st, faceL) },
				"turn the top so the front-left corner has yellow facing left")
		default:
			setUp(b, "U", func(st engine.State) bool { return frontLeftYellowOn(st, faceF) },
				"turn the top so the front-left corner has yellow facing the front")
		}
		b.Use(sune)
	}
	if !yellowFaceOnTop(b.State()) {
		panic("cube3x3: Sune did not make the yellow face")
	}
}

// Stage 6, the yellow corners. If a Turn of the top puts every top corner in
// place, it does that. Otherwise, if a Turn puts exactly one in place, it
// does that Turn (the one that needs fewer A-perms, if two do), rotates the
// Cube about y so that corner is at front-left, where the A-perm leaves it,
// and repeats the A-perm, which moves the other three round, until they are
// in place too. If no Turn puts exactly one in place, it does the A-perm
// first, from where it is, and looks again.
var yellowCorners = stage.Spec{
	ID:     "yellow-corners",
	Name:   "Yellow corners",
	Goal:   "Move the top corners to their correct spots.",
	Pieces: yellowCornerNames,
	Finished: lastLayerFinished(func(st engine.State) bool {
		return yellowFaceOnTop(st) && topInPlace(st, topCorners) == 4
	}),
	Solve: solveYellowCorners,
}

var aPerm = algorithm("A-perm", "R' F R' B2 R F' R' B2 R2")

// topTurns are the ways to turn the top: not at all, a clockwise, a
// counterclockwise or a half Turn, in the order setUp tries them.
var topTurns = [][]engine.Move{nil, puzzle.MustParseMoves("U"), puzzle.MustParseMoves("U'"), puzzle.MustParseMoves("U2")}

// topInPlace counts the Pieces in these top Slots that are in place.
func topInPlace(st engine.State, top []stage.Slot) int {
	n := 0
	for _, s := range top {
		if inPlace(st, s) {
			n++
		}
	}
	return n
}

func solveYellowCorners(b *stage.Builder) {
	putWhiteOnBottom(b)
	cornersInPlace := func(st engine.State) bool { return topInPlace(st, topCorners) == 4 }
	for range 2 {
		var oneInPlace [][]engine.Move
		for _, turn := range topTurns {
			switch topInPlace(b.State().Apply(turn...), topCorners) {
			case 4:
				setUp(b, "U", cornersInPlace, "turn the top so the yellow corners are in place")
				return
			case 1:
				oneInPlace = append(oneInPlace, turn)
			}
		}
		if len(oneInPlace) > 0 {
			cycleCorners(b, oneInPlace[stage.Cheapest(b, oneInPlace, cycleCorners)])
			return
		}
		b.Use(aPerm)
	}
	panic("cube3x3: the A-perm did not put a yellow corner in place")
}

// cycleCorners turns the top by turn, which puts exactly one top corner in
// place, rotates the Cube so that corner is at front-left, and repeats the
// A-perm until the other three are in place.
func cycleCorners(b *stage.Builder, turn []engine.Move) {
	turned := b.State().Apply(turn...)
	var name string
	for _, s := range topCorners {
		if inPlace(turned, s) {
			name = pieces.In(turned, s)
		}
	}
	for _, m := range turn {
		b.Move(m, "turn the top so the "+name+" is in place")
	}
	setUp(b, "y", func(st engine.State) bool { return pieces.In(st, slotUFL) == name },
		"rotate so the "+name+", which is in place, is at front-left")
	for range 2 {
		if topInPlace(b.State(), topCorners) == 4 {
			return
		}
		b.Use(aPerm)
	}
	if topInPlace(b.State(), topCorners) != 4 {
		panic("cube3x3: the A-perm did not put the yellow corners in place")
	}
}

// Stage 7, the yellow edges. With every corner in place, only the top edges
// are left. If one edge is in place, it rotates the Cube about y so that edge
// is at the back, where the U-perm leaves it, and repeats the U-perm, which
// moves the other three round, until they are in place too. If none is, it
// does the U-perm first, from where it is, which leaves one in place.
var yellowEdges = stage.Spec{
	ID:       "yellow-edges",
	Name:     "Yellow edges",
	Goal:     "Move the top edges to their correct spots to finish the Cube.",
	Pieces:   yellowEdgeNames,
	Finished: lastLayerFinished(engine.State.IsSolved),
	Solve:    solveYellowEdges,
}

var uPerm = algorithm("U-perm", "R U' R U R U R U' R' U' R2")

func solveYellowEdges(b *stage.Builder) {
	putWhiteOnBottom(b)
	if b.State().IsSolved() {
		return
	}
	if topInPlace(b.State(), topEdges) == 0 {
		b.Use(uPerm)
	}
	var name string
	for _, s := range topEdges {
		if inPlace(b.State(), s) {
			name = pieces.In(b.State(), s)
		}
	}
	setUp(b, "y", func(st engine.State) bool { return pieces.In(st, slotUB) == name },
		"rotate so the "+name+", which is in place, is at the back")
	for range 2 {
		if b.State().IsSolved() {
			return
		}
		b.Use(uPerm)
	}
	if !b.State().IsSolved() {
		panic("cube3x3: the U-perm did not put the yellow edges in place")
	}
}
