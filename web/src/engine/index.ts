// The shared Puzzle engine (ADR 0005): what every Puzzle has in common,
// knowing nothing about any one of them. It mirrors the Go engine in
// internal/engine, and both run each Puzzle's shared test cases in
// testdata/puzzles/<id> (ADR 0002).
//
// A Puzzle is made from its definition: the JSON that go generate writes
// from the Puzzle's Go module, which its web module in web/src/puzzles/<id>
// imports. A State is the color of each Sticker as currently seen, indexed in
// the order the definition lists the Stickers. Faces are positions, not
// colors, and a Puzzle is solved when every face is one color, whichever
// color that is. A Move is a Turn of one of the definition's Layers, or a
// Puzzle rotation, and reorders the Stickers: the Sticker at index i moves to
// index perm[i]. Angles are in degrees, clockwise as seen looking at the
// Puzzle's center from the tip of the axis. Each Move has its own name, and a
// Move sequence is those names separated by ASCII whitespace.
//
// Import only from here.
export type { Color, Definition, Face, Layer, MoveDef, Piece, Rotation, Sticker, Vec } from './definition.ts'
export { Move, ParseError, Puzzle, State, formatMoves, invert } from './puzzle.ts'
export { add, cross, dot, length, scale, sub, unit, vec, type Vec3 } from './vec.ts'
