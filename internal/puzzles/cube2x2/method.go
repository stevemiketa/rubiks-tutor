package cube2x2

import (
	"slices"

	"github.com/stevemiketa/rubiks-tutor/internal/engine"
	"github.com/stevemiketa/rubiks-tutor/internal/stage"
)

// method is the 2×2's beginner's layer-by-layer Method, in order.
var method = stage.Method{whiteCorners, yellowFace, yellowCorners}

// Method returns the 2×2's Method (ADR 0001): the beginner's layer-by-layer
// Method in three Stages, on the shared Stage machinery in internal/stage.
// Its Solve takes a State of Puzzle().
func Method() stage.Method { return slices.Clone(method) }

// algorithm returns one of the Method's Algorithms, written in the 2×2's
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

// rotate appends the Puzzle rotations that by gives for face f, such as up's
// that turn it to the top, each with a note that ends by saying what they
// are for, such as "the white face is on the bottom".
func rotate(b *stage.Builder, by [6][]engine.Move, f int, what string) {
	for _, m := range by[f] {
		note := "rotate the Cube so " + what
		if m.Angle() == 180 {
			note = "turn the Cube over so " + what
		}
		b.Move(m, note)
	}
}

// up and down give, for each face, the Puzzle rotation that turns it to the
// top or to the bottom.
var (
	up   = rotationsFrom([6]string{faceU: "", faceD: "x2", faceF: "x", faceB: "x'", faceR: "z'", faceL: "z"})
	down = rotationsFrom([6]string{faceU: "x2", faceD: "", faceF: "x'", faceB: "x", faceR: "z", faceL: "z'"})
)

func rotationsFrom(notation [6]string) [6][]engine.Move {
	var from [6][]engine.Move
	for f, n := range notation {
		from[f] = puzzle.MustParseMoves(n)
	}
	return from
}
