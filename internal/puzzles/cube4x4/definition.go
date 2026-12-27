package cube4x4

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/stevemiketa/rubiks-tutor/internal/cube"
	"github.com/stevemiketa/rubiks-tutor/internal/engine"
)

// size is the number of Stickers along each edge of a face.
const size = 4

// layer is one of the 4×4's Layers: its axis, clockwise as seen looking at
// the face it points out of, and the depths of the slabs it turns along that
// axis, counted in from that face as internal/cube counts them: 1 for the
// face's own slab, 2 for the Inner slab next to it, and 3 for the Inner slab
// next to the opposite face.
type layer struct {
	name   string
	axis   engine.Vec
	depths []int
}

// layers lists the Layers face Turns first, then Inner slabs alone, Wide
// Turns two and three slabs deep, and both Inner slabs together. Every kind
// of Layer is on all six faces, as the engine needs every Move to still be a
// Move after any Puzzle rotation (ADR 0007).
var layers = func() []layer {
	var ls []layer
	for _, kind := range []struct {
		prefix, suffix string
		depths         []int
	}{
		{"", "", []int{1}}, {"2", "", []int{2}}, {"", "w", []int{1, 2}}, {"3", "w", []int{1, 2, 3}},
	} {
		for _, face := range []string{"R", "L", "U", "D", "F", "B"} {
			ls = append(ls, layer{kind.prefix + face + kind.suffix, cube.FaceNamed(face).Normal, kind.depths})
		}
	}
	// M turns as L does, E as D and S as F, as on the 3×3.
	for _, middle := range []struct{ name, turnsAs string }{{"M", "L"}, {"E", "D"}, {"S", "F"}} {
		ls = append(ls, layer{middle.name, cube.FaceNamed(middle.turnsAs).Normal, []int{2, 3}})
	}
	return ls
}()

// pieceFaces lists the places Pieces sit in by the faces they touch: the
// centers, the edges and the corners, in the order the package doc gives.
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

// Definition returns the 4×4's definition.
func Definition() engine.Definition {
	def := engine.Definition{ID: "4x4", Colors: cube.Colors(), Stickers: cube.Stickers(size)}
	for _, f := range cube.Faces() {
		def.Faces = append(def.Faces, f.Face)
	}
	for _, names := range pieceFaces {
		def.Pieces = append(def.Pieces, piecesTouching(def, names)...)
	}
	for _, l := range layers {
		el := engine.Layer{Name: l.name, Axis: l.axis, Pieces: cube.LayerPieces(size, def.Pieces, l.axis, l.depths...)}
		for _, a := range cube.Amounts() {
			el.Angles = append(el.Angles, a.Angle)
			def.Moves = append(def.Moves, engine.MoveDef{Name: l.name + a.Suffix, Layer: l.name, Angle: a.Angle})
		}
		def.Layers = append(def.Layers, el)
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

// piecesTouching returns the Pieces that touch exactly the named faces, such
// as the two edges that touch "UF", in the order of their Stickers on the
// first of those faces. Each Piece's Stickers are in that order of faces.
func piecesTouching(def engine.Definition, faceNames string) []engine.Piece {
	names := strings.Split(faceNames, "")
	first := cube.FaceNamed(names[0])
	var pieces []engine.Piece
	for row := range size {
		for col := range size {
			position := cube.PiecePosition(size, first, row, col)
			if !slices.Equal(facesTouchedAt(position), slices.Sorted(slices.Values(names))) {
				continue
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
			piece.Name = pieceName(pieceColors, position)
			pieces = append(pieces, piece)
		}
	}
	return pieces
}

// facesTouchedAt returns the names of the faces a Piece at this position
// touches, sorted.
func facesTouchedAt(position engine.Vec) []string {
	h := float64(size-1) / 2
	var names []string
	for _, f := range cube.Faces() {
		if position.Dot(f.Normal) == h {
			names = append(names, f.Name)
		}
	}
	slices.Sort(names)
	return names
}

// pieceName names a Piece by its colors, in the order Piece names list them,
// then its kind, then its position, since two edges and four centers share
// their colors: "white-green edge at (-0.5, 1.5, 1.5)".
func pieceName(pieceColors []string, position engine.Vec) string {
	var names []string
	for _, c := range cube.Colors() {
		if slices.Contains(pieceColors, c.Name) {
			names = append(names, c.Name)
		}
	}
	kind := [...]string{1: "center", 2: "edge", 3: "corner"}[len(names)]
	coordinate := func(i int) string { return strconv.FormatFloat(position[i], 'f', -1, 64) }
	return fmt.Sprintf("%s %s at (%s, %s, %s)", strings.Join(names, "-"), kind, coordinate(0), coordinate(1), coordinate(2))
}

// puzzle is the 4×4, built once.
var puzzle = func() *engine.Puzzle {
	p, err := engine.New(Definition())
	if err != nil {
		panic(err)
	}
	return p
}()

// Puzzle returns the 4×4 on the engine.
func Puzzle() *engine.Puzzle { return puzzle }
