package cube3x3

import (
	"slices"

	"github.com/stevemiketa/rubiks-tutor/internal/engine"
	"github.com/stevemiketa/rubiks-tutor/internal/stage"
)

// method is the 3×3's beginner's layer-by-layer Method, in order.
var method = stage.Method{whiteCross, whiteCorners, middleEdges, yellowCross, yellowFace, yellowCorners, yellowEdges}

// Method returns the 3×3's Method (ADR 0001): the beginner's layer-by-layer
// Method in seven Stages, on the shared Stage machinery in internal/stage.
// Its Solve takes a State of Puzzle().
func Method() stage.Method { return slices.Clone(method) }

// algorithm returns one of the Method's Algorithms, written in the 3×3's
// notation.
func algorithm(name, notation string) stage.Algorithm {
	return stage.Algorithm{Name: name, Moves: puzzle.MustParseMoves(notation)}
}

// movesOf lists each Layer's and Puzzle rotation's Moves by its name, in the
// order the definition lists them: clockwise, counterclockwise, then half.
var movesOf = func() map[string][]engine.Move {
	byName := map[string][]engine.Move{}
	for _, m := range puzzle.Moves() {
		name := m.Layer()
		if m.IsRotation() {
			name = m.Rotation()
		}
		byName[name] = append(byName[name], m)
	}
	return byName
}()

// setUp appends the one Move of a Layer or Puzzle rotation, such as "y", if
// any, that makes ready hold: none, a clockwise, a counterclockwise or a
// half Move, the first that works. Stages set up their Algorithms with it.
func setUp(b *stage.Builder, layer string, ready func(engine.State) bool, note string) {
	b.SetUp(movesOf[layer], ready, note)
}

// putWhiteOnTop appends the Puzzle rotations, if any, that bring the white
// center to the top. Stages 1 and 2 start with it, so the first of them that
// isn't skipped turns white to the top.
func putWhiteOnTop(b *stage.Builder) { putWhite(b, whiteUpFrom, "on top") }

// putWhiteOnBottom appends the Puzzle rotations, if any, that bring the white
// center to the bottom. Stage 3 and later start with it: after Stage 2 it is
// the x2 that turns the Cube over.
func putWhiteOnBottom(b *stage.Builder) { putWhite(b, whiteDownFrom, "on the bottom") }

func putWhite(b *stage.Builder, from [6][]engine.Move, where string) {
	for _, m := range whiteRotations(b.State(), from) {
		note := "rotate the Cube so the white center is " + where
		if m.Angle() == 180 {
			note = "turn the Cube over so the white center is " + where
		}
		b.Move(m, note)
	}
}

// whiteUpRotations returns the Puzzle rotations that bring the white center
// from wherever it is to the top: none, or one of x, x', x2, z, z'.
func whiteUpRotations(st engine.State) []engine.Move { return whiteRotations(st, whiteUpFrom) }

// whiteRotations returns the Puzzle rotation that from gives for the face
// holding the white center.
func whiteRotations(st engine.State, from [6][]engine.Move) []engine.Move {
	for f := range from {
		if center(st, f) == white {
			return from[f]
		}
	}
	panic("cube3x3: the Cube has no white center")
}

// whiteUpFrom and whiteDownFrom give, for the face holding the white center,
// the Puzzle rotation that turns that face to the top or to the bottom.
var (
	whiteUpFrom   = rotationsFrom([6]string{faceU: "", faceD: "x2", faceF: "x", faceB: "x'", faceR: "z'", faceL: "z"})
	whiteDownFrom = rotationsFrom([6]string{faceU: "x2", faceD: "", faceF: "x'", faceB: "x", faceR: "z", faceL: "z'"})
)

func rotationsFrom(notation [6]string) [6][]engine.Move {
	var from [6][]engine.Move
	for f, n := range notation {
		from[f] = puzzle.MustParseMoves(n)
	}
	return from
}
