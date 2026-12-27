package server_test

import "testing"

// pinnedSolutions holds golden Solutions picked by hand (see
// solve_golden_test.go). The first five are 3×3 Solutions recorded from POST
// /api/solve before the Method moved onto the shared Stage package (#55): a
// full Solve from a Scramble, one whose Move history has middle-Layer Turns
// and Puzzle rotations, two that start later in the Method, and a solved
// Cube. The last two are 4×4 Scrambles the tutor could make, following its
// Scramble rules, with no Moves after them: one that needs both Parities,
// and one that needs neither. Each case's type names its Puzzle; a missing
// type is the 3×3, so the first five have none. Moving a Method around must
// not change a Stage, Move, note, Algorithm card or Piece of them. A
// deliberate change to the Method changes them, and then this file is
// rewritten from the new responses with -update-golden.
const pinnedSolutions = "testdata/solutions.json"

func TestSolveGivesThePinnedSolutions(t *testing.T) {
	h := newTestServer(t)
	cases := readGoldens(t, pinnedSolutions)
	if *updateGolden {
		writeGoldens(t, h, pinnedSolutions, cases, false)
		return
	}
	checkGoldens(t, h, pinnedSolutions, cases)
}

func TestThePinned4x4sNeedBothParitiesAndNeither(t *testing.T) {
	// The first pinned 4×4 needs both Parities, so both parity Stages have
	// Moves; the second needs neither, so both have none. Either way the
	// Solution has all 14 Stages, and solves it.
	h := newTestServer(t)
	var cases []solveCase
	for _, c := range readGoldens(t, pinnedSolutions) {
		if c.puzzle() == "4x4" {
			cases = append(cases, c)
		}
	}
	if len(cases) != 2 {
		t.Fatalf("%s pins %d 4×4s, want 2", pinnedSolutions, len(cases))
	}
	for i, needs := range []bool{true, false} {
		c := cases[i]
		s := solveTyped(t, h, c.Scramble, c.Moves, "4x4")
		check4x4Solution(t, c.Scramble, c.Moves, s)
		if len(s.Stages) != len(method4x4) {
			t.Errorf("solving the 4×4 %q then %q: got Stages %v, want all %d", c.Scramble, c.Moves, stageIDs(s), len(method4x4))
		}
		for _, st := range s.Stages {
			if st.ID != "edge-flip-parity" && st.ID != "edge-swap-parity" {
				continue
			}
			if has := st.Moves != ""; has != needs {
				t.Errorf("solving the 4×4 %q then %q: Stage %s has the Moves %q, want Moves: %v", c.Scramble, c.Moves, st.ID, st.Moves, needs)
			}
		}
	}
}
