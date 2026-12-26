package solver

import (
	"fmt"
	"slices"

	"github.com/stevemiketa/rubiks-tutor/internal/cube"
	"github.com/stevemiketa/rubiks-tutor/internal/engine"
	"github.com/stevemiketa/rubiks-tutor/internal/puzzles/cube3x3"
	"github.com/stevemiketa/rubiks-tutor/internal/stage"
)

// This file is the corners-only 2×2 as the Puzzle registry
// (internal/puzzles) reaches it, until #57 gives the 2×2 a module of its
// own and the registry's 2x2 entry points there instead.

// puzzle is the corners-only 2×2 on the shared engine. It is the 3×3's
// definition with each Layer cut to its corner Pieces and the Layers left
// with none, the middle ones, dropped along with their Moves. So a face
// Turn moves only the corners, and a Puzzle rotation moves every Sticker,
// the frozen edges and centers too: the Moves the corners-only Solve
// expects.
var puzzle = func() *engine.Puzzle {
	def := cube3x3.Definition()
	def.ID = "2x2"
	isCorner := func(piece int) bool { return len(def.Pieces[piece].Stickers) == 3 }
	kept := map[string]bool{}
	var layers []engine.Layer
	for _, l := range def.Layers {
		l.Pieces = slices.DeleteFunc(l.Pieces, func(piece int) bool { return !isCorner(piece) })
		if len(l.Pieces) > 0 {
			layers = append(layers, l)
			kept[l.Name] = true
		}
	}
	def.Layers = layers
	def.Moves = slices.DeleteFunc(def.Moves, func(m engine.MoveDef) bool { return m.Layer != "" && !kept[m.Layer] })
	p, err := engine.New(def)
	if err != nil {
		panic(err)
	}
	return p
}()

// Puzzle returns the corners-only 2×2 on the shared engine. Its Moves are
// the 3×3's face Turns and Puzzle rotations, by the same names, and its
// Stickers and colors are the 3×3's, so the cube model reads its States.
func Puzzle() *engine.Puzzle { return puzzle }

// InScramble reports whether a Scramble of the corners-only 2×2 may hold m,
// one of [Puzzle]'s Moves: any Turn, since its only Layers are the outer
// ones, and never a Puzzle rotation.
func InScramble(m engine.Move) bool { return !m.IsRotation() }

// Method is the corners-only 2×2's Method on States of [Puzzle]: the three
// corner Stages of the 3×3's Method, solved over the cube model as PR #45
// solved them. Its Solutions hold no Puzzle rotation.
type Method struct{}

// Solve returns the Solution for s, a State of [Puzzle].
func (Method) Solve(s engine.State) stage.Solution {
	var c cube.Cube
	for i := range c {
		c[i] = cube.Color(s.Color(i))
	}
	solution := Solve(c)
	if solution.Solved {
		return stage.Solution{Solved: true}
	}
	stages := make([]stage.Stage, len(solution.Stages))
	for i, st := range solution.Stages {
		var moves []stage.SolutionMove
		for _, m := range st.Moves {
			moves = append(moves, stage.SolutionMove{Move: puzzleMove(m.Move), Note: m.Note})
		}
		algorithms := make([]stage.AlgorithmUse, len(st.Algorithms))
		for j, a := range st.Algorithms {
			algorithms[j] = stage.AlgorithmUse{Name: a.Name, Start: a.Start}
			for _, m := range a.Moves {
				algorithms[j].Moves = append(algorithms[j].Moves, puzzleMove(m))
			}
		}
		stages[i] = stage.Stage{
			ID:         st.ID,
			Name:       st.Name,
			Goal:       st.Goal,
			Moves:      moves,
			Algorithms: algorithms,
			Pieces:     st.Pieces,
		}
	}
	return stage.Solution{Stages: stages}
}

// puzzleMove is the cube model's Move m as a Move of [Puzzle], which names
// its Moves the same way.
func puzzleMove(m cube.Move) engine.Move {
	pm, err := puzzle.ParseMove(m.String())
	if err != nil {
		panic(fmt.Sprintf("solver: the corners-only 2×2 has no Move %v", m))
	}
	return pm
}
