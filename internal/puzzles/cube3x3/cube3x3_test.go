package cube3x3_test

import (
	"path/filepath"
	"testing"

	"github.com/stevemiketa/rubiks-tutor/internal/engine/enginetest"
	"github.com/stevemiketa/rubiks-tutor/internal/puzzles/cube3x3"
)

// casesDir holds the shared test cases for the 3×3 (ADR 0002).
const casesDir = "../../../testdata/cube"

func TestEngine(t *testing.T) { enginetest.Run(t, cube3x3.Puzzle()) }

// TestSharedCases runs the 3×3's shared case files of the kinds the engine
// covers. The other files there are for internal/cube.
func TestSharedCases(t *testing.T) {
	var paths []string
	for _, name := range []string{"notation.json", "moves.json", "inverse.json", "equivalences.json", "relabel.json"} {
		paths = append(paths, filepath.Join(casesDir, name))
	}
	enginetest.RunCases(t, cube3x3.Puzzle(), paths...)
}
