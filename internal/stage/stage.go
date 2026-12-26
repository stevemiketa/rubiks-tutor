// Package stage is the Stage machinery every Puzzle's Method is built on
// (ADR 0001, ADR 0005). A Method is a list of Stages, each with a goal. Its
// Solution lists the Stages that solve a particular Puzzle, each with its
// Moves (with short notes), the Algorithms it uses and the Pieces it works
// on.
//
// Solving runs the Method's Stages in order as a pipeline. Each Stage starts
// from the State the earlier ones leave and appends its Moves through a
// Builder. A Stage is skipped only if it and every earlier Stage are already
// finished. The same State always gets the same Solution.
//
// The package knows no Puzzle. A Puzzle's module writes its Method with the
// Moves and Pieces of its own definition on the shared engine: [MovesOf]
// gives its Stages the Moves to set up with, and [Pieces] finds its Pieces
// and Slots on a State. What "in place" means is each Method's own.
package stage

import "github.com/stevemiketa/rubiks-tutor/internal/engine"

// Method is a Puzzle's Method: its Stages, in order.
type Method []Spec

// Spec is one Stage of a Method: what it is, how to tell it is finished, and
// how to do it.
type Spec struct {
	ID   string // stable, in kebab case
	Name string // in sentence case
	Goal string // one sentence
	// Pieces names the Pieces the Stage works on, as the Puzzle's
	// definition names them.
	Pieces []string
	// Finished reports whether the Stage's goal already holds, wherever the
	// Puzzle is turned to face. Solve skips a finished Stage if every
	// earlier one is finished too.
	Finished func(engine.State) bool
	// Solve appends the Stage's Moves to b, starting from b.State(), and
	// leaves b.State() with the Stage's goal met.
	Solve func(b *Builder)
}

// Solution is what a Method's Solve returns: either Solved, or the Stages
// that solve the Puzzle, in Method order.
type Solution struct {
	// Solved reports that the Puzzle was already solved; Stages is then nil.
	Solved bool
	Stages []Stage
}

// Stage is one Stage of a Method as it applies to a particular State.
type Stage struct {
	ID, Name, Goal string // as the Stage's Spec gives them
	// Moves are the Stage's Moves in order, starting from the State the
	// earlier Stages leave.
	Moves []SolutionMove
	// Algorithms lists each use of an Algorithm, in the order they occur.
	Algorithms []AlgorithmUse
	// Pieces names the Pieces the Stage works on, as its Spec does.
	Pieces []string
}

// SolutionMove is one Move of a Stage, with a short note when it isn't part
// of an Algorithm, saying what it is for.
type SolutionMove struct {
	Move engine.Move
	Note string // empty for no note
}

// AlgorithmUse is one use of a named Algorithm within a Stage: its Moves are
// the Stage's Moves[Start : Start+len(Moves)].
type AlgorithmUse struct {
	Name  string
	Moves []engine.Move
	Start int
}

// Solve returns the Solution for State s: none if s is solved, and otherwise
// the Method's Stages from the first one that isn't finished.
func (m Method) Solve(s engine.State) Solution {
	if s.IsSolved() {
		return Solution{Solved: true}
	}
	stages := []Stage{}
	for _, spec := range m {
		if len(stages) == 0 && spec.Finished(s) {
			continue
		}
		b := &Builder{state: s, algorithms: []AlgorithmUse{}}
		spec.Solve(b)
		stages = append(stages, Stage{
			ID:         spec.ID,
			Name:       spec.Name,
			Goal:       spec.Goal,
			Moves:      b.moves,
			Algorithms: b.algorithms,
			Pieces:     append([]string{}, spec.Pieces...),
		})
		s = b.state
	}
	return Solution{Stages: stages}
}
