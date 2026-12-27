package server_test

import (
	"cmp"
	"encoding/json"
	"flag"
	"fmt"
	"maps"
	"math/rand/v2"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stevemiketa/rubiks-tutor/internal/engine"
	"github.com/stevemiketa/rubiks-tutor/internal/puzzles"
)

// Golden Solutions are Solutions recorded from POST /api/solve, which each
// Puzzle's Method must go on giving exactly: every Stage id, name and goal,
// Move, note, Algorithm and Piece. They were recorded before the 3×3's and
// 2×2's Methods moved onto the library of Stage components (ADR 0006), to
// show that the move changes none of their Solutions. There are two kinds:
//
//   - the pinned cases in testdata/solutions.json, picked by hand
//     (solve_pinned_test.go);
//   - the seeded cases in testdata/golden/<id>.json: 300 for each Puzzle,
//     from Scrambles made the way the Puzzle's module tests make them.
//
// A Solution that differs from its golden one fails, with the path to each
// difference. Only a deliberate change to a Method may change a golden
// Solution, and then the goldens are rewritten from the current Methods with
// the -update-golden flag, and the diff reviewed before it is committed:
//
//	go test ./internal/server -run 'Pinned|Golden' -update-golden
//
// That keeps each pinned case's request and makes the seeded ones afresh.
var updateGolden = flag.Bool("update-golden", false, "rewrite the golden Solutions in testdata from the current Methods")

// solveCase is one golden Solution: a solve request, and the POST /api/solve
// response body for it.
type solveCase struct {
	// Type is the Puzzle's id. A missing type is the 3×3, as in a solve
	// request.
	Type     string          `json:"type,omitempty"`
	Scramble string          `json:"scramble"`
	Moves    string          `json:"moves"`
	Solution json.RawMessage `json:"solution"`
}

func (c solveCase) puzzle() string { return cmp.Or(c.Type, "3x3") }

// solve returns the Solution POST /api/solve gives today for c's request.
func (c solveCase) solve(t *testing.T, h http.Handler) json.RawMessage {
	t.Helper()
	res := post(t, h, "/api/solve", solveBodyFor(t, c.Scramble, c.Moves, c.puzzle()))
	raw := body(t, res)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("solving the %s %q then %q: status %d: %s", c.puzzle(), c.Scramble, c.Moves, res.StatusCode, raw)
	}
	return json.RawMessage(raw)
}

const (
	// goldenSeed and goldenScrambles make the seeded cases: the seed the
	// module tests use, and how many Scrambles each Puzzle gets.
	goldenSeed      = 2026
	goldenScrambles = 300
)

// seededGoldens lists each Puzzle's seeded cases, made as its module tests
// make Scrambles: the PCG stream they use, and how many Turns their
// Scrambles have.
var seededGoldens = []struct {
	id            string
	stream        uint64
	scrambleTurns int
}{
	{"3x3", 55, 25}, // internal/puzzles/cube3x3: TestTheMethodSolvesSeededScrambles
	{"2x2", 57, 15}, // internal/puzzles/cube2x2: seeded
}

func TestSolveGivesTheGoldenSolutions(t *testing.T) {
	h := newTestServer(t)
	for _, g := range seededGoldens {
		t.Run(g.id, func(t *testing.T) {
			path := filepath.Join("testdata", "golden", g.id+".json")
			if *updateGolden {
				writeGoldens(t, h, path, seededCases(t, g.id, g.stream, g.scrambleTurns), true)
				return
			}
			cases := readGoldens(t, path)
			if len(cases) != goldenScrambles {
				t.Errorf("%s holds %d cases, want %d", path, len(cases), goldenScrambles)
			}
			checkGoldens(t, h, path, cases)
		})
	}
}

// seededCases returns goldenScrambles solve requests for the Puzzle id: from
// a PCG seeded with goldenSeed on stream, a Scramble of scrambleTurns random
// Turns it scrambles with, then up to 19 random Moves of any kind, so that
// it faces any way.
func seededCases(t *testing.T, id string, stream uint64, scrambleTurns int) []solveCase {
	t.Helper()
	p, ok := puzzles.Lookup(id)
	if !ok {
		t.Fatalf("no Puzzle %q", id)
	}
	every := p.Moves()
	var turns []engine.Move
	for _, m := range every {
		if p.InScramble(m) {
			turns = append(turns, m)
		}
	}
	r := rand.New(rand.NewPCG(goldenSeed, stream))
	pick := func(from []engine.Move, n int) string {
		ms := make([]engine.Move, n)
		for i := range ms {
			ms[i] = from[r.IntN(len(from))]
		}
		return engine.FormatMoves(ms)
	}
	cases := make([]solveCase, goldenScrambles)
	for i := range cases {
		scramble := pick(turns, scrambleTurns)
		cases[i] = solveCase{Type: id, Scramble: scramble, Moves: pick(every, r.IntN(20))}
	}
	return cases
}

// readGoldens returns the cases in the golden file at path.
func readGoldens(t *testing.T, path string) []solveCase {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v; record the golden Solutions with -update-golden", err)
	}
	var cases []solveCase
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	if len(cases) == 0 {
		t.Fatalf("%s has no cases", path)
	}
	return cases
}

// checkGoldens fails for each of cases, read from path, whose Solution today
// differs from its golden one.
func checkGoldens(t *testing.T, h http.Handler, path string, cases []solveCase) {
	t.Helper()
	const shown, diffsShown = 10, 5 // cases, and differences in each
	differ := 0
	for i, c := range cases {
		diffs := solutionDiffs(c.solve(t, h), c.Solution)
		if len(diffs) == 0 {
			continue
		}
		if differ++; differ <= shown {
			t.Errorf("%s case %d, solving the %s %q then %q:\n\t%s",
				path, i, c.puzzle(), c.Scramble, c.Moves, strings.Join(diffs[:min(len(diffs), diffsShown)], "\n\t"))
		}
	}
	if differ > 0 {
		t.Errorf("%s: %d of %d Solutions differ from the golden ones. If the change to the Method is deliberate, rewrite them with -update-golden", path, differ, len(cases))
	}
}

// writeGoldens records the Solution POST /api/solve gives today for each of
// cases' requests as its golden one, in the file at path: one case to a line
// if onePerLine, so that a diff shows which cases changed, and indented
// otherwise.
func writeGoldens(t *testing.T, h http.Handler, path string, cases []solveCase, onePerLine bool) {
	t.Helper()
	for i := range cases {
		cases[i].Solution = cases[i].solve(t, h)
	}
	var out []byte
	if onePerLine {
		lines := make([]string, len(cases))
		for i, c := range cases {
			line, err := json.Marshal(c)
			if err != nil {
				t.Fatal(err)
			}
			lines[i] = string(line)
		}
		out = []byte("[\n" + strings.Join(lines, ",\n") + "\n]\n")
	} else {
		indented, err := json.MarshalIndent(cases, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		out = append(indented, '\n')
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, out, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("wrote %d golden Solutions to %s", len(cases), path)
}

// solutionDiffs lists where Solution got differs from want, both POST
// /api/solve response bodies, each at its path into the JSON, such as
// stages[2].notes[0].text. Every field counts: the Stages' ids, names and
// goals, Moves, notes, Algorithms and Pieces.
func solutionDiffs(got, want json.RawMessage) []string {
	var g, w any
	if err := json.Unmarshal(got, &g); err != nil {
		return []string{fmt.Sprintf("the Solution is not JSON: %v", err)}
	}
	if err := json.Unmarshal(want, &w); err != nil {
		return []string{fmt.Sprintf("the golden Solution is not JSON: %v", err)}
	}
	return jsonDiffs("", g, w)
}

// jsonDiffs lists where got differs from want, two decoded JSON values at
// path. It walks objects field by field and arrays item by item, so a
// difference is named at the deepest path that holds it.
func jsonDiffs(path string, got, want any) []string {
	var diffs []string
	switch w := want.(type) {
	case map[string]any:
		g, ok := got.(map[string]any)
		if !ok {
			break
		}
		names := slices.Sorted(maps.Keys(w))
		for name := range g {
			if _, ok := w[name]; !ok {
				names = append(names, name)
			}
		}
		for _, name := range names {
			diffs = append(diffs, jsonDiffs(strings.TrimPrefix(path+"."+name, "."), g[name], w[name])...)
		}
		return diffs
	case []any:
		g, ok := got.([]any)
		if !ok {
			break
		}
		for i := range min(len(g), len(w)) {
			diffs = append(diffs, jsonDiffs(fmt.Sprintf("%s[%d]", path, i), g[i], w[i])...)
		}
		if len(g) != len(w) {
			diffs = append(diffs, fmt.Sprintf("%s: got %d items, want %d", path, len(g), len(w)))
		}
		return diffs
	default:
		if got == want {
			return nil
		}
	}
	return []string{fmt.Sprintf("%s: got %s, want %s", path, compactJSON(got), compactJSON(want))}
}

// compactJSON is v, a decoded JSON value, as JSON on one line.
func compactJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprint(v)
	}
	return string(b)
}

func TestTheGoldenCheckCatchesAChangedNoteMoveOrStageGoal(t *testing.T) {
	// A Solution the 3×3's Method gives today, and the same Solution as a
	// Method changed in one place would give it. The golden check must tell
	// each change apart from the golden Solution, and name where it is.
	golden := []byte(body(t, post(t, newTestServer(t), "/api/solve", solveBody(t, "R U R' F2 R U' R' U R2 F R F'", ""))))
	if diffs := solutionDiffs(golden, golden); len(diffs) != 0 {
		t.Fatalf("the golden Solution differs from itself: %v", diffs)
	}

	for _, tc := range []struct {
		name   string
		change func(stages []any)
		path   string
	}{
		{"a note", func(stages []any) {
			note := field[[]any](stages[0], "notes")[0]
			note.(map[string]any)["text"] = "turn it some other way"
		}, "stages[0].notes[0].text"},
		{"a Move", func(stages []any) {
			moves := strings.Fields(field[string](stages[1], "moves"))
			moves[0] = map[bool]string{true: "L", false: "R"}[moves[0] == "R"]
			stages[1].(map[string]any)["moves"] = strings.Join(moves, " ")
		}, "stages[1].moves"},
		{"a Stage goal", func(stages []any) {
			stages[2].(map[string]any)["goal"] = "Make a white cross on the bottom."
		}, "stages[2].goal"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var solution map[string]any
			if err := json.Unmarshal(golden, &solution); err != nil {
				t.Fatal(err)
			}
			tc.change(solution["stages"].([]any))
			changed, err := json.Marshal(solution)
			if err != nil {
				t.Fatal(err)
			}

			diffs := solutionDiffs(changed, golden)
			if len(diffs) != 1 || !strings.HasPrefix(diffs[0], tc.path+": ") {
				t.Errorf("changing %s gave the differences %q, want one at %s", tc.name, diffs, tc.path)
			}
		})
	}
}

// field returns a decoded JSON object's field, which must be a T.
func field[T any](object any, name string) T { return object.(map[string]any)[name].(T) }
