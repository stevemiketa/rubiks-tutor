// Package cube3x3 is the 3×3 Puzzle's module (ADR 0005). It defines the 3×3
// on the shared engine in internal/engine, with the geometry every Cube
// shares from internal/cube; `go generate` writes that definition as JSON for
// the 3×3's web module in web/src/puzzles/3x3. It also
// configures the 3×3's Method from the Stage library in internal/stage.
//
// # Stickers
//
// The 54 Stickers are indexed face*9 + row*3 + col, with faces in the order
// U R F D L B. Each face is read row by row as laid out in this net, the
// standard Kociemba facelet layout, where the side faces are seen from
// outside with U at the top edge, U is seen from above with B at its top
// edge, and D is seen from below with F at its top edge:
//
//	           +----------+
//	           | U0 U1 U2 |
//	           | U3 U4 U5 |
//	           | U6 U7 U8 |
//	+----------+----------+----------+----------+
//	| L0 L1 L2 | F0 F1 F2 | R0 R1 R2 | B0 B1 B2 |
//	| L3 L4 L5 | F3 F4 F5 | R3 R4 R5 | B3 B4 B5 |
//	| L6 L7 L8 | F6 F7 F8 | R6 R7 R8 | B6 B7 B8 |
//	+----------+----------+----------+----------+
//	           | D0 D1 D2 |
//	           | D3 D4 D5 |
//	           | D6 D7 D8 |
//	           +----------+
//
// Space has x toward R, y toward U and z toward F. Each Piece's center is -1,
// 0 or 1 on each axis, and each Sticker's center lies half a unit out from
// its Piece's, along its normal. A solved 3×3 has white on U, red on R, green
// on F, yellow on D, orange on L and blue on B.
//
// # Pieces
//
// The 26 Pieces are listed centers first in face order, then the edges UF UR
// UB UL DF DR DB DL FR FL BR BL, then the corners UFR UFL UBR UBL DFR DFL DBR
// DBL, each named by the faces it touches in the order U/D, F/B, R/L. A
// Piece's Stickers are in that order of faces too. A Piece is named by its
// colors in the order white, yellow, green, blue, red, orange, then its kind:
// "white center", "white-green edge", "white-green-red corner".
//
// # Moves
//
// Outer Layers R L U D F B, middle Layers M E S and Puzzle rotations x y z,
// each turned clockwise (no suffix), counterclockwise (') or by a half Turn
// (2), as seen looking at the Layer's face. M turns as L does, E as D and S
// as F; x turns as R does, y as U and z as F. There are no wide Turns. A
// Scramble holds only outer Turns (InScramble).
//
// # Method
//
// Method is the beginner's layer-by-layer Method (ADR 0001) in seven Stages:
// the white cross, the white corners, the middle layer, then the yellow
// cross, face, corners and edges. It is configuration over the Stage
// library's layer-by-layer components (ADR 0006, method.go): each Stage's
// name and goal, and a Cube that tells where a Piece belongs by the centers,
// so the notes hold whichever way the Cube faces, and calls Pieces by their
// kind, as their names do.
package cube3x3
