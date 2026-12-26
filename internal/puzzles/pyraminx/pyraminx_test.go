package pyraminx_test

import (
	"math"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stevemiketa/rubiks-tutor/internal/engine"
	"github.com/stevemiketa/rubiks-tutor/internal/engine/enginetest"
	"github.com/stevemiketa/rubiks-tutor/internal/puzzles/pyraminx"
)

// TestEngine runs the checks every Puzzle passes. Among them, each Turn
// made three times returns the Pyraminx to where it was, and no fewer do.
func TestEngine(t *testing.T) { enginetest.Run(t, pyraminx.Puzzle()) }

// TestSharedCases checks known sequences give known states, and the
// Pyraminx's notation, inverses, equivalences and relabeling, against
// cases whose expected values come from outside the engine.
func TestSharedCases(t *testing.T) {
	paths, err := filepath.Glob("../../../testdata/puzzles/pyraminx/*.json")
	if err != nil {
		t.Fatal(err)
	}
	enginetest.RunCases(t, pyraminx.Puzzle(), paths...)
}

func TestItHasFourTriangularFaces(t *testing.T) {
	def := pyraminx.Definition()
	if len(def.Faces) != 4 {
		t.Fatalf("%d faces; want 4", len(def.Faces))
	}
	// The faces of a regular tetrahedron, and only those, are four faces
	// whose normals each meet at an angle whose cosine is -1/3.
	for i, a := range def.Faces {
		for _, b := range def.Faces[:i] {
			if got := dot(a.Normal, b.Normal); math.Abs(got+1.0/3) > 1e-9 {
				t.Errorf("faces %s and %s: normals' dot product %v; want -1/3", b.Name, a.Name, got)
			}
		}
	}
	// Each face is cut into nine triangles, three to an edge, each a
	// Sticker lying flat in the face.
	for _, f := range def.Faces {
		var on []engine.Sticker
		for _, s := range def.Stickers {
			if s.Face == f.Name {
				on = append(on, s)
			}
		}
		if len(on) != 9 {
			t.Errorf("face %s has %d Stickers; want 9", f.Name, len(on))
		}
		for i, s := range on {
			if s.Normal != f.Normal {
				t.Errorf("face %s: Sticker %d faces %v; want the face's normal %v", f.Name, i, s.Normal, f.Normal)
			}
			if d, d0 := dot(s.Position, f.Normal), dot(on[0].Position, f.Normal); math.Abs(d-d0) > 1e-9 {
				t.Errorf("face %s: Sticker %d is %v out along the normal, but Sticker 0 is %v", f.Name, i, d, d0)
			}
		}
	}
}

func TestItsLayersTurnByThirdsAndItsTipsAreOnePieceLayers(t *testing.T) {
	def := pyraminx.Definition()
	layers := map[string]engine.Layer{}
	for _, l := range def.Layers {
		layers[l.Name] = l
		if !sameAngles(l.Angles, []int{120, -120}) {
			t.Errorf("Layer %s turns by %v°; want a third either way, 120° and -120°", l.Name, l.Angles)
		}
	}
	if len(def.Layers) != 8 {
		t.Errorf("%d Layers; want 8", len(def.Layers))
	}
	// WCA Regulation 12e2 names each vertex's two Layers: U turns the upper
	// two layers, and u only the upper vertex, its tip.
	for _, v := range []struct{ layers, tip string }{{"U", "u"}, {"L", "l"}, {"R", "r"}, {"B", "b"}} {
		tip, ok := layers[v.tip]
		if !ok || len(tip.Pieces) != 1 {
			t.Errorf("Layer %s is %+v; want a Layer of one Piece, the tip", v.tip, tip)
			continue
		}
		if piece := def.Pieces[tip.Pieces[0]]; len(piece.Stickers) != 3 {
			t.Errorf("tip %q has %d Stickers; want 3", piece.Name, len(piece.Stickers))
		}
		// The upper two layers are the tip, the center below it and the
		// three edges around that.
		two := layers[v.layers]
		if len(two.Pieces) != 5 || !slices.Contains(two.Pieces, tip.Pieces[0]) {
			t.Errorf("Layer %s has Pieces %v; want 5 Pieces, with the tip %d", v.layers, two.Pieces, tip.Pieces[0])
		}
	}
}

func TestItsTurnsHaveTheWCAsNames(t *testing.T) {
	// WCA Regulations 12e2 and 12e3: U L R B turn two layers and u l r b
	// a tip, clockwise by 120° and, primed, counterclockwise.
	moves := map[string]engine.MoveDef{}
	for _, m := range pyraminx.Definition().Moves {
		moves[m.Name] = m
	}
	for _, layer := range []string{"U", "L", "R", "B", "u", "l", "r", "b"} {
		for name, angle := range map[string]int{layer: 120, layer + "'": -120} {
			if m, ok := moves[name]; !ok || m.Layer != layer || m.Angle != angle {
				t.Errorf("Move %s is %+v; want Layer %s by %d°", name, m, layer, angle)
			}
		}
	}
}

func TestEachPuzzleRotationTurnsTheWholePyraminxAsItsVertexsTurnDoes(t *testing.T) {
	p := pyraminx.Puzzle()
	for _, names := range [][2]string{
		{"[U]", "U"}, {"[U']", "U'"}, {"[L]", "L"}, {"[L']", "L'"},
		{"[R]", "R"}, {"[R']", "R'"}, {"[B]", "B"}, {"[B']", "B'"},
	} {
		rotation, err := p.ParseMove(names[0])
		if err != nil {
			t.Errorf("Puzzle rotation %s: %v", names[0], err)
			continue
		}
		if !rotation.IsRotation() {
			t.Errorf("%s is a Turn; want a Puzzle rotation", rotation)
		}
		turn := p.MustParseMoves(names[1])[0]
		moved, all := 0, rotation.Perm()
		for s, to := range turn.Perm() {
			if to != s {
				moved++
				if all[s] != to {
					t.Errorf("%s takes Sticker %d to %d, but %s takes it to %d", rotation, s, all[s], turn, to)
				}
			}
		}
		for s, to := range all {
			if to == s {
				t.Errorf("%s leaves Sticker %d where it is", rotation, s)
			}
		}
		if moved == 0 {
			t.Errorf("%s moves no Sticker", turn)
		}
	}
}

func TestItsPuzzleRotationsReachTwelveOrientations(t *testing.T) {
	// A regular tetrahedron can be turned to face 12 ways, the order of
	// its rotation group.
	p := pyraminx.Puzzle()
	var rotations []engine.Move
	for _, m := range p.Moves() {
		if m.IsRotation() {
			rotations = append(rotations, m)
		}
	}
	seen := map[engine.State]bool{p.Solved(): true}
	for queue := []engine.State{p.Solved()}; len(queue) > 0; queue = queue[1:] {
		for _, r := range rotations {
			if next := queue[0].Apply(r); !seen[next] {
				seen[next] = true
				queue = append(queue, next)
			}
		}
	}
	if len(seen) != 12 {
		t.Errorf("the Puzzle rotations %s reach %d orientations; want 12", engine.FormatMoves(rotations), len(seen))
	}
}

// sameAngles reports whether a and b list the same angles, in any order.
func sameAngles(a, b []int) bool {
	a, b = slices.Clone(a), slices.Clone(b)
	slices.Sort(a)
	slices.Sort(b)
	return slices.Equal(a, b)
}

func dot(a, b engine.Vec) float64 { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }
