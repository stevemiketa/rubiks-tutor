// Command gendefs writes each Puzzle's definition, written in Go in its
// module under internal/puzzles, as the JSON its web module imports from
// web/src/puzzles/<id> (ADR 0005). Run it with go generate:
//
//	go generate ./internal/puzzles/gendefs
//
// Its test, which make test-go runs, fails when a file it writes is out of
// date.
package main

//go:generate go run .

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/stevemiketa/rubiks-tutor/internal/engine"
	"github.com/stevemiketa/rubiks-tutor/internal/puzzles/cube2x2"
	"github.com/stevemiketa/rubiks-tutor/internal/puzzles/cube3x3"
)

// root is the repository root, relative to this package's directory, where
// both go generate and go test run it.
const root = "../../.."

// target is a Puzzle and the file its definition JSON goes in.
type target struct {
	puzzle *engine.Puzzle
	file   string // relative to the repository root
}

func (t target) path() string { return filepath.Join(root, t.file) }

// targets lists every Puzzle with a web module.
var targets = []target{
	{cube3x3.Puzzle(), "web/src/puzzles/3x3/definition.json"},
	{cube2x2.Puzzle(), "web/src/puzzles/2x2/definition.json"},
}

func main() {
	for _, t := range targets {
		data, err := t.puzzle.DefinitionJSON()
		if err == nil {
			// A new Puzzle's web module may not have a directory yet.
			err = os.MkdirAll(filepath.Dir(t.path()), 0o755)
		}
		if err == nil {
			err = os.WriteFile(t.path(), data, 0o644)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "gendefs:", err)
			os.Exit(1)
		}
	}
}
