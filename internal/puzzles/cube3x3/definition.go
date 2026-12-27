package cube3x3

import (
	"slices"
	"strings"

	"github.com/stevemiketa/rubiks-tutor/internal/cube"
	"github.com/stevemiketa/rubiks-tutor/internal/engine"
)

// colors are the six colors, in the order Piece names list them.
var colors = cube.Colors()

// layers gives each Layer's axis, clockwise as seen looking at its face, and
// the depth of its slab along that axis, counted in from that face as
// internal/cube counts it: 1 for an outer Layer, 2 for a middle one.
var layers = []struct {
	name  string
	axis  engine.Vec
	depth int
}{
	{"R", engine.Vec{1, 0, 0}, 1}, {"L", engine.Vec{-1, 0, 0}, 1},
	{"U", engine.Vec{0, 1, 0}, 1}, {"D", engine.Vec{0, -1, 0}, 1},
	{"F", engine.Vec{0, 0, 1}, 1}, {"B", engine.Vec{0, 0, -1}, 1},
	{"M", engine.Vec{-1, 0, 0}, 2}, {"E", engine.Vec{0, -1, 0}, 2}, {"S", engine.Vec{0, 0, 1}, 2},
}

// pieceFaces lists the Pieces by the faces they touch: the centers, the
// edges and the corners, in the order the package doc gives.
var pieceFaces = func() []string {
	var names []string
	for _, f := range cube.Faces() {
		names = append(names, f.Name)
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
	def := engine.Definition{ID: "3x3", Colors: cube.Colors(), Stickers: cube.Stickers(3)}
	for _, f := range cube.Faces() {
		def.Faces = append(def.Faces, f.Face)
	}
	for _, name := range pieceFaces {
		def.Pieces = append(def.Pieces, pieceTouching(def, name))
	}
	for _, l := range layers {
		layer := engine.Layer{Name: l.name, Axis: l.axis, Pieces: cube.LayerPieces(3, def.Pieces, l.axis, l.depth)}
		for _, a := range cube.Amounts() {
			layer.Angles = append(layer.Angles, a.Angle)
			def.Moves = append(def.Moves, engine.MoveDef{Name: l.name + a.Suffix, Layer: l.name, Angle: a.Angle})
		}
		def.Layers = append(def.Layers, layer)
	}
	for _, r := range cube.Rotations() {
		rotation := engine.Rotation{Name: r.Name, Axis: r.Axis}
		for _, a := range cube.Amounts() {
			rotation.Angles = append(rotation.Angles, a.Angle)
			def.Moves = append(def.Moves, engine.MoveDef{Name: r.Name + a.Suffix, Rotation: r.Name, Angle: a.Angle})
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
		position = position.Add(cube.FaceNamed(name).Normal)
	}
	piece := engine.Piece{Position: position}
	var pieceColors []string
	for _, name := range names {
		f := cube.FaceNamed(name)
		s := slices.IndexFunc(def.Stickers, func(s engine.Sticker) bool {
			return s.Face == f.Name && s.Position == position.Add(f.Normal.Scale(0.5))
		})
		piece.Stickers = append(piece.Stickers, s)
		pieceColors = append(pieceColors, f.Color)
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
