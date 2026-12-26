package cube

import "fmt"

// Color is a Sticker color.
type Color uint8

// The six colors, in the order Piece names list them.
const (
	White Color = iota
	Yellow
	Green
	Blue
	Red
	Orange
)

const colorLetters = "WYGBRO"

var colorNames = [...]string{"white", "yellow", "green", "blue", "red", "orange"}

// String returns the color's name, such as "white".
func (c Color) String() string { return colorNames[c] }

// Letter returns the color's letter in a printed state, such as 'W'.
func (c Color) Letter() byte { return colorLetters[c] }

// Face is a side of the Cube by position, not color: U is whichever face is
// currently on top.
type Face uint8

// The six faces, in Sticker index order.
const (
	U Face = iota
	R
	F
	D
	L
	B
)

const faceLetters = "URFDLB"

// String returns the face's letter, such as "U".
func (f Face) String() string { return faceLetters[f : f+1] }

// Sticker indexes one of the 54 Stickers: face*9 + row*3 + col, as laid out
// in the package doc.
type Sticker int

// StickerAt returns the Sticker at a row and column (each 0 to 2) of a face.
func StickerAt(f Face, row, col int) Sticker { return Sticker(int(f)*9 + row*3 + col) }

// Face returns the face the Sticker is on.
func (s Sticker) Face() Face { return Face(s / 9) }

// Row returns the Sticker's row on its face, 0 to 2.
func (s Sticker) Row() int { return int(s) % 9 / 3 }

// Col returns the Sticker's column on its face, 0 to 2.
func (s Sticker) Col() int { return int(s) % 3 }

// String names the Sticker by face and position on it, such as "U7".
func (s Sticker) String() string { return fmt.Sprintf("%s%d", s.Face(), int(s)%9) }

// Cube is the color of each of the 54 Stickers as currently seen, indexed by
// Sticker. Cubes are values: Apply returns a new one, and == compares states.
type Cube [54]Color

// Solved returns a solved Cube in the standard orientation.
func Solved() Cube { return fromState(puzzle.Solved()) }

// String prints the state as six space-separated groups of nine color
// letters, one per face in index order.
func (c Cube) String() string { return toState(c).String() }

// ParseCube parses a state in the format String prints. It checks the format,
// not whether the state can be reached by Moves.
func ParseCube(state string) (Cube, error) {
	s, err := puzzle.ParseState(state)
	if err != nil {
		return Cube{}, fmt.Errorf("cube: %w", err)
	}
	return fromState(s), nil
}

// Apply returns the Cube after the Moves, in order.
func (c Cube) Apply(moves ...Move) Cube {
	if len(moves) == 0 {
		return c
	}
	return fromState(toState(c).Apply(toEngineMoves(moves)...))
}

// ApplyPocket returns the Cube after the Moves, in order, applied with
// corner-only (2x2 Pocket Cube) semantics: each Move permutes only the 24
// corner Stickers and leaves the 30 Phantom Stickers (edges and centers)
// frozen. A Move's corner permutation is exactly its 3x3 permutation, so the
// 2x2 solves with the 3x3 engine (ADR 0005). Only the face Turns R L U D F B
// and their primes and doubles make sense for a 2x2; middle-Layer Moves (M E S)
// move no corners and Cube rotations are not corner-only, so passing them is a
// programming error rather than a Pocket Cube Move.
func (c Cube) ApplyPocket(moves ...Move) Cube {
	for _, m := range moves {
		c = permute(c, cornerMovePerm(m))
	}
	return c
}

// IsSolved reports whether every face is a single color, in any orientation.
func (c Cube) IsSolved() bool { return toState(c).IsSolved() }
