package cube4x4

import "github.com/stevemiketa/rubiks-tutor/internal/engine"

// scrambleLayers names the Layers a Scramble turns: the face Turns, and the
// Wide Turns two slabs deep on R, U and F. Those Wide Turns move the Center
// blocks and split the Edge pairs, which face Turns alone never do.
var scrambleLayers = map[string]bool{
	"R": true, "L": true, "U": true, "D": true, "F": true, "B": true,
	"Rw": true, "Uw": true, "Fw": true,
}

// InScramble reports whether a Scramble of the 4×4 may hold m, one of
// Puzzle()'s Moves: a Turn of R L U D F B Rw Uw or Fw, and never an Inner
// slab, another Wide Turn or a Puzzle rotation. The tutor scrambles with
// those Turns only, and a shared Snapshot's Scramble is checked against
// this.
func InScramble(m engine.Move) bool { return scrambleLayers[m.Layer()] }
