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
	names := strings.Split(faceNames, "")
	var position engine.Vec
	for _, name := range names {
		position = add(position, faceNamed(name).normal)
	}
	piece := engine.Piece{Position: position}
	var pieceColors []string
	for _, name := range names {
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

// faceNamed returns the face with this name, such as "U".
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
