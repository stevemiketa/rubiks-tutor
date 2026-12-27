package server_test

import "testing"

// pinnedSolutions holds golden Solutions picked by hand (see
// solve_golden_test.go). The first five are 3×3 Solutions recorded from POST
// /api/solve before the Method moved onto the shared Stage package (#55): a
// full Solve from a Scramble, one whose Move history has middle-Layer Turns
// and Puzzle rotations, two that start later in the Method, and a solved
// Cube. Each case's type names its Puzzle; a missing type is the 3×3, so
// those five have none. Moving a Method around must not change a Stage,
// Move, note, Algorithm card or Piece of them. A deliberate change to the
// Method changes them, and then this file is rewritten from the new
// responses with -update-golden.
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
