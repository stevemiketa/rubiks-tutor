package stage

import (
	"slices"

	"github.com/stevemiketa/rubiks-tutor/internal/engine"
)

// Builder collects one Stage's Moves while tracking the State they produce.
// A Stage's Solve gets one from Method.Solve.
type Builder struct {
	state      engine.State
	moves      []SolutionMove
	algorithms []AlgorithmUse
}

// State returns the State the Stage's Moves so far produce.
func (b *Builder) State() engine.State { return b.state }

// Move appends a Move that isn't part of an Algorithm, with its note.
func (b *Builder) Move(m engine.Move, note string) {
	b.moves = append(b.moves, SolutionMove{Move: m, Note: note})
	b.state = b.state.Apply(m)
}

// Algorithm is one of a Method's named Algorithms: a sequence of Moves a
// learner memorizes and uses within a Stage.
type Algorithm struct {
	Name  string
	Moves []engine.Move
}

// Use appends one use of an Algorithm: its Moves, which get no notes, and a
// record of where in the Stage's Moves they start.
func (b *Builder) Use(a Algorithm) {
	start := len(b.moves)
	for _, m := range a.Moves {
		b.moves = append(b.moves, SolutionMove{Move: m})
	}
	b.state = b.state.Apply(a.Moves...)
	b.algorithms = append(b.algorithms, AlgorithmUse{Name: a.Name, Moves: slices.Clone(a.Moves), Start: start})
}

// SetUp appends the first of candidates, if any, that makes ready hold, with
// its note: none if ready already holds, and otherwise each candidate in
// turn, tried from the current State. Stages set up their Algorithms with
// it, trying the Moves of one Layer or Puzzle rotation. It panics if none of
// the candidates works.
func (b *Builder) SetUp(candidates []engine.Move, ready func(engine.State) bool, note string) {
	if ready(b.state) {
		return
	}
	for _, m := range candidates {
		if ready(b.state.Apply(m)) {
			b.Move(m, note)
			return
		}
	}
	panic("stage: none of " + engine.FormatMoves(candidates) + " sets up " + note)
}

// Cheapest returns the index of the item for which do appends the fewest
// Moves, starting from b.State(), or the first of them on a tie; it returns
// -1 for no items. Each item is tried on a Builder of its own, so b is left
// as it was. Stages use it to do the easiest Piece next.
func Cheapest[T any](b *Builder, items []T, do func(*Builder, T)) int {
	best, bestCost := -1, 0
	for i, item := range items {
		trial := &Builder{state: b.state}
		do(trial, item)
		if cost := len(trial.moves); best < 0 || cost < bestCost {
			best, bestCost = i, cost
		}
	}
	return best
}
