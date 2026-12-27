package cube3x3

import (
	"slices"
	"strings"

	"github.com/stevemiketa/rubiks-tutor/internal/cube"
	"github.com/stevemiketa/rubiks-tutor/internal/engine"
)

// layers gives each Layer's axis, clockwise as seen looking at its face, and
// the depth of its slab along that axis, counted in from that face as
// internal/cube counts it: 1 for an outer Layer, 2 for a middle one.
var layers = []cube.Layer{
	{Name: "R", Axis: engine.Vec{1, 0, 0}, Depths: []int{1}},
	{Name: "L", Axis: engine.Vec{-1, 0, 0}, Depths: []int{1}},
	{Name: "U", Axis: engine.Vec{0, 1, 0}, Depths: []int{1}},
	{Name: "D", Axis: engine.Vec{0, -1, 0}, Depths: []int{1}},
	{Name: "F", Axis: engine.Vec{0, 0, 1}, Depths: []int{1}},
	{Name: "B", Axis: engine.Vec{0, 0, -1}, Depths: []int{1}},
	{Name: "M", Axis: engine.Vec{-1, 0, 0}, Depths: []int{2}},
	{Name: "E", Axis: engine.Vec{0, -1, 0}, Depths: []int{2}},
	{Name: "S", Axis: engine.Vec{0, 0, 1}, Depths: []int{2}},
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
	cube.AddMoves(&def, 3, layers)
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

// pieceName names a Piece by its colors, in the order Piece names list
// them, then its kind.
func pieceName(pieceColors []string) string {
	var names []string
	for _, c := range cube.Colors() {
		if slices.Contains(pieceColors, c.Name) {
			names = append(names, c.Name)
		}
	}
	return strings.Join(names, "-") + " " + cube.Kind(len(names)).String()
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
