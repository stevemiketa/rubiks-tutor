// Package engine is the shared Puzzle engine (ADR 0005): what every Puzzle
// has in common, knowing nothing about any one of them. Each Puzzle's module
// in internal/puzzles writes a [Definition] once, in Go, and [New] checks it
// and works out how each Move reorders the Stickers. The TypeScript engine
// in the web app reads the same definition as the JSON that
// [Puzzle.DefinitionJSON] gives and go generate writes, and both engines run
// the shared test cases (ADR 0002).
//
// # State
//
// A [State] is the color of each Sticker as currently seen, indexed in the
// order the Definition lists the Stickers. Faces are positions, not colors:
// a Puzzle rotation moves every Sticker, so a face is whichever side is there
// now. A Puzzle is solved when every face is one color, whichever color that
// is. [State.String] prints one group of color letters per face, in face
// order, separated by single spaces.
//
// # Moves
//
// A [Move] is a Turn of one of the Definition's Layers, or a Puzzle rotation,
// by one of the angles that Layer or rotation allows. Angles are in degrees,
// clockwise as seen looking at the Puzzle's center from the tip of the axis.
// New works out a Move's reordering from geometry: it turns the position and
// normal of each Sticker that moves, and finds the Sticker that was there. A
// reordering says where each Sticker goes: the Sticker at index i moves to
// index perm[i].
//
// # Notation
//
// Each Move has its own name, such as "R'" on the 3×3. A Move sequence is
// those names separated by ASCII whitespace, and is printed with single
// spaces.
package engine
