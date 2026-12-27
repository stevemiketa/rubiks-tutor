package cube_test

import (
	"reflect"
	"slices"
	"testing"

	"github.com/stevemiketa/rubiks-tutor/internal/cube"
	"github.com/stevemiketa/rubiks-tutor/internal/engine"
)

func TestPiecePositionFindsThePieceUnderASticker(t *testing.T) {
	for _, tc := range []struct {
		n         int
		face      string
		row, col  int
		want      engine.Vec
		whichOnes string
	}{
		{3, "F", 1, 1, engine.Vec{0, 0, 1}, "the center of F"},
		{3, "U", 2, 2, engine.Vec{1, 1, 1}, "the corner on U, F and R"},
		{2, "R", 0, 0, engine.Vec{0.5, 0.5, 0.5}, "the corner on U, F and R"},
		{4, "F", 0, 0, engine.Vec{-1.5, 1.5, 1.5}, "the corner on U, F and L"},
		{4, "F", 1, 2, engine.Vec{0.5, 0.5, 1.5}, "F's center above and right of the middle"},
		{4, "D", 0, 1, engine.Vec{-0.5, -1.5, 1.5}, "the edge on D and F left of the middle"},
	} {
		if got := cube.PiecePosition(tc.n, cube.FaceNamed(tc.face), tc.row, tc.col); got != tc.want {
			t.Errorf("size %d, %s row %d column %d: Piece at %v; want %s at %v", tc.n, tc.face, tc.row, tc.col, got, tc.whichOnes, tc.want)
		}
	}
}

func TestStickersAreListedFaceByFaceAndRowByRow(t *testing.T) {
	stickers := cube.Stickers(4)
	if len(stickers) != 96 {
		t.Fatalf("a Cube of size 4 has %d Stickers; want 96", len(stickers))
	}
	for _, tc := range []struct {
		index int
		want  engine.Sticker
	}{
		// U's first, seen from above with B at the top: the back left corner.
		{0, engine.Sticker{Face: "U", Position: engine.Vec{-1.5, 2, -1.5}, Normal: engine.Vec{0, 1, 0}}},
		// F, row 1, column 2: a center.
		{2*16 + 1*4 + 2, engine.Sticker{Face: "F", Position: engine.Vec{0.5, 0.5, 2}, Normal: engine.Vec{0, 0, 1}}},
		// B's last, seen from behind with U at the top: the down back left corner.
		{95, engine.Sticker{Face: "B", Position: engine.Vec{-1.5, -1.5, -2}, Normal: engine.Vec{0, 0, -1}}},
	} {
		if got := stickers[tc.index]; got != tc.want {
			t.Errorf("Sticker %d is %+v; want %+v", tc.index, got, tc.want)
		}
	}
}

func TestLayerPiecesFindsThePiecesInTheSlabsAtEachDepth(t *testing.T) {
	right, left := engine.Vec{1, 0, 0}, engine.Vec{-1, 0, 0}
	// A row of Pieces across the top front of a Cube, left to right.
	row := func(xs ...float64) []engine.Piece {
		var pieces []engine.Piece
		for _, x := range xs {
			pieces = append(pieces, engine.Piece{Position: engine.Vec{x, 1, 1}})
		}
		return pieces
	}
	size4, size3, size2 := row(-1.5, -0.5, 0.5, 1.5), row(-1, 0, 1), row(-0.5, 0.5)
	for _, tc := range []struct {
		what   string
		n      int
		pieces []engine.Piece
		axis   engine.Vec
		depths []int
		want   []int
	}{
		{"size 4, R's face slab", 4, size4, right, []int{1}, []int{3}},
		{"size 4, the slab next in from R", 4, size4, right, []int{2}, []int{2}},
		{"size 4, two slabs in from R", 4, size4, right, []int{1, 2}, []int{2, 3}},
		{"size 4, three slabs in from R", 4, size4, right, []int{1, 2, 3}, []int{1, 2, 3}},
		{"size 4, the two inner slabs, from L", 4, size4, left, []int{2, 3}, []int{1, 2}},
		{"size 4, L's face slab", 4, size4, left, []int{1}, []int{0}},
		{"size 3, the middle slab, from L", 3, size3, left, []int{2}, []int{1}},
		{"size 3, R's face slab", 3, size3, right, []int{1}, []int{2}},
		{"size 2, R's face slab", 2, size2, right, []int{1}, []int{1}},
	} {
		if got := cube.LayerPieces(tc.n, tc.pieces, tc.axis, tc.depths...); !slices.Equal(got, tc.want) {
			t.Errorf("%s: Pieces %v; want %v", tc.what, got, tc.want)
		}
	}
}

func TestAStickerLiesHalfAUnitOutFromItsPiece(t *testing.T) {
	for _, tc := range []struct {
		n        int
		face     string
		row, col int
		want     engine.Vec
	}{
		{3, "F", 1, 1, engine.Vec{0, 0, 1.5}},
		{2, "R", 0, 0, engine.Vec{1, 0.5, 0.5}},
		{4, "D", 0, 1, engine.Vec{-0.5, -2, 1.5}},
	} {
		if got := cube.StickerPosition(tc.n, cube.FaceNamed(tc.face), tc.row, tc.col); got != tc.want {
			t.Errorf("size %d, %s row %d column %d: Sticker at %v; want %v", tc.n, tc.face, tc.row, tc.col, got, tc.want)
		}
	}
}

func TestAddMovesGivesEachLayerAndPuzzleRotationAMoveForEveryAmount(t *testing.T) {
	// A Cube of size 4's top front row of Pieces, left to right.
	def := engine.Definition{Pieces: []engine.Piece{
		{Position: engine.Vec{-1.5, 1.5, 1.5}}, {Position: engine.Vec{-0.5, 1.5, 1.5}},
		{Position: engine.Vec{0.5, 1.5, 1.5}}, {Position: engine.Vec{1.5, 1.5, 1.5}},
	}}
	cube.AddMoves(&def, 4, []cube.Layer{
		{Name: "R", Axis: engine.Vec{1, 0, 0}, Depths: []int{1}},
		{Name: "Lw", Axis: engine.Vec{-1, 0, 0}, Depths: []int{1, 2}},
	})

	wantLayers := []engine.Layer{
		{Name: "R", Axis: engine.Vec{1, 0, 0}, Angles: []int{90, -90, 180}, Pieces: []int{3}},
		{Name: "Lw", Axis: engine.Vec{-1, 0, 0}, Angles: []int{90, -90, 180}, Pieces: []int{0, 1}},
	}
	if !reflect.DeepEqual(def.Layers, wantLayers) {
		t.Errorf("Layers %+v; want %+v", def.Layers, wantLayers)
	}
	wantRotations := []engine.Rotation{
		{Name: "x", Axis: engine.Vec{1, 0, 0}, Angles: []int{90, -90, 180}},
		{Name: "y", Axis: engine.Vec{0, 1, 0}, Angles: []int{90, -90, 180}},
		{Name: "z", Axis: engine.Vec{0, 0, 1}, Angles: []int{90, -90, 180}},
	}
	if !reflect.DeepEqual(def.Rotations, wantRotations) {
		t.Errorf("Puzzle rotations %+v; want %+v", def.Rotations, wantRotations)
	}
	var names []string
	for _, m := range def.Moves {
		names = append(names, m.Name)
	}
	if want := []string{"R", "R'", "R2", "Lw", "Lw'", "Lw2", "x", "x'", "x2", "y", "y'", "y2", "z", "z'", "z2"}; !slices.Equal(names, want) {
		t.Errorf("Moves %q; want %q", names, want)
	}
	if got, want := def.Moves[4], (engine.MoveDef{Name: "Lw'", Layer: "Lw", Angle: -90}); got != want {
		t.Errorf("Lw' is %+v; want %+v", got, want)
	}
	if got, want := def.Moves[14], (engine.MoveDef{Name: "z2", Rotation: "z", Angle: 180}); got != want {
		t.Errorf("z2 is %+v; want %+v", got, want)
	}
}

func TestAPiecesKindIsHowManyFacesItTouches(t *testing.T) {
	for faces, want := range map[int]cube.Kind{1: cube.Center, 2: cube.Edge, 3: cube.Corner} {
		if got := cube.Kind(faces); got != want {
			t.Errorf("a Piece on %d faces is a %v; want a %v", faces, got, want)
		}
	}
	for kind, want := range map[cube.Kind]string{cube.Center: "center", cube.Edge: "edge", cube.Corner: "corner"} {
		if got := kind.String(); got != want {
			t.Errorf("a Piece on %d faces is named %q; want %q", int(kind), got, want)
		}
	}
}
