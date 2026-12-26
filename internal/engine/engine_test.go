package engine_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/stevemiketa/rubiks-tutor/internal/engine"
	"github.com/stevemiketa/rubiks-tutor/internal/puzzles/cube3x3"
)

func TestNewAcceptsThe3x3(t *testing.T) {
	if _, err := engine.New(cube3x3.Definition()); err != nil {
		t.Fatal(err)
	}
}

func TestStateOfMakesTheStateWithThoseColors(t *testing.T) {
	p := cube3x3.Puzzle()
	colors := make([]int, 54) // all white, the first color
	colors[4] = 1             // but a yellow U center
	s, err := p.StateOf(colors)
	if err != nil {
		t.Fatal(err)
	}
	want := "WWWWYWWWW WWWWWWWWW WWWWWWWWW WWWWWWWWW WWWWWWWWW WWWWWWWWW"
	if got := s.String(); got != want {
		t.Errorf("StateOf(...) = %s; want %s", got, want)
	}
	if got := s.Apply(p.MustParseMoves("x'")...).Color(22); got != 1 {
		t.Errorf("after x', the F center is color %d; want the yellow (1) that was on U", got)
	}
}

func TestStateOfRejectsColorsThatDontFit(t *testing.T) {
	p := cube3x3.Puzzle()
	for name, colors := range map[string][]int{
		"too few":       make([]int, 53),
		"too many":      make([]int, 55),
		"unknown color": append(make([]int, 53), 6),
		"negative":      append(make([]int, 53), -1),
	} {
		if _, err := p.StateOf(colors); err == nil {
			t.Errorf("StateOf accepted %s", name)
		}
	}
}

func TestPermSaysWhereAMoveTakesEachSticker(t *testing.T) {
	p := cube3x3.Puzzle()
	perm := p.MustParseMoves("U")[0].Perm()
	// U turns the front's top row to the left face: F0 F1 F2 go to L0 L1
	// L2, and the U corners turn round, U0 to U2.
	for from, to := range map[int]int{18: 36, 19: 37, 20: 38, 0: 2, 4: 4, 22: 22} {
		if perm[from] != to {
			t.Errorf("U takes Sticker %d to %d; want %d", from, perm[from], to)
		}
	}
	perm[0] = 99
	if p.MustParseMoves("U")[0].Perm()[0] == 99 {
		t.Error("changing what Perm returned changed the Move")
	}
}

// moveNamed returns the index of the Move with this name in def.
func moveNamed(def engine.Definition, name string) int {
	return slices.IndexFunc(def.Moves, func(m engine.MoveDef) bool { return m.Name == name })
}

func layerNamed(def engine.Definition, name string) int {
	return slices.IndexFunc(def.Layers, func(l engine.Layer) bool { return l.Name == name })
}

// withoutMoves drops the named Moves from def.
func withoutMoves(def *engine.Definition, names ...string) {
	def.Moves = slices.DeleteFunc(def.Moves, func(m engine.MoveDef) bool { return slices.Contains(names, m.Name) })
}

func TestNewRejectsABrokenDefinition(t *testing.T) {
	for _, tc := range []struct {
		name  string
		spoil func(def *engine.Definition)
		want  string // text the error must contain, naming the problem
	}{
		{"no id", func(def *engine.Definition) { def.ID = "" }, "id"},
		{"two colors with one letter", func(def *engine.Definition) { def.Colors[1].Letter = "W" }, `"W"`},
		{"a color letter of two characters", func(def *engine.Definition) { def.Colors[0].Letter = "Wh" }, `"Wh"`},
		{"two colors with one name", func(def *engine.Definition) { def.Colors[1].Name = "white" }, `"white"`},
		{"a face of an unknown color", func(def *engine.Definition) { def.Faces[0].Color = "pink" }, `"pink"`},
		{"two faces with one name", func(def *engine.Definition) { def.Faces[1].Name = "U" }, `"U"`},
		{"a face with no Stickers", func(def *engine.Definition) {
			def.Faces = append(def.Faces, engine.Face{Name: "X", Normal: engine.Vec{1, 0, 0}, Color: "white"})
		}, `"X"`},
		{"a Sticker on an unknown face", func(def *engine.Definition) { def.Stickers[0].Face = "X" }, `"X"`},
		{"Stickers out of face order", func(def *engine.Definition) {
			def.Stickers[8], def.Stickers[9] = def.Stickers[9], def.Stickers[8]
		}, "face order"},
		{"two Stickers in one place", func(def *engine.Definition) { def.Stickers[1] = def.Stickers[0] }, "Sticker 1"},
		{"a Sticker normal that is not a unit vector", func(def *engine.Definition) {
			def.Stickers[0].Normal = engine.Vec{0, 2, 0}
		}, "unit"},
		{"a Sticker in no Piece", func(def *engine.Definition) { def.Pieces = def.Pieces[1:] }, "Sticker 4"},
		{"a Sticker in two Pieces", func(def *engine.Definition) {
			def.Pieces[1].Stickers = append(def.Pieces[1].Stickers, 4)
		}, "Sticker 4"},
		{"a Piece with no Stickers", func(def *engine.Definition) {
			def.Pieces = append(def.Pieces, engine.Piece{Name: "ghost"})
		}, `"ghost"`},
		{"two Pieces with one name", func(def *engine.Definition) { def.Pieces[1].Name = def.Pieces[0].Name }, def0Piece()},
		{"two Layers with one name", func(def *engine.Definition) { def.Layers[1].Name = "R" }, `"R"`},
		{"a Layer axis that is not a unit vector", func(def *engine.Definition) {
			def.Layers[0].Axis = engine.Vec{2, 0, 0}
		}, "unit"},
		{"a Layer of an unknown Piece", func(def *engine.Definition) {
			def.Layers[0].Pieces = append(def.Layers[0].Pieces, 99)
		}, "99"},
		{"a Layer that turns a Piece out of itself", func(def *engine.Definition) {
			r := layerNamed(*def, "R")
			def.Layers[r].Pieces = append(def.Layers[r].Pieces, 0) // the U center
		}, `"R"`},
		{"a Layer angle that moves Stickers where there are none", func(def *engine.Definition) {
			r := layerNamed(*def, "R")
			def.Layers[r].Angles = append(def.Layers[r].Angles, 45)
			def.Moves = append(def.Moves, engine.MoveDef{Name: "R/2", Layer: "R", Angle: 45})
		}, `"R/2"`},
		{"a Layer angle that no Move names", func(def *engine.Definition) { withoutMoves(def, "R2") }, `"R"`},
		{"two Moves with one name", func(def *engine.Definition) { def.Moves[moveNamed(*def, "R'")].Name = "R" }, `"R"`},
		{"two Moves for one Layer angle", func(def *engine.Definition) {
			def.Moves = append(def.Moves, engine.MoveDef{Name: "Rcw", Layer: "R", Angle: 90})
		}, `"Rcw"`},
		{"a Move name with a space in it", func(def *engine.Definition) { def.Moves[0].Name = "R R" }, `"R R"`},
		{"an empty Move name", func(def *engine.Definition) { def.Moves[0].Name = "" }, `""`},
		{"a Move of an unknown Layer", func(def *engine.Definition) { def.Moves[0].Layer = "Q" }, `"Q"`},
		{"a Move of both a Layer and a Puzzle rotation", func(def *engine.Definition) {
			def.Moves[0].Rotation = "x"
		}, `"R"`},
		{"a Move angle its Layer does not allow", func(def *engine.Definition) {
			def.Moves[moveNamed(*def, "R2")].Angle = 270
		}, `"R2"`},
		{"a Move that nothing undoes", func(def *engine.Definition) {
			withoutMoves(def, "R'")
			r := layerNamed(*def, "R")
			def.Layers[r].Angles = []int{90, 180}
		}, `"R"`},
		{"Moves that a Puzzle rotation takes outside the Moves", func(def *engine.Definition) {
			withoutMoves(def, "S", "S'", "S2")
			def.Layers = slices.DeleteFunc(def.Layers, func(l engine.Layer) bool { return l.Name == "S" })
		}, `rotated by "x"`},
		{"two Moves that reorder the Stickers alike", func(def *engine.Definition) {
			r := def.Layers[layerNamed(*def, "R")]
			r.Name = "R*"
			def.Layers = append(def.Layers, r)
			for _, a := range []struct {
				name  string
				angle int
			}{{"R*", 90}, {"R*'", -90}, {"R*2", 180}} {
				def.Moves = append(def.Moves, engine.MoveDef{Name: a.name, Layer: "R*", Angle: a.angle})
			}
		}, `"R*"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			def := cube3x3.Definition()
			tc.spoil(&def)
			_, err := engine.New(def)
			if err == nil {
				t.Fatal("New accepted it")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("New: %v; want an error naming %s", err, tc.want)
			}
		})
	}
}

// def0Piece is the name of the 3×3's first Piece, quoted.
func def0Piece() string { return `"` + cube3x3.Definition().Pieces[0].Name + `"` }
