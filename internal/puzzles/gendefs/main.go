// Command gendefs writes each registered Puzzle's definition, written in Go
// in its module under internal/puzzles, as the JSON its web module imports
// from web/src/puzzles/<id> (ADR 0005). Run it with go generate:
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
	"github.com/stevemiketa/rubiks-tutor/internal/puzzles"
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

// targets lists every registered Puzzle, in registry order, with the file in
// its web module, which every registered Puzzle has (ADR 0005). A Puzzle the
// registry doesn't list, such as the definition-only Pyraminx, gets no JSON.
var targets = func() []target {
	var all []target
	for _, id := range puzzles.IDs() {
		p, _ := puzzles.Lookup(id)
		all = append(all, target{p.Puzzle, "web/src/puzzles/" + id + "/definition.json"})
	}
	return all
}()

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
