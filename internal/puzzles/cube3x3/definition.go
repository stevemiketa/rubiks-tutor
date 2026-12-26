// Package cube3x3 is the 3×3 Puzzle's module (ADR 0005). It defines the 3×3
// on the shared engine in internal/engine; `go generate` writes that
// definition as JSON for the 3×3's web module in web/src/puzzles/3x3.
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
// as F; x turns as R does, y as U and z as F. There are no wide Turns.
package cube3x3

import (
	"slices"
	"strings"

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

// face is one of the six faces, as the definition is built from them.
type face struct {
	name                string
	normal, right, down engine.Vec
	color               string
}

// faces gives, for each face in Sticker order, its outward normal, the
// directions of increasing column and row in the net, and its solved color.
var faces = []face{
	{"U", engine.Vec{0, 1, 0}, engine.Vec{1, 0, 0}, engine.Vec{0, 0, 1}, "white"},
	{"R", engine.Vec{1, 0, 0}, engine.Vec{0, 0, -1}, engine.Vec{0, -1, 0}, "red"},
	{"F", engine.Vec{0, 0, 1}, engine.Vec{1, 0, 0}, engine.Vec{0, -1, 0}, "green"},
	{"D", engine.Vec{0, -1, 0}, engine.Vec{1, 0, 0}, engine.Vec{0, 0, -1}, "yellow"},
	{"L", engine.Vec{-1, 0, 0}, engine.Vec{0, 0, 1}, engine.Vec{0, -1, 0}, "orange"},
	{"B", engine.Vec{0, 0, -1}, engine.Vec{-1, 0, 0}, engine.Vec{0, -1, 0}, "blue"},
}

// layers gives each Layer's axis, clockwise as seen looking at its face, and
// where along that axis its Pieces are: 1 for an outer Layer, 0 for a middle
// one.
var layers = []struct {
	name  string
	axis  engine.Vec
	depth float64
}{
	{"R", engine.Vec{1, 0, 0}, 1}, {"L", engine.Vec{-1, 0, 0}, 1},
	{"U", engine.Vec{0, 1, 0}, 1}, {"D", engine.Vec{0, -1, 0}, 1},
	{"F", engine.Vec{0, 0, 1}, 1}, {"B", engine.Vec{0, 0, -1}, 1},
	{"M", engine.Vec{-1, 0, 0}, 0}, {"E", engine.Vec{0, -1, 0}, 0}, {"S", engine.Vec{0, 0, 1}, 0},
}

// rotations gives each Puzzle rotation's axis: x turns as R does, y as U and
// z as F.
var rotations = []struct {
	name string
	axis engine.Vec
}{
	{"x", engine.Vec{1, 0, 0}}, {"y", engine.Vec{0, 1, 0}}, {"z", engine.Vec{0, 0, 1}},
}

// amounts are the angles every Layer and rotation turns by, each with its
// notation suffix, in the order the Moves list them.
var amounts = []struct {
	angle  int
	suffix string
}{{90, ""}, {-90, "'"}, {180, "2"}}

// pieceFaces lists the Pieces by the faces they touch: the centers, the
// edges and the corners, in the order the package doc gives.
var pieceFaces = func() []string {
	var names []string
	for _, f := range faces {
		names = append(names, f.name)
	}
	for _, tier := range []string{"U", "D"} {
		for _, side := range []string{"F", "R", "B", "L"} {
			names = append(names, tier+side)
		}
	}
	for _, fb := range []string{"F", "B"} {
		for _, rl := range []string{"R", "L"} {
			names = append(names, fb+rl)
		}
	}
	for _, tier := range []string{"U", "D"} {
		for _, fb := range []string{"F", "B"} {
			for _, rl := range []string{"R", "L"} {
				names = append(names, tier+fb+rl)
			}
		}
	}
	return names
}()

// Definition returns the 3×3's definition.
func Definition() engine.Definition {
	def := engine.Definition{ID: "3x3", Colors: slices.Clone(colors)}
	for _, f := range faces {
		def.Faces = append(def.Faces, engine.Face{Name: f.name, Normal: f.normal, Color: f.color})
	}
	for _, f := range faces {
		for row := range 3 {
			for col := range 3 {
				piece := add(f.normal, scale(f.right, float64(col-1)), scale(f.down, float64(row-1)))
				def.Stickers = append(def.Stickers, engine.Sticker{
					Face:     f.name,
					Position: add(piece, scale(f.normal, 0.5)),
					Normal:   f.normal,
				})
			}
		}
	}
	for _, name := range pieceFaces {
		def.Pieces = append(def.Pieces, pieceTouching(def, name))
	}
	for _, l := range layers {
		layer := engine.Layer{Name: l.name, Axis: l.axis}
		for i, piece := range def.Pieces {
			if dot(piece.Position, l.axis) == l.depth {
				layer.Pieces = append(layer.Pieces, i)
			}
		}
		for _, a := range amounts {
			layer.Angles = append(layer.Angles, a.angle)
			def.Moves = append(def.Moves, engine.MoveDef{Name: l.name + a.suffix, Layer: l.name, Angle: a.angle})
		}
		def.Layers = append(def.Layers, layer)
	}
	for _, r := range rotations {
		rotation := engine.Rotation{Name: r.name, Axis: r.axis}
		for _, a := range amounts {
			rotation.Angles = append(rotation.Angles, a.angle)
			def.Moves = append(def.Moves, engine.MoveDef{Name: r.name + a.suffix, Rotation: r.name, Angle: a.angle})
		}
		def.Rotations = append(def.Rotations, rotation)
	}
	return def
}

// pieceTouching returns the Piece that touches the named faces, such as
// "UFR", with its Stickers in that order of faces.
func pieceTouching(def engine.Definition, faceNames string) engine.Piece {
	var position engine.Vec
	for _, name := range strings.Split(faceNames, "") {
		position = add(position, faceNamed(name).normal)
	}
	piece := engine.Piece{Position: position}
	var pieceColors []string
	for _, name := range strings.Split(faceNames, "") {
		f := faceNamed(name)
		s := slices.IndexFunc(def.Stickers, func(s engine.Sticker) bool {
			return s.Face == f.name && s.Position == add(position, scale(f.normal, 0.5))
		})
		piece.Stickers = append(piece.Stickers, s)
		pieceColors = append(pieceColors, f.color)
	}
	piece.Name = pieceName(pieceColors)
	return piece
}

// pieceName names a Piece by its colors, in the order colors lists them,
// then its kind.
func pieceName(pieceColors []string) string {
	var names []string
	for _, c := range colors {
		if slices.Contains(pieceColors, c.Name) {
			names = append(names, c.Name)
		}
	}
	kind := [...]string{1: "center", 2: "edge", 3: "corner"}[len(names)]
	return strings.Join(names, "-") + " " + kind
}

func faceNamed(name string) face {
	for _, f := range faces {
		if f.name == name {
			return f
		}
	}
	panic("cube3x3: no face " + name)
}

func add(vs ...engine.Vec) engine.Vec {
	var sum engine.Vec
	for _, v := range vs {
		for i := range sum {
			sum[i] += v[i]
		}
	}
	return sum
}

func scale(v engine.Vec, k float64) engine.Vec { return engine.Vec{v[0] * k, v[1] * k, v[2] * k} }

func dot(a, b engine.Vec) float64 { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }

// puzzle is the 3×3, built once.
var puzzle = func() *engine.Puzzle {
	p, err := engine.New(Definition())
	if err != nil {
		panic(err)
	}
	return p
}()

// Puzzle returns the 3×3 on the engine.
func Puzzle() *engine.Puzzle { return puzzle }
