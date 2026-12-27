package cube2x2

import (
	"slices"
	"strings"

	"github.com/stevemiketa/rubiks-tutor/internal/cube"
	"github.com/stevemiketa/rubiks-tutor/internal/engine"
)

// layers gives each Layer's axis, clockwise as seen looking at its face. A
// Layer is the four Pieces on that side of the center: the slab at depth 1
// along its axis, as internal/cube counts it.
var layers = []struct {
	name string
	axis engine.Vec
}{
	{"R", engine.Vec{1, 0, 0}}, {"L", engine.Vec{-1, 0, 0}},
	{"U", engine.Vec{0, 1, 0}}, {"D", engine.Vec{0, -1, 0}},
	{"F", engine.Vec{0, 0, 1}}, {"B", engine.Vec{0, 0, -1}},
}

// pieceFaces lists the Pieces, all corners, by the faces they touch, in the
// order the package doc gives.
var pieceFaces = func() []string {
	var names []string
	for _, tier := range []string{"U", "D"} {
		for _, fb := range []string{"F", "B"} {
			for _, rl := range []string{"R", "L"} {
				names = append(names, tier+fb+rl)
			}
		}
	}
	return names
}()

// Definition returns the 2×2's definition.
func Definition() engine.Definition {
	def := engine.Definition{ID: "2x2", Colors: cube.Colors(), Stickers: cube.Stickers(2)}
	for _, f := range cube.Faces() {
		def.Faces = append(def.Faces, f.Face)
	}
	for _, name := range pieceFaces {
		def.Pieces = append(def.Pieces, pieceTouching(def, name))
	}
	for _, l := range layers {
		layer := engine.Layer{Name: l.name, Axis: l.axis, Pieces: cube.LayerPieces(2, def.Pieces, l.axis, 1)}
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

// pieceTouching returns the corner that touches the named faces, such as
// "UFR", with its Stickers in that order of faces.
func pieceTouching(def engine.Definition, faceNames string) engine.Piece {
	names := strings.Split(faceNames, "")
	var position engine.Vec
	for _, name := range names {
		position = position.Add(cube.FaceNamed(name).Normal.Scale(0.5))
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

// pieceName names a corner by its colors, in the order Piece names list
// them, such as "white-green-red corner".
func pieceName(pieceColors []string) string {
	var names []string
	for _, c := range cube.Colors() {
		if slices.Contains(pieceColors, c.Name) {
			names = append(names, c.Name)
		}
	}
	return strings.Join(names, "-") + " corner"
}

// puzzle is the 2×2, built once.
var puzzle = func() *engine.Puzzle {
	p, err := engine.New(Definition())
	if err != nil {
		panic(err)
	}
	return p
}()

// Puzzle returns the 2×2 on the engine.
func Puzzle() *engine.Puzzle { return puzzle }
