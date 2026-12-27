package cube4x4_test

import (
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stevemiketa/rubiks-tutor/internal/engine"
	"github.com/stevemiketa/rubiks-tutor/internal/engine/enginetest"
	"github.com/stevemiketa/rubiks-tutor/internal/puzzles/cube4x4"
)

// TestEngine runs the checks every Puzzle passes. Among them, every Turn,
// Inner slabs and M E S included, unsolves the solved 4×4, and each Move
// relabels through every Puzzle rotation to another of its Moves.
func TestEngine(t *testing.T) { enginetest.Run(t, cube4x4.Puzzle()) }

// TestSharedCases checks known sequences give known states, and the 4×4's
// notation, inverses, equivalences and relabeling, against cases whose
// expected values come from outside the engine.
func TestSharedCases(t *testing.T) {
	paths, err := filepath.Glob("../../../testdata/puzzles/4x4/*.json")
	if err != nil {
		t.Fatal(err)
	}
	enginetest.RunCases(t, cube4x4.Puzzle(), paths...)
}

func TestThe4x4Is8Corners24EdgesAnd24CentersWith96Stickers(t *testing.T) {
	def := cube4x4.Definition()
	if def.ID != "4x4" {
		t.Errorf("id %q; want 4x4", def.ID)
	}
	if len(def.Stickers) != 96 {
		t.Errorf("%d Stickers; want 96, sixteen on each of six faces", len(def.Stickers))
	}
	kinds := map[int]int{}
	for _, p := range def.Pieces {
		kinds[len(p.Stickers)]++
	}
	if !maps.Equal(kinds, map[int]int{3: 8, 2: 24, 1: 24}) {
		t.Errorf("Pieces by number of Stickers %v; want 8 corners of 3, 24 edges of 2 and 24 centers of 1", kinds)
	}
}

func TestEachPieceIsNamedByItsColorsAndPosition(t *testing.T) {
	def := cube4x4.Definition()
	names := map[string]bool{}
	for _, p := range def.Pieces {
		if names[p.Name] {
			t.Errorf("Piece name %q repeats", p.Name)
		}
		names[p.Name] = true
	}
	// Two edges, and four centers, share their colors, so the position tells
	// them apart.
	for _, want := range []string{
		"white-green-red corner at (1.5, 1.5, 1.5)",
		"white-green edge at (-0.5, 1.5, 1.5)",
		"white-green edge at (0.5, 1.5, 1.5)",
		"yellow-blue-orange corner at (-1.5, -1.5, -1.5)",
		"green-red edge at (1.5, -0.5, 1.5)",
		"green center at (-0.5, 0.5, 1.5)",
		"green center at (0.5, -0.5, 1.5)",
		"orange center at (-1.5, 0.5, -0.5)",
	} {
		if !names[want] {
			t.Errorf("no Piece named %q", want)
		}
	}
}

func TestAPiecesStickersAreInTheOrderUpOrDownThenFrontOrBackThenRightOrLeft(t *testing.T) {
	// As on the 3×3, so a Piece's Stickers name the place it sits in, such
	// as UFR.
	def := cube4x4.Definition()
	for _, p := range def.Pieces {
		var faces []string
		for _, s := range p.Stickers {
			faces = append(faces, def.Stickers[s].Face)
		}
		order := func(f string) int { return strings.Index("UDFBRL", f) / 2 }
		if !slices.IsSortedFunc(faces, func(a, b string) int { return order(a) - order(b) }) {
			t.Errorf("Piece %q has Stickers on faces %v; want them in the order U or D, F or B, R or L", p.Name, faces)
		}
		for _, s := range p.Stickers {
			st := def.Stickers[s]
			if got := p.Position.Add(st.Normal.Scale(0.5)); got != st.Position {
				t.Errorf("Piece %q at %v has Sticker %d at %v; want it half a unit out, at %v", p.Name, p.Position, s, st.Position, got)
			}
		}
	}
}

func TestItsMovesAreTheWCANamesWithSiGNsForInnerSlabs(t *testing.T) {
	// ADR 0007: face Turns, Inner slabs alone, Wide Turns two and three slabs
	// deep, both Inner slabs together as M E S, and the Puzzle rotations,
	// each clockwise, counterclockwise and by a half Turn.
	const want = "R R' R2 L L' L2 U U' U2 D D' D2 F F' F2 B B' B2 " +
		"2R 2R' 2R2 2L 2L' 2L2 2U 2U' 2U2 2D 2D' 2D2 2F 2F' 2F2 2B 2B' 2B2 " +
		"Rw Rw' Rw2 Lw Lw' Lw2 Uw Uw' Uw2 Dw Dw' Dw2 Fw Fw' Fw2 Bw Bw' Bw2 " +
		"3Rw 3Rw' 3Rw2 3Lw 3Lw' 3Lw2 3Uw 3Uw' 3Uw2 3Dw 3Dw' 3Dw2 3Fw 3Fw' 3Fw2 3Bw 3Bw' 3Bw2 " +
		"M M' M2 E E' E2 S S' S2 " +
		"x x' x2 y y' y2 z z' z2"
	moves := cube4x4.Puzzle().Moves()
	if got := engine.FormatMoves(moves); got != want {
		t.Errorf("Moves\n %q\nwant\n %q", got, want)
	}
	if len(moves) != 90 {
		t.Errorf("%d Moves; want 90", len(moves))
	}
}

func TestAScrambleHoldsOnlyFaceTurnsAndRwUwFw(t *testing.T) {
	// The tutor scrambles with the face Turns and the Wide Turns two slabs
	// deep on R, U and F, and a shared Snapshot's Scramble may hold nothing
	// else.
	const want = "R R' R2 L L' L2 U U' U2 D D' D2 F F' F2 B B' B2 Rw Rw' Rw2 Uw Uw' Uw2 Fw Fw' Fw2"
	var in []engine.Move
	for _, m := range cube4x4.Puzzle().Moves() {
		if cube4x4.InScramble(m) {
			in = append(in, m)
		}
	}
	if got := engine.FormatMoves(in); got != want {
		t.Errorf("a Scramble may hold\n %q\nwant\n %q", got, want)
	}
}

func TestEachLayerTurnsTheSlabsItsNameSays(t *testing.T) {
	def := cube4x4.Definition()
	layers := map[string]engine.Layer{}
	for _, l := range def.Layers {
		layers[l.Name] = l
	}
	if len(def.Layers) != 27 {
		t.Errorf("%d Layers; want 27, nine on each axis", len(def.Layers))
	}
	// A slab is where its Pieces sit along the axis toward the axis's first
	// face: 1.5 is that face's own slab, 0.5 the Inner slab next to it, and
	// so on to -1.5, the opposite face's.
	for _, axis := range []struct {
		face, opposite, middle string
		toward                 engine.Vec // from the opposite face toward the face
		middleTurnsAs          float64    // 1 if the middle Layer turns as the face does, -1 as the opposite face
	}{
		{"R", "L", "M", engine.Vec{1, 0, 0}, -1},
		{"U", "D", "E", engine.Vec{0, 1, 0}, -1},
		{"F", "B", "S", engine.Vec{0, 0, 1}, 1},
	} {
		for _, want := range []struct {
			layer   string
			turnsAs float64 // 1 if it turns as the face does, -1 as the opposite face
			slabs   []float64
			pieces  int
		}{
			{axis.face, 1, []float64{1.5}, 16},
			{"2" + axis.face, 1, []float64{0.5}, 12},
			{"2" + axis.opposite, -1, []float64{-0.5}, 12},
			{axis.opposite, -1, []float64{-1.5}, 16},
			{axis.face + "w", 1, []float64{1.5, 0.5}, 28},
			{axis.opposite + "w", -1, []float64{-1.5, -0.5}, 28},
			{axis.middle, axis.middleTurnsAs, []float64{0.5, -0.5}, 24},
			{"3" + axis.face + "w", 1, []float64{1.5, 0.5, -0.5}, 40},
			{"3" + axis.opposite + "w", -1, []float64{-1.5, -0.5, 0.5}, 40},
		} {
			l, ok := layers[want.layer]
			if !ok {
				t.Errorf("no Layer %s", want.layer)
				continue
			}
			if wantAxis := axis.toward.Scale(want.turnsAs); l.Axis != wantAxis {
				t.Errorf("Layer %s turns about %v; want %v", l.Name, l.Axis, wantAxis)
			}
			if !slices.Equal(l.Angles, []int{90, -90, 180}) {
				t.Errorf("Layer %s turns by %v°; want 90, -90 and 180", l.Name, l.Angles)
			}
			if len(l.Pieces) != want.pieces {
				t.Errorf("Layer %s has %d Pieces; want %d", l.Name, len(l.Pieces), want.pieces)
			}
			for _, p := range l.Pieces {
				if at := def.Pieces[p].Position.Dot(axis.toward); !slices.Contains(want.slabs, at) {
					t.Errorf("Layer %s holds %q, at %v along %v; want only Pieces at %v", l.Name, def.Pieces[p].Name, at, axis.toward, want.slabs)
				}
			}
		}
	}
}
