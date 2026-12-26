package cube3x3_test

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/stevemiketa/rubiks-tutor/internal/engine"
	"github.com/stevemiketa/rubiks-tutor/internal/puzzles/cube3x3"
	"github.com/stevemiketa/rubiks-tutor/internal/stage"
)

// The Method's Stages in order. The server's Solve tests check each Stage's
// goal and notes; this checks the Method on its own, through the module.
var stageIDs = []string{"white-cross", "white-corners", "middle-edges", "yellow-cross", "yellow-face", "yellow-corners", "yellow-edges"}

func TestTheMethodSolvesSeededScrambles(t *testing.T) {
	p := cube3x3.Puzzle()
	var outerTurns, everyMove []engine.Move
	for _, m := range p.Moves() {
		everyMove = append(everyMove, m)
		if slices.Contains([]string{"R", "L", "U", "D", "F", "B"}, m.Layer()) {
			outerTurns = append(outerTurns, m)
		}
	}
	pick := func(r *rand.Rand, from []engine.Move, n int) []engine.Move {
		ms := make([]engine.Move, n)
		for i := range ms {
			ms[i] = from[r.IntN(len(from))]
		}
		return ms
	}

	r := rand.New(rand.NewPCG(2026, 55))
	for range 200 {
		// A Scramble, then Moves of every kind, so the Cube faces any way.
		moves := slices.Concat(pick(r, outerTurns, 25), pick(r, everyMove, r.IntN(20)))
		input := "solving " + engine.FormatMoves(moves)
		s := p.Solved().Apply(moves...)
		sol := cube3x3.Method().Solve(s)
		if sol.Solved != s.IsSolved() {
			t.Fatalf("%s: solved=%v", input, sol.Solved)
		}

		var ids []string
		for _, st := range sol.Stages {
			ids = append(ids, st.ID)
			for _, a := range st.Algorithms {
				if end := a.Start + len(a.Moves); a.Start < 0 || end > len(st.Moves) || !slices.Equal(moveSeq(st.Moves[a.Start:end]), a.Moves) {
					t.Errorf("%s: Stage %s: Algorithm %s is not at Move %d", input, st.ID, a.Name, a.Start)
				}
			}
			s = s.Apply(moveSeq(st.Moves)...)
		}
		if len(ids) > 0 && !slices.Equal(ids, stageIDs[len(stageIDs)-len(ids):]) {
			t.Errorf("%s: got Stages %v, want the last of %v", input, ids, stageIDs)
		}
		if !s.IsSolved() {
			t.Errorf("%s: the Solution's Stages %v leave the Cube unsolved: %v", input, ids, s)
		}
	}
}

func moveSeq(ms []stage.SolutionMove) []engine.Move {
	seq := make([]engine.Move, len(ms))
	for i, m := range ms {
		seq[i] = m.Move
	}
	return seq
}
