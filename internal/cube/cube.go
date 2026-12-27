// Package cube is the geometry every Cube shares, whatever its size. It is a
// shared component, not a Puzzle's module: Puzzles share components, never
// each other's modules, so code that more than one Puzzle uses lives outside
// internal/puzzles, here or in the engine or the Stage library (ADR 0006). It
// names no Puzzle. Each Cube's module builds its definition on it, and keeps
// its own list of Pieces, their names and its list of Layers.
//
// # Faces and Stickers
//
// Space has x toward R, y toward U and z toward F, with the Cube's center at
// the origin. The faces are U R F D L B, in the order a Cube lists its
// Stickers, and each is read row by row as laid out in the standard net
// Kociemba's solver reads: the side faces are seen from outside with U at
// the top edge, U is seen from above with B at its top edge, and D is seen
// from below with F at its top edge. On a Cube of size N, the Sticker in row
// r and column c of face f is indexed f·N² + r·N + c.
//
// With h = (N−1)/2, the Piece under that Sticker sits at h·normal +
// (c−h)·right + (r−h)·down, where right and down are the directions the
// face's columns and rows count up in, and the Sticker lies half a unit
// further out, along the normal. So each face is N/2 from the center.
//
// A solved Cube has white on U, red on R, green on F, yellow on D, orange on
// L and blue on B. Piece names list colors in the order white, yellow, green,
// blue, red, orange.
//
// # Layers and Moves
//
// A Layer turns one or more slabs about one axis, clockwise as seen looking
// at the face the axis points out of. The slabs are counted in from that
// face: depth 1 is the face's own slab, depth 2 the next one in, and so on to
// N, the opposite face's. The Puzzle rotations are x, which turns as R does,
// y as U and z as F. Every Layer and Puzzle rotation turns by the same
// Amounts: clockwise (no suffix), counterclockwise (') or by a half Turn (2).
package cube

import (
	"slices"

	"github.com/stevemiketa/rubiks-tutor/internal/engine"
)

// colors are the six colors, in the order Piece names list them.
var colors = []engine.Color{
	{Name: "white", Letter: "W"},
	{Name: "yellow", Letter: "Y"},
	{Name: "green", Letter: "G"},
	{Name: "blue", Letter: "B"},
	{Name: "red", Letter: "R"},
	{Name: "orange", Letter: "O"},
}

// Colors returns the six colors, in the order Piece names list them.
func Colors() []engine.Color { return slices.Clone(colors) }

// Face is one of a Cube's six faces, as definitions are built from it: the
// engine's face, with the directions in which its columns and rows count up.
type Face struct {
	engine.Face
	Right, Down engine.Vec
}

// faces gives, for each face in Sticker order, its outward normal, its solved
// color, and the directions of increasing column and row in the net.
var faces = []Face{
	{engine.Face{Name: "U", Normal: engine.Vec{0, 1, 0}, Color: "white"}, engine.Vec{1, 0, 0}, engine.Vec{0, 0, 1}},
	{engine.Face{Name: "R", Normal: engine.Vec{1, 0, 0}, Color: "red"}, engine.Vec{0, 0, -1}, engine.Vec{0, -1, 0}},
	{engine.Face{Name: "F", Normal: engine.Vec{0, 0, 1}, Color: "green"}, engine.Vec{1, 0, 0}, engine.Vec{0, -1, 0}},
	{engine.Face{Name: "D", Normal: engine.Vec{0, -1, 0}, Color: "yellow"}, engine.Vec{1, 0, 0}, engine.Vec{0, 0, -1}},
	{engine.Face{Name: "L", Normal: engine.Vec{-1, 0, 0}, Color: "orange"}, engine.Vec{0, 0, 1}, engine.Vec{0, -1, 0}},
	{engine.Face{Name: "B", Normal: engine.Vec{0, 0, -1}, Color: "blue"}, engine.Vec{-1, 0, 0}, engine.Vec{0, -1, 0}},
}

// Faces returns the six faces, in Sticker order: U R F D L B.
func Faces() []Face { return slices.Clone(faces) }

// FaceNamed returns the face with this name, such as "U".
func FaceNamed(name string) Face {
	for _, f := range faces {
		if f.Name == name {
			return f
		}
	}
	panic("cube: no face " + name)
}

// Kind is a kind of Piece, by how many faces it touches: Kind(n) is the kind
// of a Piece with a Sticker on n faces.
type Kind int

// The kinds of Piece: a center touches one face, an edge two and a corner
// three.
const (
	Center Kind = 1 + iota
	Edge
	Corner
)

// String names the kind as Piece names end with it, such as "edge".
func (k Kind) String() string {
	return [...]string{Center: "center", Edge: "edge", Corner: "corner"}[k]
}

// Rotation is one of a Cube's Puzzle rotations.
type Rotation struct {
	Name string     // such as "x"
	Axis engine.Vec // the axis it turns about, clockwise as seen from its tip
}

// Rotations returns the Puzzle rotations: x turns as R does, y as U and z as
// F.
func Rotations() []Rotation {
	return []Rotation{{"x", engine.Vec{1, 0, 0}}, {"y", engine.Vec{0, 1, 0}}, {"z", engine.Vec{0, 0, 1}}}
}

// Amount is an angle every Layer and Puzzle rotation of a Cube turns by.
type Amount struct {
	Angle  int    // in degrees, clockwise
	Suffix string // what it adds to the Layer's or rotation's name in a Move's, such as "'"
}

// Amounts returns the angles every Layer and Puzzle rotation turns by, in the
// order a Cube lists its Moves.
func Amounts() []Amount { return []Amount{{90, ""}, {-90, "'"}, {180, "2"}} }

// Layer is one of a Cube's Layers, as its module lists them: its name, its
// axis, clockwise as seen looking at the face it points out of, and the
// depths of the slabs it turns along that axis, counted in from that face as
// LayerPieces counts them.
type Layer struct {
	Name   string
	Axis   engine.Vec
	Depths []int
}

// AddMoves adds layers to def, a Cube of size n whose Pieces it already
// lists, then the Puzzle rotations, and a Move for every Amount of each, in
// the order a Cube lists its Moves: Layer by Layer, then rotation by
// rotation, each clockwise, counterclockwise, then by a half Turn.
func AddMoves(def *engine.Definition, n int, layers []Layer) {
	for _, l := range layers {
		layer := engine.Layer{Name: l.Name, Axis: l.Axis, Pieces: LayerPieces(n, def.Pieces, l.Axis, l.Depths...)}
		for _, a := range Amounts() {
			layer.Angles = append(layer.Angles, a.Angle)
			def.Moves = append(def.Moves, engine.MoveDef{Name: l.Name + a.Suffix, Layer: l.Name, Angle: a.Angle})
		}
		def.Layers = append(def.Layers, layer)
	}
	for _, r := range Rotations() {
		rotation := engine.Rotation{Name: r.Name, Axis: r.Axis}
		for _, a := range Amounts() {
			rotation.Angles = append(rotation.Angles, a.Angle)
			def.Moves = append(def.Moves, engine.MoveDef{Name: r.Name + a.Suffix, Rotation: r.Name, Angle: a.Angle})
		}
		def.Rotations = append(def.Rotations, rotation)
	}
}

// Stickers returns every Sticker of a Cube of size n, in its place on the
// solved Cube, in index order: face by face, then row by row.
func Stickers(n int) []engine.Sticker {
	var stickers []engine.Sticker
	for _, f := range faces {
		for row := range n {
			for col := range n {
				stickers = append(stickers, engine.Sticker{Face: f.Name, Position: StickerPosition(n, f, row, col), Normal: f.Normal})
			}
		}
	}
	return stickers
}

// LayerPieces returns the index of each of pieces, in their places on the
// solved Cube of size n, that is in the slabs at these depths along axis.
// Depth counts in from the face that axis points out of: 1 is that face's own
// slab, 2 the next one in, and so on to n, the opposite face's.
func LayerPieces(n int, pieces []engine.Piece, axis engine.Vec, depths ...int) []int {
	h := float64(n-1) / 2
	var in []int
	for i, p := range pieces {
		for _, d := range depths {
			if p.Position.Dot(axis) == h-float64(d-1) {
				in = append(in, i)
				break
			}
		}
	}
	return in
}

// PiecePosition returns the center of the Piece under the Sticker in this row
// and column of face f, on a Cube of size n.
func PiecePosition(n int, f Face, row, col int) engine.Vec {
	h := float64(n-1) / 2
	return f.Normal.Scale(h).Add(f.Right.Scale(float64(col) - h)).Add(f.Down.Scale(float64(row) - h))
}

// StickerPosition returns the center of the Sticker in this row and column of
// face f, on a Cube of size n: half a unit out from its Piece's.
func StickerPosition(n int, f Face, row, col int) engine.Vec {
	return PiecePosition(n, f, row, col).Add(f.Normal.Scale(0.5))
}
