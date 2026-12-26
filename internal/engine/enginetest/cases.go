package enginetest

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stevemiketa/rubiks-tutor/internal/engine"
)

// caseRunners maps each case-file kind the engine covers to the function
// that checks its cases.
var caseRunners = map[string]func(t *testing.T, p *engine.Puzzle, data []byte){
	"notation":     runNotationCases,
	"moves":        runMoveCases,
	"inverse":      runInverseCases,
	"equivalences": runEquivalenceCases,
	"relabel":      runRelabelCases,
}

// RunCases checks a Puzzle against shared case files (ADR 0002), each a
// JSON object with a kind, a description and its cases, in the format of
// testdata/puzzles/<id>, where each Puzzle keeps its own. The TypeScript
// engine runs the same files. A file of a kind the engine doesn't cover, or
// with a field this suite doesn't know or a missing one, fails the run
// rather than being skipped.
func RunCases(t *testing.T, p *engine.Puzzle, paths ...string) {
	t.Helper()
	if len(paths) == 0 {
		t.Fatal("no case files")
	}
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var head struct {
			Kind string `json:"kind"`
		}
		if err := json.Unmarshal(data, &head); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		run, ok := caseRunners[head.Kind]
		if !ok {
			t.Errorf("%s: kind %q is not one the engine covers", path, head.Kind)
			continue
		}
		t.Run(filepath.Base(path), func(t *testing.T) { run(t, p, data) })
	}
}

// decodeFile decodes a case file into v. It fails on fields this suite
// doesn't know, and on missing fields: besides kind, description and cases,
// each case must have a name and every field in perCase. So a misspelled or
// dropped expectation can't be silently ignored.
func decodeFile(t *testing.T, data []byte, v any, perCase []string) {
	t.Helper()
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		t.Fatalf("decoding cases: %v", err)
	}
	var file map[string]json.RawMessage
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"kind", "description", "cases"} {
		if _, ok := file[field]; !ok {
			t.Errorf("missing top-level field %q", field)
		}
	}
	var cases []map[string]json.RawMessage
	if err := json.Unmarshal(file["cases"], &cases); err != nil {
		t.Fatal(err)
	}
	for i, c := range cases {
		for _, field := range append([]string{"name"}, perCase...) {
			if _, ok := c[field]; !ok {
				t.Errorf("case %d: missing field %q", i, field)
			}
		}
	}
}

// eachCase runs check once per named case, failing on missing or repeated
// names.
func eachCase[C any](t *testing.T, cases []C, name func(C) string, check func(t *testing.T, c C)) {
	t.Helper()
	if len(cases) == 0 {
		t.Fatal("file has no cases")
	}
	names := map[string]bool{}
	for _, c := range cases {
		n := name(c)
		if n == "" || names[n] {
			t.Fatalf("case name %q is empty or repeated", n)
		}
		names[n] = true
		t.Run(n, func(t *testing.T) { check(t, c) })
	}
}

func parseMoves(t *testing.T, p *engine.Puzzle, notation string) []engine.Move {
	t.Helper()
	moves, err := p.ParseMoves(notation)
	if err != nil {
		t.Fatalf("ParseMoves(%q): %v", notation, err)
	}
	return moves
}

// parseState parses a case's state, or returns the solved Puzzle for "". It
// checks the state prints back unchanged.
func parseState(t *testing.T, p *engine.Puzzle, state string) engine.State {
	t.Helper()
	if state == "" {
		return p.Solved()
	}
	s, err := p.ParseState(state)
	if err != nil {
		t.Fatalf("ParseState(%q): %v", state, err)
	}
	if got := s.String(); got != state {
		t.Fatalf("ParseState(%q).String() = %q", state, got)
	}
	return s
}

type notationCase struct {
	Name    string  `json:"name"`
	Input   string  `json:"input"`
	Printed *string `json:"printed"`
	Error   *struct {
		Offset int    `json:"offset"`
		Token  string `json:"token"`
	} `json:"error"`
}

// runNotationCases checks that each case's input parses and prints back
// unchanged, or as printed, or is rejected at the token and offset given.
func runNotationCases(t *testing.T, p *engine.Puzzle, data []byte) {
	var file struct {
		Kind        string         `json:"kind"`
		Description string         `json:"description"`
		Cases       []notationCase `json:"cases"`
	}
	decodeFile(t, data, &file, []string{"input"})
	eachCase(t, file.Cases, func(c notationCase) string { return c.Name }, func(t *testing.T, c notationCase) {
		moves, err := p.ParseMoves(c.Input)
		if c.Error != nil {
			var perr *engine.ParseError
			if !errors.As(err, &perr) {
				t.Fatalf("ParseMoves(%q) = %v, %v; want a *engine.ParseError", c.Input, moves, err)
			}
			if perr.Offset != c.Error.Offset || perr.Token != c.Error.Token {
				t.Errorf("ParseMoves(%q) rejected %q at offset %d; want %q at offset %d",
					c.Input, perr.Token, perr.Offset, c.Error.Token, c.Error.Offset)
			}
			return
		}
		if err != nil {
			t.Fatalf("ParseMoves(%q): %v", c.Input, err)
		}
		want := c.Input
		if c.Printed != nil {
			want = *c.Printed
		}
		if got := engine.FormatMoves(moves); got != want {
			t.Errorf("FormatMoves(ParseMoves(%q)) = %q; want %q", c.Input, got, want)
		}
	})
}

type moveCase struct {
	Name   string `json:"name"`
	Start  string `json:"start"`
	Moves  string `json:"moves"`
	Expect string `json:"expect"`
	Solved bool   `json:"solved"`
}

// runMoveCases checks that applying each case's Moves to its start gives the
// expected state, and whether that counts as solved. Every Move must have a
// case that applies it alone to the solved Puzzle.
func runMoveCases(t *testing.T, p *engine.Puzzle, data []byte) {
	var file struct {
		Kind        string     `json:"kind"`
		Description string     `json:"description"`
		Cases       []moveCase `json:"cases"`
	}
	decodeFile(t, data, &file, []string{"moves", "expect", "solved"})
	fromSolved := map[string]bool{}
	for _, c := range file.Cases {
		if c.Start == "" {
			fromSolved[c.Moves] = true
		}
	}
	for _, m := range p.Moves() {
		if !fromSolved[m.String()] {
			t.Errorf("no case applies %s alone to the solved Puzzle", m)
		}
	}
	eachCase(t, file.Cases, func(c moveCase) string { return c.Name }, func(t *testing.T, c moveCase) {
		got := parseState(t, p, c.Start).Apply(parseMoves(t, p, c.Moves)...)
		if want := parseState(t, p, c.Expect); got != want {
			t.Errorf("after %q:\n got  %s\n want %s", c.Moves, got, want)
		}
		if got.IsSolved() != c.Solved {
			t.Errorf("IsSolved() = %v after %q; want %v", got.IsSolved(), c.Moves, c.Solved)
		}
	})
}

type inverseCase struct {
	Name    string `json:"name"`
	Start   string `json:"start"`
	Moves   string `json:"moves"`
	Inverse string `json:"inverse"`
}

// runInverseCases checks that each case's Moves invert to the expected
// sequence, and that the Moves then their inverse return to the start.
func runInverseCases(t *testing.T, p *engine.Puzzle, data []byte) {
	var file struct {
		Kind        string        `json:"kind"`
		Description string        `json:"description"`
		Cases       []inverseCase `json:"cases"`
	}
	decodeFile(t, data, &file, []string{"moves", "inverse"})
	eachCase(t, file.Cases, func(c inverseCase) string { return c.Name }, func(t *testing.T, c inverseCase) {
		moves := parseMoves(t, p, c.Moves)
		inverse := engine.Invert(moves)
		if got := engine.FormatMoves(inverse); got != c.Inverse {
			t.Errorf("Invert(%q) = %q; want %q", c.Moves, got, c.Inverse)
		}
		start := parseState(t, p, c.Start)
		if got := start.Apply(moves...).Apply(inverse...); got != start {
			t.Errorf("%q then its inverse:\n got  %s\n want %s", c.Moves, got, start)
		}
	})
}

type equivalenceCase struct {
	Name  string `json:"name"`
	Start string `json:"start"`
	A     string `json:"a"`
	B     string `json:"b"`
}

// runEquivalenceCases checks that each case's two sequences leave its start
// in the same state.
func runEquivalenceCases(t *testing.T, p *engine.Puzzle, data []byte) {
	var file struct {
		Kind        string            `json:"kind"`
		Description string            `json:"description"`
		Cases       []equivalenceCase `json:"cases"`
	}
	decodeFile(t, data, &file, []string{"a", "b"})
	eachCase(t, file.Cases, func(c equivalenceCase) string { return c.Name }, func(t *testing.T, c equivalenceCase) {
		start := parseState(t, p, c.Start)
		a, b := start.Apply(parseMoves(t, p, c.A)...), start.Apply(parseMoves(t, p, c.B)...)
		if a != b {
			t.Errorf("%q and %q differ:\n %s\n %s", c.A, c.B, a, b)
		}
	})
}

type relabelCase struct {
	Name      string `json:"name"`
	Start     string `json:"start"`
	Rotation  string `json:"rotation"`
	Moves     string `json:"moves"`
	Relabeled string `json:"relabeled"`
}

// runRelabelCases checks that every Move relabels through each case's
// Puzzle rotation as expected, and that the relabeled Move made after the
// rotation does what the Move did before it. Each case must relabel every
// Move, and every Puzzle rotation must have a case.
func runRelabelCases(t *testing.T, p *engine.Puzzle, data []byte) {
	var file struct {
		Kind        string        `json:"kind"`
		Description string        `json:"description"`
		Cases       []relabelCase `json:"cases"`
	}
	decodeFile(t, data, &file, []string{"rotation", "moves", "relabeled"})
	every := engine.FormatMoves(p.Moves())
	rotations := map[string]bool{}
	for _, c := range file.Cases {
		if c.Moves != every {
			t.Errorf("case %q relabels %q; want every Move: %q", c.Name, c.Moves, every)
		}
		rotations[c.Rotation] = true
	}
	for _, m := range p.Moves() {
		if m.IsRotation() && !rotations[m.String()] {
			t.Errorf("no case relabels through %s", m)
		}
	}
	eachCase(t, file.Cases, func(c relabelCase) string { return c.Name }, func(t *testing.T, c relabelCase) {
		rotation, err := p.ParseMove(c.Rotation)
		if err != nil {
			t.Fatal(err)
		}
		moves, want := parseMoves(t, p, c.Moves), parseMoves(t, p, c.Relabeled)
		if len(moves) != len(want) {
			t.Fatalf("%d moves but %d relabeled", len(moves), len(want))
		}
		start := parseState(t, p, c.Start)
		for i, m := range moves {
			got := m.Relabel(rotation)
			if got != want[i] {
				t.Errorf("%v relabeled through %v = %v; want %v", m, rotation, got, want[i])
			}
			if before, after := start.Apply(m, rotation), start.Apply(rotation, got); before != after {
				t.Errorf("%v then %v differs from %v then %v", m, rotation, rotation, got)
			}
		}
	})
}
