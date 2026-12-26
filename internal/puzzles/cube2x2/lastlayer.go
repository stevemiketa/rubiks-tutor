package cube2x2

import (
	"github.com/stevemiketa/rubiks-tutor/internal/engine"
	"github.com/stevemiketa/rubiks-tutor/internal/stage"
)

// Stages 2 and 3, the last layer. Each starts with the white face on the
// bottom, so the yellow layer is on top. Each repeats one Algorithm, setting
// it up with Turns of the top or rotations about y, until its goal holds.
// The Algorithms change only the top layer, so the white layer stays done,
// and every Piece belongs where the frame it gives says.

// yellowCornerNames names the last layer's Pieces.
var yellowCornerNames = pieces.NamesWhere(func(p stage.Piece[color]) bool { return p.Has(yellow) })

// lastLayerFinished returns a Stage's finished check for a last-layer Stage:
// the white layer is done, and with it turned to the bottom, done holds for
// the top.
func lastLayerFinished(done func(engine.State) bool) func(engine.State) bool {
	return func(st engine.State) bool {
		fr, ok := whiteLayer(st)
		return ok && done(st.Apply(down[fr.faceColored(white)]...))
	}
}

// putWhiteOnBottom appends the Puzzle rotations, if any, that bring the white
// face to the bottom: after Stage 1 it is the x2 that turns the Cube over.
func putWhiteOnBottom(b *stage.Builder) {
	fr, ok := whiteLayer(b.State())
	if !ok {
		panic("cube2x2: the white layer isn't done")
	}
	rotate(b, down, fr.faceColored(white), "the white face is on the bottom")
}

var topCorners = []stage.Slot{slotUFR, slotUFL, slotUBR, slotUBL}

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

// Stage 2, the yellow face. It counts the top corners with yellow facing up.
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

func yellowFaceOnTop(st engine.State) bool { return yellowUp(st, topCorners...) }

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
		panic("cube2x2: Sune did not make the yellow face")
	}
}

// Stage 3, the yellow corners. If a Turn of the top puts every top corner in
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

// topInPlace counts the Pieces in these top Slots that are in place, in the
// frame the white layer gives.
func topInPlace(st engine.State, top []stage.Slot) int {
	fr, _ := whiteLayer(st)
	n := 0
	for _, s := range top {
		if inPlace(st, fr, s) {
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
	panic("cube2x2: the A-perm did not put a yellow corner in place")
}

// cycleCorners turns the top by turn, which puts exactly one top corner in
// place, rotates the Cube so that corner is at front-left, and repeats the
// A-perm until the other three are in place.
func cycleCorners(b *stage.Builder, turn []engine.Move) {
	turned := b.State().Apply(turn...)
	var name string
	for _, s := range topCorners {
		if topInPlace(turned, []stage.Slot{s}) == 1 {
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
		panic("cube2x2: the A-perm did not put the yellow corners in place")
	}
}
