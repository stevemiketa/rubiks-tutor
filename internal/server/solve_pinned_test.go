package server_test

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

// pinnedSolutions holds 3×3 Solutions recorded from POST /api/solve before
// the Method moved onto the shared Stage package (#55): a full Solve from a
// Scramble, one whose Move history has middle-Layer Turns and Puzzle rotations,
// two that start later in the Method, and a solved Cube. Moving the Method
// around must not change a Stage, Move, note, Algorithm card or Piece of
// them. A deliberate change to the Method changes them, and then this file
// is rewritten from the new responses.
const pinnedSolutions = "testdata/solutions.json"

func TestSolveGivesThePinnedSolutions(t *testing.T) {
	raw, err := os.ReadFile(pinnedSolutions)
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Scramble string `json:"scramble"`
		Moves    string `json:"moves"`
		Solution any    `json:"solution"`
	}
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatalf("%s: %v", pinnedSolutions, err)
	}
	if len(cases) == 0 {
		t.Fatalf("%s has no cases", pinnedSolutions)
	}

	h := newTestServer(t)
	for _, tc := range cases {
		res := post(t, h, "/api/solve", solveBody(t, tc.Scramble, tc.Moves))
		var got any
		if err := json.Unmarshal([]byte(body(t, res)), &got); err != nil {
			t.Fatalf("solving %q then %q: %v", tc.Scramble, tc.Moves, err)
		}
		if !reflect.DeepEqual(got, tc.Solution) {
			gotJSON, _ := json.Marshal(got)
			wantJSON, _ := json.Marshal(tc.Solution)
			t.Errorf("solving %q then %q:\ngot  %s\nwant %s", tc.Scramble, tc.Moves, gotJSON, wantJSON)
		}
	}
}
