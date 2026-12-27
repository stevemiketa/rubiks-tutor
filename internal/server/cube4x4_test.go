package server_test

import (
	"slices"
	"testing"

	"github.com/stevemiketa/rubiks-tutor/internal/engine"
	"github.com/stevemiketa/rubiks-tutor/internal/puzzles/cube4x4"
	"github.com/stevemiketa/rubiks-tutor/internal/puzzles/cube4x4/cube4x4test"
)

// The 4×4 as the solver tests read it. What they know of its Method, each
// Stage's goal, setup Moves and Algorithms, is what the 4×4 module's own
// tests know (internal/puzzles/cube4x4/cube4x4test), read straight from its
// definition on the engine, so the checks don't share the Method's own
// helpers. Here they are checked on what reaches the client.

var the4x4 = cube4x4.Puzzle()

// method4x4 is the 4×4's Method, Reduction, in its 14 Stages.
var method4x4 = cube4x4test.Method

// fourByFourAfter returns the 4×4 after these Moves, in its notation, from
// solved.
func fourByFourAfter(notation string) engine.State {
	return the4x4.Solved().Apply(the4x4.MustParseMoves(notation)...)
}

// check4x4Solution checks a 4×4's Solution against its Method, as
// checkSolution does the 3×3's: the Method's Stages in order from the first
// one that isn't finished, each goal met at the end of its Stage, the
// Stage's own Algorithms where they say they are, the 4×4 turned the way the
// Stage wants it after its opening rotations, only the Stage's setup Moves
// outside its Algorithms, and a note on each of those.
func check4x4Solution(t *testing.T, scramble, history string, s solutionBody) {
	t.Helper()
	c := fourByFourAfter(scramble + " " + history)
	input := "solving the 4×4 " + quote(scramble) + " then " + quote(history)
	if s.Solved != c.IsSolved() {
		t.Errorf("%s: solved=%v for a 4×4 that is %v", input, s.Solved, c)
	}
	if s.Solved && s.Stages != nil {
		t.Errorf("%s: a solved 4×4 got Stages %v", input, stageIDs(s))
	}
	if !s.Solved && s.Stages == nil {
		t.Errorf("%s: an unsolved 4×4 got no Stages list", input)
	}

	// A Stage is skipped only if it and every earlier Stage are finished.
	if !s.Solved {
		first := slices.IndexFunc(method4x4, func(st cube4x4test.Stage) bool { return !cube4x4test.FinishedAnywhere(st, c) })
		if first < 0 {
			first = len(method4x4)
		}
		want := []string{}
		for _, st := range method4x4[first:] {
			want = append(want, st.ID)
		}
		if got := stageIDs(s); !slices.Equal(got, want) {
			t.Errorf("%s: got Stages %v, want %v", input, got, want)
		}
	}

	for _, st := range s.Stages {
		i := cube4x4test.StageIndex(st.ID)
		if i < 0 {
			t.Errorf("%s: unknown Stage %q", input, st.ID)
			return
		}
		want := method4x4[i]
		moves, err := the4x4.ParseMoves(st.Moves)
		if err != nil {
			t.Errorf("%s: Stage %s: Moves %q: %v", input, st.ID, st.Moves, err)
			return
		}

		inAlgorithm := make([]bool, len(moves))
		for _, a := range st.Algorithms {
			notation, err := the4x4.ParseMoves(a.Notation)
			if err != nil || a.Start < 0 || a.Length != len(notation) || a.Start+a.Length > len(moves) ||
				!slices.Equal(moves[a.Start:a.Start+a.Length], notation) {
				t.Errorf("%s: Stage %s: Algorithm %+v does not match its Moves %q", input, st.ID, a, st.Moves)
				continue
			}
			if want.Algorithms[a.Name] != a.Notation {
				t.Errorf("%s: Stage %s uses Algorithm %q %q, which isn't one of its own", input, st.ID, a.Name, a.Notation)
			}
			for j := range a.Length {
				inAlgorithm[a.Start+j] = true
			}
		}

		j := 0
		for j < len(moves) && moves[j].IsRotation() && !inAlgorithm[j] {
			j++
		}
		if opened := c.Apply(moves[:j]...); !want.Opened(opened) {
			t.Errorf("%s: Stage %s: its opening rotations in %q don't turn the 4×4 the way it wants: %v", input, st.ID, st.Moves, opened)
		}
		// A Stage that earlier ones happen to finish does nothing, apart
		// from the rotations that turn the 4×4 the way it wants.
		if cube4x4test.FinishedAnywhere(want, c) && len(moves) > j {
			t.Errorf("%s: Stage %s is finished at its start, yet has the Moves %q", input, st.ID, st.Moves)
		}
		for ; j < len(moves); j++ {
			if m := moves[j]; !inAlgorithm[j] && !slices.Contains(want.Setup, m.Layer()+m.Rotation()) {
				t.Errorf("%s: Stage %s: Move %d (%v) of %q is outside its Algorithms and isn't one of its setup Moves", input, st.ID, j, m, st.Moves)
			}
		}
		noted := make([]bool, len(moves))
		for j, n := range st.Notes {
			if n.At < 0 || n.At >= len(moves) || (j > 0 && n.At <= st.Notes[j-1].At) || n.Text == "" {
				t.Errorf("%s: Stage %s: bad note %+v for Moves %q", input, st.ID, n, st.Moves)
				continue
			}
			noted[n.At] = true
		}
		for j := range moves {
			if !inAlgorithm[j] && !noted[j] {
				t.Errorf("%s: Stage %s: Move %d (%v) is outside any Algorithm and has no note", input, st.ID, j, moves[j])
			}
		}

		c = c.Apply(moves...)
		if !want.Goal(c) {
			t.Errorf("%s: the goal of Stage %s does not hold at its end: %v", input, st.ID, c)
		}
	}

	if !c.IsSolved() {
		t.Errorf("%s: applying the Solution's Stages %v leaves the 4×4 unsolved: %v", input, stageIDs(s), c)
	}
}
