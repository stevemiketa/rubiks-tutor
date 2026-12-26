package pyraminx

import (
	"math"
	"slices"
	"strings"

	"github.com/stevemiketa/rubiks-tutor/internal/engine"
)

// colors are the four colors, in face order: green in front and yellow at
// the bottom, as WCA Regulation 4d2 holds the Pyraminx to scramble it, and
// red and blue on L and R, as TNoodle's PyraminxPuzzle colors them.
var colors = []engine.Color{
	{Name: "green", Letter: "G"},
	{Name: "yellow", Letter: "Y"},
	{Name: "red", Letter: "R"},
	{Name: "blue", Letter: "B"},
}

// vertices gives the direction of each vertex from the center, on the unit
// sphere: U straight up, and L, R and B a third of the way down, so that the
// face they make is level (WCA Regulation 12e1), with L and R at the front.
var vertices = map[string]engine.Vec{
	"U": {0, 1, 0},
	"L": {-math.Sqrt(6) / 3, -1.0 / 3, math.Sqrt(2) / 3},
	"R": {math.Sqrt(6) / 3, -1.0 / 3, math.Sqrt(2) / 3},
	"B": {0, -1.0 / 3, -2 * math.Sqrt(2) / 3},
}

// faces gives, for each face in Sticker order, its corners, clockwise as
// seen from outside starting from the one its Sticker 0 is at, and its
// solved color. The order and corners are TNoodle's PyraminxPuzzle image
// layout, so its Sticker tables index the same Stickers.
var faces = []struct {
	name    string
	corners [3]string
	color   string
}{
	{"F", [3]string{"U", "R", "L"}, "green"},
	{"D", [3]string{"L", "R", "B"}, "yellow"},
	{"L", [3]string{"B", "U", "L"}, "red"},
	{"R", [3]string{"U", "B", "R"}, "blue"},
}

// stickersByCorner gives a face's three Stickers by each corner, in index
// order: the small triangle at the corner, which is on the tip; the one
// beside it pointing the other way, on the center; and the one in the middle
// of the edge to the next corner, on the edge Piece. Each says where it is,
// weighing the corner, the next corner and the other corner, and which Piece
// it is on.
var stickersByCorner = []struct {
	weights [3]float64
	piece   func(corner, next string) piece
}{
	{[3]float64{7.0 / 9, 1.0 / 9, 1.0 / 9}, func(corner, _ string) piece { return piece{"tip", corner, ""} }},
	{[3]float64{5.0 / 9, 2.0 / 9, 2.0 / 9}, func(corner, _ string) piece { return piece{"center", corner, ""} }},
	{[3]float64{4.0 / 9, 4.0 / 9, 1.0 / 9}, edge},
}

// piece is one of the Pieces, by its kind and the vertices it is at.
type piece struct {
	kind string // "tip", "center" or "edge"
	a, b string // the vertex a tip or center is at, or the two an edge joins
}

// pieces lists the Pieces in order: the tips, the centers, then the edges.
var pieces = []piece{
	{"tip", "U", ""}, {"tip", "L", ""}, {"tip", "R", ""}, {"tip", "B", ""},
	{"center", "U", ""}, {"center", "L", ""}, {"center", "R", ""}, {"center", "B", ""},
	{"edge", "U", "L"}, {"edge", "U", "R"}, {"edge", "U", "B"},
	{"edge", "L", "R"}, {"edge", "L", "B"}, {"edge", "R", "B"},
}

// edge returns the edge Piece joining two vertices, given either way round.
func edge(v, w string) piece {
	for _, p := range pieces {
		if p.kind == "edge" && (p.a == v && p.b == w || p.a == w && p.b == v) {
			return p
		}
	}
	panic("pyraminx: no edge " + v + w)
}

// position returns the center of the Piece's part of the tetrahedron: a
// tip is the small tetrahedron at a vertex, a center the octahedron below
// it, and an edge the small tetrahedron in the middle of an edge.
func (p piece) position() engine.Vec {
	switch p.kind {
	case "tip":
		return scale(vertices[p.a], 2.0/3)
	case "center":
		return scale(vertices[p.a], 1.0/3)
	default:
		return scale(add(vertices[p.a], vertices[p.b]), 1.0/3)
	}
}

// layers gives each Layer, named as WCA Regulation 12e2 names its Turn,
// with its vertex, whose direction is its axis, and the cut it lies beyond.
// The Pyraminx is cut parallel to each face, a third and two thirds of the
// way to it from the vertex opposite. Along that vertex's axis, from the
// vertex at 1 to the face at -1/3, the cuts are at 5/9 and 1/9. So the two
// layers U turns lie beyond 1/9, and the tip u beyond 5/9.
var layers = []struct {
	name, vertex string
	cut          float64
}{
	{"U", "U", 1.0 / 9}, {"L", "L", 1.0 / 9}, {"R", "R", 1.0 / 9}, {"B", "B", 1.0 / 9},
	{"u", "U", 5.0 / 9}, {"l", "L", 5.0 / 9}, {"r", "R", 5.0 / 9}, {"b", "B", 5.0 / 9},
}

// Definition returns the Pyraminx's definition.
func Definition() engine.Definition {
	def := engine.Definition{ID: "pyraminx", Colors: slices.Clone(colors)}
	var pieceOf []piece // pieceOf[s] is the Piece Sticker s is on
	for _, f := range faces {
		a, b, c := vertices[f.corners[0]], vertices[f.corners[1]], vertices[f.corners[2]]
		normal := unit(add(a, b, c)) // away from the fourth vertex
		def.Faces = append(def.Faces, engine.Face{Name: f.name, Normal: normal, Color: f.color})
		for k := range 3 {
			corner, next, other := f.corners[k], f.corners[(k+1)%3], f.corners[(k+2)%3]
			for _, sticker := range stickersByCorner {
				position := add(
					scale(vertices[corner], sticker.weights[0]),
					scale(vertices[next], sticker.weights[1]),
					scale(vertices[other], sticker.weights[2]),
				)
				def.Stickers = append(def.Stickers, engine.Sticker{Face: f.name, Position: position, Normal: normal})
				pieceOf = append(pieceOf, sticker.piece(corner, next))
			}
		}
	}
	for _, p := range pieces {
		piece := engine.Piece{Position: p.position()}
		var pieceColors []string
		for s, on := range pieceOf {
			if on == p {
				piece.Stickers = append(piece.Stickers, s)
				pieceColors = append(pieceColors, faces[s/9].color)
			}
		}
		piece.Name = strings.Join(pieceColors, "-") + " " + p.kind
		def.Pieces = append(def.Pieces, piece)
	}
	for _, l := range layers {
		axis := vertices[l.vertex]
		layer := engine.Layer{Name: l.name, Axis: axis, Angles: []int{120, -120}}
		for i, piece := range def.Pieces {
			if dot(piece.Position, axis) > l.cut {
				layer.Pieces = append(layer.Pieces, i)
			}
		}
		def.Layers = append(def.Layers, layer)
		// A third clockwise, and primed counterclockwise (WCA Regulations
		// 12e2 and 12e3).
		def.Moves = append(def.Moves,
			engine.MoveDef{Name: l.name, Layer: l.name, Angle: 120},
			engine.MoveDef{Name: l.name + "'", Layer: l.name, Angle: -120},
		)
	}
	// The WCA names no Puzzle rotations for the Pyraminx. These use the
	// bracket notation on the Speedsolving.com wiki's "Pyraminx notation"
	// page: [U] turns the whole Pyraminx the way U turns its Layer.
	for _, v := range []string{"U", "L", "R", "B"} {
		name := "[" + v + "]"
		def.Rotations = append(def.Rotations, engine.Rotation{Name: name, Axis: vertices[v], Angles: []int{120, -120}})
		def.Moves = append(def.Moves,
			engine.MoveDef{Name: name, Rotation: name, Angle: 120},
			engine.MoveDef{Name: "[" + v + "']", Rotation: name, Angle: -120},
		)
	}
	return def
}

// puzzle is the Pyraminx, built once.
var puzzle = func() *engine.Puzzle {
	p, err := engine.New(Definition())
	if err != nil {
		panic(err)
	}
	return p
}()

// Puzzle returns the Pyraminx on the engine.
func Puzzle() *engine.Puzzle { return puzzle }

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

func unit(v engine.Vec) engine.Vec { return scale(v, 1/math.Sqrt(dot(v, v))) }
