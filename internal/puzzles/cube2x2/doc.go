// Package cube2x2 is the 2×2 Puzzle's module (ADR 0005). It defines the 2×2
// on the shared engine in internal/engine, with the geometry every Cube
// shares from internal/cube; `go generate` writes that definition as JSON for
// the 2×2's web module in web/src/puzzles/2x2. It also
// configures the 2×2's Method from the Stage library in internal/stage.
//
// # Stickers
//
// The 24 Stickers are indexed face*4 + row*2 + col, with faces in the order
// U R F D L B. Each face is read row by row as laid out in this net, the
// 3×3's Kociemba facelet net with only its corners: the side faces are seen
// from outside with U at the top edge, U is seen from above with B at its top
// edge, and D is seen from below with F at its top edge:
//
//	        +-------+
//	        | U0 U1 |
//	        | U2 U3 |
//	+-------+-------+-------+-------+
//	| L0 L1 | F0 F1 | R0 R1 | B0 B1 |
//	| L2 L3 | F2 F3 | R2 R3 | B2 B3 |
//	+-------+-------+-------+-------+
//	        | D0 D1 |
//	        | D2 D3 |
//	        +-------+
//
// So a 2×2 state is the 3×3's corner Stickers, in the same order, and the
// 2×2's shared test cases are the corners of the 3×3's.
//
// Space has x toward R, y toward U and z toward F. The eight Pieces meet at
// the center: each Piece's center is -0.5 or 0.5 on each axis, and each
// Sticker's center lies half a unit out from its Piece's, along its normal,
// so the faces are one unit from the center. A solved 2×2 has white on U,
// red on R, green on F, yellow on D, orange on L and blue on B.
//
// # Pieces
//
// The eight Pieces are the corners UFR UFL UBR UBL DFR DFL DBR DBL, each
// named by the faces it touches in the order U/D, F/B, R/L. A Piece's
// Stickers are in that order of faces too. A Piece is named by its colors in
// the order white, yellow, green, blue, red, orange, as the 3×3 names its
// corners: "white-green-red corner".
//
// # Moves
//
// Layers R L U D F B, each the four Pieces on that side, and Puzzle rotations
// x y z, each turned clockwise (no suffix), counterclockwise (') or by a half
// Turn (2), as seen looking at the Layer's face; x turns as R does, y as U
// and z as F. There are no middle Layers, so no M, E or S, and no wide
// Turns. A Scramble holds only Turns (InScramble).
//
// # Method
//
// Method is the beginner's layer-by-layer Method (ADR 0001) in three Stages,
// the same layer-by-layer components the 3×3's corner Stages are configured
// from (ADR 0006, method.go): the white corners with the corner trigger, then
// the yellow face with Sune and the yellow corners with the A-perm. Its
// Solutions include Puzzle rotations, as the 3×3's do. A 2×2 has no centers,
// so a Piece is in place relative to the white layer the Method builds
// (stage.ByAnchorCorner): the first Stage picks a white corner to build
// round, and the rest read where each Piece belongs off the white layer. A
// solved 2×2 is solved whichever way it faces, so a Solution may leave it
// facing another way than the Solved State does.
package cube2x2
