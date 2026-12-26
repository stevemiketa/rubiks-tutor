package solver

import (
	"github.com/stevemiketa/rubiks-tutor/internal/cube"
)

// The Pocket Cube's last-layer Stages, as the 3×3's Stages 5 and 6 are. Each
// starts with white on the bottom, so the yellow layer is on top. Each repeats
// one Algorithm, setting it up with Turns of the top or rotations about y,
// until its goal holds; the Algorithms change only the top layer. The phantom
// edges never move, so the middle layer and the yellow cross are always done.

// yellowCornerNames names the last layer's corners.
var yellowCornerNames = pieceNamesWhere(func(p cube.Piece) bool { return p.IsCorner() && p.Has(cube.Yellow) })

// lastLayerFinished returns a Stage's finished check for a last-layer Stage:
// with white turned to the bottom, the first two layers are done and done
// holds for the top.
func lastLayerFinished(done func(cube.Cube) bool) func(cube.Cube) bool {
	return func(c cube.Cube) bool {
		c = c.Apply(whiteRotations(c, whiteDownFrom)...)
		return firstTwoLayersOnBottom(c) && done(c)
	}
}

// firstTwoLayersOnBottom reports whether every Piece of the bottom and middle
// layers is in place.
func firstTwoLayersOnBottom(c cube.Cube) bool {
	return allInPlace(c, func(s cube.Slot) bool { return s.Position[1] <= 0 })
}

var (
	topEdges   = []cube.Slot{slotUF, slotUR, slotUB, slotUL}
	topCorners = []cube.Slot{slotUFR, slotUFL, slotUBR, slotUBL}
)

// yellowUp reports whether each of these top Slots has yellow facing up.
func yellowUp(c cube.Cube, slots ...cube.Slot) bool { return countYellowUp(c, slots) == len(slots) }

// countYellowUp counts the top Slots among slots that have yellow facing up.
func countYellowUp(c cube.Cube, slots []cube.Slot) int {
	n := 0
	for _, s := range slots {
		if c[s.Stickers[0]] == cube.Yellow {
			n++
		}
	}
	return n
}

func yellowCrossOnTop(c cube.Cube) bool { return yellowUp(c, topEdges...) }

// Stage 5, the yellow face. It counts the top corners with yellow facing up.
// With one, it turns the top so that corner is at front-left; with none, so
// the front-left corner has yellow facing left; with two, so the front-left
// corner has yellow facing the front. Then it does Sune, and looks again,
// until all four face up.
var yellowFace = stageSpec{
	id:       "yellow-face",
	name:     "Yellow face",
	goal:     "Twist the top corners until the whole top is yellow.",
	pieces:   yellowCornerNames,
	finished: lastLayerFinished(yellowFaceOnTop),
	solve:    solveYellowFace,
}

var sune = newAlgorithm("Sune", "R U R' U R U2 R'")

func yellowFaceOnTop(c cube.Cube) bool { return yellowCrossOnTop(c) && yellowUp(c, topCorners...) }

// frontLeftYellowOn reports whether the front-left corner's yellow Sticker
// is on face f.
func frontLeftYellowOn(c cube.Cube, f cube.Face) bool {
	for _, st := range slotUFL.Stickers {
		if st.Face() == f {
			return c[st] == cube.Yellow
		}
	}
	return false
}

func solveYellowFace(b *builder) {
	putWhiteOnBottom(b)
	for range 3 {
		c := b.cube
		if yellowFaceOnTop(c) {
			return
		}
		switch countYellowUp(c, topCorners) {
		case 1:
			b.setUp('U', func(c cube.Cube) bool { return frontLeftYellowOn(c, cube.U) },
				"turn the top so the one corner with yellow on top is at front-left")
		case 0:
			b.setUp('U', func(c cube.Cube) bool { return frontLeftYellowOn(c, cube.L) },
				"turn the top so the front-left corner has yellow facing left")
		default:
			b.setUp('U', func(c cube.Cube) bool { return frontLeftYellowOn(c, cube.F) },
				"turn the top so the front-left corner has yellow facing the front")
		}
		b.use(sune)
	}
	if !yellowFaceOnTop(b.cube) {
		panic("solver: Sune did not make the yellow face")
	}
}

// Stage 6, the yellow corners. If a Turn of the top puts every top corner in
// place, it does that. Otherwise, if a Turn puts exactly one in place, it
// does that Turn (the one that needs fewer A-perms, if two do), rotates the
// Cube about y so that corner is at front-left, where the A-perm leaves it,
// and repeats the A-perm, which moves the other three round, until they are
// in place too. If no Turn puts exactly one in place, it does the A-perm
// first, from where it is, and looks again.
var yellowCorners = stageSpec{
	id:       "yellow-corners",
	name:     "Yellow corners",
	goal:     "Move the top corners to their correct spots.",
	pieces:   yellowCornerNames,
	finished: lastLayerFinished(func(c cube.Cube) bool { return yellowFaceOnTop(c) && topInPlace(c, topCorners) == 4 }),
	solve:    solveYellowCorners,
}

var aPerm = newAlgorithm("A-perm", "R' F R' B2 R F' R' B2 R2")

// topTurns are the ways to turn the top: not at all, a clockwise, a
// counterclockwise or a half Turn, in the order setUp tries them.
var topTurns = [][]cube.Move{nil, cube.MustParseMoves("U"), cube.MustParseMoves("U'"), cube.MustParseMoves("U2")}

// topInPlace counts the Pieces in these top Slots that are in place.
func topInPlace(c cube.Cube, slots []cube.Slot) int {
	n := 0
	for _, s := range slots {
		if c.InPlace(s) {
			n++
		}
	}
	return n
}

func solveYellowCorners(b *builder) {
	putWhiteOnBottom(b)
	allInPlace := func(c cube.Cube) bool { return topInPlace(c, topCorners) == 4 }
	for range 2 {
		var oneInPlace [][]cube.Move
		for _, turn := range topTurns {
			switch topInPlace(b.cube.Apply(turn...), topCorners) {
			case 4:
				b.setUp('U', allInPlace, "turn the top so the yellow corners are in place")
				return
			case 1:
				oneInPlace = append(oneInPlace, turn)
			}
		}
		if len(oneInPlace) > 0 {
			cycleCorners(b, oneInPlace[cheapest(b, oneInPlace, cycleCorners)])
			return
		}
		b.use(aPerm)
	}
	panic("solver: the A-perm did not put a yellow corner in place")
}

// cycleCorners turns the top by turn, which puts exactly one top corner in
// place, rotates the Cube so that corner is at front-left, and repeats the
// A-perm until the other three are in place.
func cycleCorners(b *builder, turn []cube.Move) {
	c := b.cube.Apply(turn...)
	var name string
	for _, s := range topCorners {
		if c.InPlace(s) {
			name, _ = c.PieceAt(s.Name)
		}
	}
	for _, m := range turn {
		b.move(m, "turn the top so the "+name+" is in place")
	}
	b.setUp('y', func(c cube.Cube) bool { p, _ := c.PieceAt(slotUFL.Name); return p == name },
		"rotate so the "+name+", which is in place, is at front-left")
	for range 2 {
		if topInPlace(b.cube, topCorners) == 4 {
			return
		}
		b.use(aPerm)
	}
	if topInPlace(b.cube, topCorners) != 4 {
		panic("solver: the A-perm did not put the yellow corners in place")
	}
}
