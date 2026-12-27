package stage_test

import (
	"fmt"
	"regexp"
	"slices"
	"testing"

	"github.com/stevemiketa/rubiks-tutor/internal/engine"
	"github.com/stevemiketa/rubiks-tutor/internal/puzzles/cube2x2"
	"github.com/stevemiketa/rubiks-tutor/internal/puzzles/cube4x4"
	"github.com/stevemiketa/rubiks-tutor/internal/stage"
)

// The Stage components are checked through the Methods the 3×3 and 2×2 make
// of them, whose golden Solutions internal/server replays. These tests
// check what a Method's Solutions can't show.

// without2x2D returns the 2×2 with no D Layer. As the engine needs every Move
// to still be a Move after a Puzzle rotation, it keeps only y, which never
// turns D to another side.
func without2x2D(t *testing.T) *engine.Puzzle {
	t.Helper()
	def := cube2x2.Definition()
	def.ID = "2×2 without D"
	def.Layers = slices.DeleteFunc(def.Layers, func(l engine.Layer) bool { return l.Name == "D" })
	def.Rotations = slices.DeleteFunc(def.Rotations, func(r engine.Rotation) bool { return r.Name != "y" })
	def.Moves = slices.DeleteFunc(def.Moves, func(m engine.MoveDef) bool {
		return m.Layer == "D" || m.Rotation != "" && m.Rotation != "y"
	})
	p, err := engine.New(def)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// panicMessage returns what f panics with, or "" if it doesn't.
func panicMessage(f func()) (msg string) {
	defer func() {
		if r := recover(); r != nil {
			msg = fmt.Sprint(r)
		}
	}()
	f()
	return ""
}

var needsMove = regexp.MustCompile(`needs the Move "([^"]+)"`)

func TestAComponentPanicsWhenMadeForAPuzzleThatLacksAMoveItNeeds(t *testing.T) {
	p := without2x2D(t)
	var lacks []string
	for _, m := range cube2x2.Puzzle().Moves() {
		if _, err := p.ParseMove(m.String()); err != nil {
			lacks = append(lacks, m.String())
		}
	}
	// Reading the definition needs no Move, so making the Cube works: each
	// component then fails as it is made, so when the package that
	// configures it loads, not when it first solves.
	c := stage.NewCube(p, stage.ByAnchorCorner("white"), stage.Names{Corner: "corner"})
	for name, make := range map[string]func(){
		"white cross":    func() { c.WhiteCross("White cross", "Make a white cross.") },
		"white corners":  func() { c.WhiteCorners("White corners", "Fill in the white corners.") },
		"middle edges":   func() { c.MiddleEdges("Middle layer", "Place the middle-layer edges.") },
		"yellow cross":   func() { c.YellowCross("Yellow cross", "Make a yellow cross.") },
		"yellow face":    func() { c.YellowFace("Yellow face", "Make the top yellow.") },
		"yellow corners": func() { c.YellowCorners("Yellow corners", "Place the top corners.") },
		"yellow edges":   func() { c.YellowEdges("Yellow edges", "Place the top edges.") },
	} {
		msg := panicMessage(make)
		if got := needsMove.FindStringSubmatch(msg); got == nil || !slices.Contains(lacks, got[1]) {
			t.Errorf("making the %s component for a 2×2 without D panicked with %q; want it to name a Move the Puzzle lacks, one of %q", name, msg, lacks)
		}
	}
}

// without4x4D returns the 4×4 with no D Layer, keeping only the Puzzle
// rotation y, as without2x2D does. Its other Layers on y, Dw among them,
// stay.
func without4x4D(t *testing.T) *engine.Puzzle {
	t.Helper()
	def := cube4x4.Definition()
	def.ID = "4×4 without D"
	def.Layers = slices.DeleteFunc(def.Layers, func(l engine.Layer) bool { return l.Name == "D" })
	def.Rotations = slices.DeleteFunc(def.Rotations, func(r engine.Rotation) bool { return r.Name != "y" })
	def.Moves = slices.DeleteFunc(def.Moves, func(m engine.MoveDef) bool {
		return m.Layer == "D" || m.Rotation != "" && m.Rotation != "y"
	})
	p, err := engine.New(def)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestAReductionComponentPanicsWhenMadeForAPuzzleThatLacksAMoveItNeeds(t *testing.T) {
	p := without4x4D(t)
	var lacks []string
	for _, m := range cube4x4.Puzzle().Moves() {
		if _, err := p.ParseMove(m.String()); err != nil {
			lacks = append(lacks, m.String())
		}
	}
	c := stage.NewCube(p, stage.ByCenters, stage.Names{Center: "Center block", Edge: "Edge pair", Corner: "corner"})
	for name, make := range map[string]func(){
		"white center block":  func() { c.WhiteCenterBlock("White center block", "Build the white Center block.") },
		"yellow center block": func() { c.YellowCenterBlock("Yellow center block", "Build the yellow Center block.") },
		"side center blocks":  func() { c.SideCenterBlocks("Side center blocks", "Build the side Center blocks.") },
		"edge pairs":          func() { c.EdgePairs("Edge pairs", "Pair the edges.") },
		"last two edge pairs": func() { c.LastTwoEdgePairs("Last two edge pairs", "Pair the last two.") },
		"edge-flip parity":    func() { c.EdgeFlipParity("Edge-flip parity", "Fix Edge-flip parity.") },
		"edge-swap parity":    func() { c.EdgeSwapParity("Edge-swap parity", "Fix Edge-swap parity.") },
	} {
		msg := panicMessage(make)
		if got := needsMove.FindStringSubmatch(msg); got == nil || !slices.Contains(lacks, got[1]) {
			t.Errorf("making the %s component for a 4×4 without D panicked with %q; want it to name a Move the Puzzle lacks, one of %q", name, msg, lacks)
		}
	}
}
