// Package pyraminx defines the Pyraminx on the shared engine in
// internal/engine. It is definition-only (ADR 0005): it has no view and no
// Method, it isn't registered, and go generate writes no JSON for it. It is
// here so the engine's tests run on a Puzzle that isn't a Cube, which keeps
// the engine from taking a cube's shape: four triangular faces, Layers that
// turn by thirds about axes that aren't at right angles, and tips that are
// one-Piece Layers.
//
// # Orientation
//
// The Pyraminx is held as WCA Regulation 12e1 has it, with the bottom face
// level and the front face toward the solver. Its vertices are U at the
// top, L and R at the front left and right, and B at the back. Its faces
// are F at the front, D at the bottom, and L and R at the back left and
// back right. Each face is named for where it is, and each vertex for the
// Layer through it, so the L face is opposite the R vertex. A solved
// Pyraminx has green on F and yellow on D (WCA Regulation 4d2), with red on
// L and blue on R, the colors TNoodle draws (see below).
//
// Space has x toward the right, y up and z toward the front, as for the
// Cubes. The vertices lie on the unit sphere, so U is at (0, 1, 0) and the
// bottom face is at y = -1/3.
//
// # Stickers
//
// The 36 Stickers are indexed face*9 + i, with faces in the order F D L R.
// That is the image layout of TNoodle's PyraminxPuzzle, the WCA's scramble
// program (github.com/thewca/tnoodle-lib,
// scrambles/src/main/java/org/worldcubeassociation/tnoodle/puzzle/PyraminxPuzzle.java).
// Each face is seen from outside, with corners A, B and C clockwise:
//
//	         A
//	         /\
//	        /0 \
//	       /____\
//	      /\    /\
//	     /8 \1 /2 \
//	    /____\/____\
//	   /\    /\    /\
//	  /6 \7 /5 \4 /3 \
//	 /____\/____\/____\
//	C                  B
//
// Stickers 0, 3 and 6 are on the tips at corners A, B and C, Stickers 1, 4
// and 7 are on the centers next to them, and Stickers 2, 5 and 8 are on the
// edges from A to B, B to C and C to A. The corners A, B and C are:
//
//	F: U R L
//	D: L R B
//	L: B U L
//	R: U B R
//
// # Pieces
//
// The 14 Pieces are the tips at U, L, R and B, then the centers at U, L, R
// and B, then the edges UL, UR, UB, LR, LB and RB. A tip is the small
// tetrahedron at a vertex. A center is the octahedron below the tip, and it
// turns in place. An edge is the small tetrahedron in the middle of an edge
// of the Pyraminx. Each Piece's Stickers are in index order. A Piece is
// named by its colors in face order, then its kind: "green-red-blue tip",
// "green-red-blue center" and "green-red edge".
//
// # Moves
//
// U, L, R and B each turn a vertex's two layers, its tip and the layer
// below it, by a third, clockwise as seen looking at that vertex. U', L',
// R' and B' turn them counterclockwise. The tips u, l, r and b, and u', l',
// r' and b', turn only the tip. That is WCA Regulations 12e2 and 12e3. The
// WCA names no Puzzle rotations for the Pyraminx, so [U], [L], [R] and [B],
// and [U'], [L'], [R'] and [B'], use the bracket notation on the
// Speedsolving.com wiki's "Pyraminx notation" page: each turns the whole
// Pyraminx about a vertex the way that vertex's Turn turns its Layer. [U]
// turns as a 3×3's y does. Together the Puzzle rotations reach the 12 ways
// a tetrahedron can face.
package pyraminx
