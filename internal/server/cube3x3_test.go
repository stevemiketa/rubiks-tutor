package server_test

import (
	"github.com/stevemiketa/rubiks-tutor/internal/engine"
	"github.com/stevemiketa/rubiks-tutor/internal/puzzles/cube3x3"
)

// The 3×3 as the solver tests read it, straight from its definition on the
// engine, so the checks don't share the Method's own helpers. A Sticker is
// face*9 + row*3 + col, with the faces in U R F D L B order and each laid
// out as internal/puzzles/cube3x3/doc.go says.

var the3x3 = cube3x3.Puzzle()

// face is one of the 3×3's faces, by its index in the definition.
type face int

const (
	faceU face = iota
	faceR
	faceF
	faceD
	faceL
	faceB
)

// String returns the face's letter, such as "U".
func (f face) String() string { return "URFDLB"[f : f+1] }

// color is a Sticker color, by its index in the definition's colors.
type color int

const (
	white color = iota
	yellow
	green
	blue
	red
	orange
)

// stickerAt returns the Sticker at a row and column of a face.
func stickerAt(f face, row, col int) int { return int(f)*9 + row*3 + col }

// faceOf returns the face Sticker s is on.
func faceOf(s int) face { return face(s / 9) }

// colorAt returns the color of Sticker s.
func colorAt(st engine.State, s int) color { return color(st.Color(s)) }

// centerOf returns the color of the center of face f.
func centerOf(st engine.State, f face) color { return colorAt(st, stickerAt(f, 1, 1)) }

// slot is one of the 26 places a Piece can be: its Stickers, the first on U
// or D if it has one there, and its position, each of x toward R, y toward U
// and z toward F being -1, 0 or 1.
type slot struct {
	stickers []int
	position engine.Vec
}

// slots are the 3×3's Slots, in the definition's Piece order.
var slots = func() []slot {
	var all []slot
	for _, p := range the3x3.Definition().Pieces {
		all = append(all, slot{stickers: p.Stickers, position: p.Position})
	}
	return all
}()

// stateAfter returns the 3×3 after these Moves, in its notation, from solved.
func stateAfter(notation string) engine.State {
	return the3x3.Solved().Apply(the3x3.MustParseMoves(notation)...)
}

// letterOf returns the letter a Move is written with: its Layer's or Puzzle
// rotation's name, such as "R" for R'.
func letterOf(m engine.Move) string {
	if m.IsRotation() {
		return m.Rotation()
	}
	return m.Layer()
}
