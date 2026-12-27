// Package puzzles is the registry of the Puzzles Cubular teaches, by id
// (ADR 0005). Each id, such as "3x3", is the same string as the type of a
// solve request and a Snapshot, and the route /app/<id>. The server reaches
// every Puzzle's definition and Method through here, so no code outside a
// Puzzle's own module checks which Puzzle it is handling.
//
// The Puzzle modules are under this directory, one package each, such as
// internal/puzzles/cube3x3. Puzzles share components, never each other's
// modules (ADR 0006): no module imports another's, which a test here checks,
// and code more than one Puzzle uses lives outside this directory, in a
// shared component such as internal/cube.
package puzzles

import (
	"fmt"

	"github.com/stevemiketa/rubiks-tutor/internal/engine"
	"github.com/stevemiketa/rubiks-tutor/internal/puzzles/cube2x2"
	"github.com/stevemiketa/rubiks-tutor/internal/puzzles/cube3x3"
	"github.com/stevemiketa/rubiks-tutor/internal/puzzles/cube4x4"
	"github.com/stevemiketa/rubiks-tutor/internal/stage"
)

// Puzzle is one registered Puzzle, as its module gives it.
type Puzzle struct {
	// Puzzle is the Puzzle's definition on the shared engine, which names
	// it, parses and prints its Moves and makes its States.
	*engine.Puzzle
	// Method gives the Solution for one of the Puzzle's States.
	Method Method
	// InScramble reports whether a Scramble may hold m, one of the
	// Puzzle's Moves. A Snapshot whose Scramble holds any other Move is
	// invalid.
	InScramble func(m engine.Move) bool
}

// Method is a Puzzle's Method as the registry reaches it. A [stage.Method]
// on the Puzzle's Moves is one.
type Method interface {
	// Solve returns the Solution for s, a State of the Method's Puzzle.
	Solve(s engine.State) stage.Solution
}

// registered lists every Puzzle. The first is the one a solve request or a
// Snapshot with no type is for, so that every share link made before
// Puzzles had types still opens as the 3×3.
var registered = []Puzzle{
	{Puzzle: cube3x3.Puzzle(), Method: cube3x3.Method(), InScramble: cube3x3.InScramble},
	{Puzzle: cube2x2.Puzzle(), Method: cube2x2.Method(), InScramble: cube2x2.InScramble},
	{Puzzle: cube4x4.Puzzle(), Method: cube4x4.Method(), InScramble: cube4x4.InScramble},
}

// byID is registered by id.
var byID = func() map[string]Puzzle {
	byID := map[string]Puzzle{}
	for _, p := range registered {
		if _, ok := byID[p.ID()]; ok || p.ID() == "" {
			panic(fmt.Sprintf("puzzles: Puzzle id %q is empty or registered twice", p.ID()))
		}
		byID[p.ID()] = p
	}
	return byID
}()

// IDs returns every registered Puzzle's id, in registry order.
func IDs() []string {
	ids := make([]string, len(registered))
	for i, p := range registered {
		ids[i] = p.ID()
	}
	return ids
}

// Default returns the Puzzle a solve request or Snapshot with no type is
// for: the 3×3, the first registered.
func Default() Puzzle { return registered[0] }

// Lookup returns the Puzzle with the given id, and whether there is one.
// The empty id is the [Default], so a solve request or Snapshot with no
// type is a 3×3.
func Lookup(id string) (Puzzle, bool) {
	if id == "" {
		return Default(), true
	}
	p, ok := byID[id]
	return p, ok
}
