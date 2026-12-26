package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stevemiketa/rubiks-tutor/internal/puzzles"
)

// TestGeneratedDefinitionsAreUpToDate fails when a Puzzle's definition has
// changed in Go but its JSON has not been regenerated, or the JSON has been
// edited by hand. It runs in make test-go, so CI fails too.
func TestGeneratedDefinitionsAreUpToDate(t *testing.T) {
	for _, target := range targets {
		want, err := target.puzzle.DefinitionJSON()
		if err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(target.path())
		if err != nil {
			t.Fatalf("%v; run go generate ./internal/puzzles/gendefs", err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s is out of date; run go generate ./internal/puzzles/gendefs", target.file)
		}
	}
}

// TestEveryRegisteredPuzzlesJSONIsWritten checks that gendefs writes the
// JSON of every Puzzle in the registry, and so that the test above checks
// it, at web/src/puzzles/<id>/definition.json, where the Puzzle's web
// module imports it from.
func TestEveryRegisteredPuzzlesJSONIsWritten(t *testing.T) {
	var got, want []string
	for _, target := range targets {
		got = append(got, target.puzzle.ID()+" → "+target.file)
	}
	for _, id := range puzzles.IDs() {
		want = append(want, id+" → web/src/puzzles/"+id+"/definition.json")
	}
	if !slices.Equal(got, want) {
		t.Errorf("gendefs writes %q, want %q", got, want)
	}
}

// TestThe3x3JSONAloneTurnsTheCube reads the 3×3's JSON the way its web
// module will, with no help from the Go engine, and checks that it holds
// enough to apply and undo Moves.
func TestThe3x3JSONAloneTurnsTheCube(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(root, "web/src/puzzles/3x3/definition.json"))
	if err != nil {
		t.Fatal(err)
	}
	var def struct {
		Colors   []struct{ Name, Letter string }
		Faces    []struct{ Name, Color string }
		Stickers []struct{ Face string }
		Moves    []struct {
			Name, Inverse string
			Perm          []int
		}
	}
	if err := json.Unmarshal(data, &def); err != nil {
		t.Fatal(err)
	}
	letterOf := map[string]string{}
	for _, c := range def.Colors {
		letterOf[c.Name] = c.Letter
	}
	colorOf := map[string]string{}
	for _, f := range def.Faces {
		colorOf[f.Name] = f.Color
	}
	solved := make([]string, len(def.Stickers))
	for s, st := range def.Stickers {
		solved[s] = letterOf[colorOf[st.Face]]
	}
	perms := map[string][]int{}
	for _, m := range def.Moves {
		perms[m.Name] = m.Perm
	}
	apply := func(state []string, name string) []string {
		next := make([]string, len(state))
		for from, to := range perms[name] {
			next[to] = state[from]
		}
		return next
	}
	print := func(state []string) string {
		var faces []string
		for f := 0; f < len(state); f += 9 {
			faces = append(faces, strings.Join(state[f:f+9], ""))
		}
		return strings.Join(faces, " ")
	}

	// From the shared cases in testdata/puzzles/3x3/moves.json.
	for move, want := range map[string]string{
		"":   "WWWWWWWWW RRRRRRRRR GGGGGGGGG YYYYYYYYY OOOOOOOOO BBBBBBBBB",
		"R":  "WWGWWGWWG RRRRRRRRR GGYGGYGGY YYBYYBYYB OOOOOOOOO WBBWBBWBB",
		"S2": "WWWYYYWWW RORRORROR GGGGGGGGG YYYWWWYYY OROOROORO BBBBBBBBB",
		"y":  "WWWWWWWWW BBBBBBBBB RRRRRRRRR YYYYYYYYY GGGGGGGGG OOOOOOOOO",
	} {
		state := solved
		if move != "" {
			state = apply(solved, move)
		}
		if got := print(state); got != want {
			t.Errorf("%q from solved by the JSON:\n got  %s\n want %s", move, got, want)
		}
	}
	for _, m := range def.Moves {
		if got := print(apply(apply(solved, m.Name), m.Inverse)); got != print(solved) {
			t.Errorf("%s then its inverse %s by the JSON gives %s", m.Name, m.Inverse, got)
		}
	}
}
