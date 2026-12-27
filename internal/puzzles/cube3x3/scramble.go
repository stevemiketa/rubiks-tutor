package cube3x3

import (
	"slices"

	"github.com/stevemiketa/rubiks-tutor/internal/engine"
)

// outerLayers names the outer Layers, the ones a Scramble turns.
var outerLayers = func() map[string]bool {
	outer := map[string]bool{}
	for _, l := range layers {
		if slices.Equal(l.Depths, []int{1}) {
			outer[l.Name] = true
		}
	}
	return outer
}()

// InScramble reports whether a Scramble of the 3×3 may hold m, one of
// Puzzle()'s Moves: a Turn of an outer Layer, R L U D F B, and never a
// middle Layer or a Puzzle rotation. The tutor scrambles with outer Turns
// only, and a shared Snapshot's Scramble is checked against this.
func InScramble(m engine.Move) bool { return outerLayers[m.Layer()] }
