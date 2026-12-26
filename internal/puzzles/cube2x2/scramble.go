package cube2x2

import "github.com/stevemiketa/rubiks-tutor/internal/engine"

// InScramble reports whether a Scramble of the 2×2 may hold m, one of
// Puzzle()'s Moves: any Turn, since every Layer is an outer one, and never a
// Puzzle rotation. The tutor scrambles with Turns only, and a shared
// Snapshot's Scramble is checked against this.
func InScramble(m engine.Move) bool { return !m.IsRotation() }
