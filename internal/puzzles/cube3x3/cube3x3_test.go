package cube3x3_test

import (
	"path/filepath"
	"testing"

	"github.com/stevemiketa/rubiks-tutor/internal/engine/enginetest"
	"github.com/stevemiketa/rubiks-tutor/internal/puzzles/cube3x3"
)

// casesDir holds the 3×3's shared test cases (ADR 0002), which the
// TypeScript engine runs on the 3×3's definition JSON too.
const casesDir = "../../../testdata/puzzles/3x3"

func TestEngine(t *testing.T) { enginetest.Run(t, cube3x3.Puzzle()) }

// TestSharedCases runs every one of the 3×3's shared case files.
func TestSharedCases(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join(casesDir, "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	enginetest.RunCases(t, cube3x3.Puzzle(), paths...)
}
