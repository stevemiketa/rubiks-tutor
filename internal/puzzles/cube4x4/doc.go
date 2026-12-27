// Package cube4x4 is the 4×4 Puzzle's module (ADR 0005). It defines the 4×4
// on the shared engine in internal/engine, with the geometry every Cube
// shares from internal/cube, and configures its Method, Reduction, from the
// Stage library in internal/stage (ADR 0006). It is registered third, after
// the 3×3 and the 2×2, and go generate writes its definition as JSON for its
// web module in web/src/puzzles/4x4.
//
// # Stickers
//
// The 96 Stickers are indexed face*16 + row*4 + col, with faces in the order
// U R F D L B. Each face is read row by row as laid out in this net, the
// 3×3's Kociemba facelet net with four rows and columns to a face: the side
// faces are seen from outside with U at the top edge, U is seen from above
// with B at its top edge, and D is seen from below with F at its top edge:
//
//	                  +-----------------+
//	                  | U0  U1  U2  U3  |
//	                  | U4  U5  U6  U7  |
//	                  | U8  U9  U10 U11 |
//	                  | U12 U13 U14 U15 |
//	+-----------------+-----------------+-----------------+-----------------+
//	| L0  L1  L2  L3  | F0  F1  F2  F3  | R0  R1  R2  R3  | B0  B1  B2  B3  |
//	| L4  L5  L6  L7  | F4  F5  F6  F7  | R4  R5  R6  R7  | B4  B5  B6  B7  |
//	| L8  L9  L10 L11 | F8  F9  F10 F11 | R8  R9  R10 R11 | B8  B9  B10 B11 |
//	| L12 L13 L14 L15 | F12 F13 F14 F15 | R12 R13 R14 R15 | B12 B13 B14 B15 |
//	+-----------------+-----------------+-----------------+-----------------+
//	                  | D0  D1  D2  D3  |
//	                  | D4  D5  D6  D7  |
//	                  | D8  D9  D10 D11 |
//	                  | D12 D13 D14 D15 |
//	                  +-----------------+
//
// That is also the image layout of TNoodle's CubePuzzle, the WCA's scramble
// program, from which the 4×4's shared test cases in testdata/puzzles/4x4
// take their states.
//
// Space has x toward R, y toward U and z toward F. Each Piece's center is
// -1.5, -0.5, 0.5 or 1.5 on each axis, and each Sticker's center lies half a
// unit out from its Piece's, along its normal, so the faces are two units
// from the center. A solved 4×4 has white on U, red on R, green on F, yellow
// on D, orange on L and blue on B.
//
// # Pieces
//
// The 56 Pieces are listed by the place they sit in, as the 3×3's are: the
// centers, four to a face, in face order; then the edges, two to each of UF
// UR UB UL DF DR DB DL FR FL BR BL; then the corners UFR UFL UBR UBL DFR DFL
// DBR DBL. Each place is named by the faces it touches in the order U/D,
// F/B, R/L, and the Pieces in one place are in the order of their Stickers
// on its first face. A Piece's Stickers are in that order of faces too. Two
// edges and four centers share their colors, so a Piece is named by its
// colors in the order white, yellow, green, blue, red, orange, then its
// kind, then its position: "white center at (-0.5, 1.5, -0.5)", "white-green
// edge at (-0.5, 1.5, 1.5)", "white-green-red corner at (1.5, 1.5, 1.5)".
//
// # Moves
//
// The Moves have WCA names, with SiGN's for an Inner slab alone (ADR 0007),
// and no lowercase names. On each axis there are nine Layers. On x they are
// the face Turns R and L; the Inner slabs 2R and 2L, each the slab next to
// that face, turning as it does; the Wide Turns Rw and Lw, two slabs deep,
// and 3Rw and 3Lw, three slabs deep; and M, both Inner slabs together,
// turning as L does. The Layers on y and z are named for U and D, with E
// turning as D does, and for F and B, with S turning as F does. Each of the
// 27 Layers, and the Puzzle rotations x, y and z, turns clockwise (no
// suffix), counterclockwise (') or by a half Turn (2), as seen looking at
// its face, for 90 Moves; x turns as R does, y as U and z as F.
package cube4x4
