package server_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/stevemiketa/rubiks-tutor/internal/engine"
	"github.com/stevemiketa/rubiks-tutor/internal/puzzles/cube4x4"
)

// The 4×4 as the solver tests read it, straight from its definition on the
// engine, so the checks don't share the Method's own helpers. A Sticker is
// face*16 + row*4 + col, with the faces in U R F D L B order and each laid
// out as internal/puzzles/cube4x4/doc.go says. These goals are the 4×4
// module's own tests' (internal/puzzles/cube4x4/method_test.go), here
// checked on what reaches the client.

var the4x4 = cube4x4.Puzzle()

// a4x4 is a State of the 4×4, with the color letter of every Sticker, by
// index, as the goals read it.
type a4x4 struct {
	engine.State
	letters string
}

func read4x4(s engine.State) a4x4 { return a4x4{s, strings.ReplaceAll(s.String(), " ", "")} }

// fourByFourAfter returns the 4×4 after these Moves, in its notation, from
// solved.
func fourByFourAfter(notation string) a4x4 {
	return read4x4(the4x4.Solved().Apply(the4x4.MustParseMoves(notation)...))
}

// turned returns the 4×4 after these Moves.
func (c a4x4) turned(moves ...engine.Move) a4x4 { return read4x4(c.Apply(moves...)) }

// stage4x4 is what the tests know of one Stage of the 4×4's Method, from
// the spec (#67).
type stage4x4 struct {
	id string
	// goal reports whether the Stage's goal holds on the 4×4 as it faces.
	goal func(a4x4) bool
	// opened reports whether the Stage's opening Puzzle rotations, if any,
	// have turned the 4×4 the way the Stage wants it.
	opened func(a4x4) bool
	// setup names the Layers and Puzzle rotations the Stage may turn
	// outside its Algorithms, after its opening rotations.
	setup []string
	// algorithms gives the notation of each Algorithm the Stage may use, by
	// name.
	algorithms map[string]string
}

var centerInsert = map[string]string{"Center insert": "2R U 2R'"}

// method4x4 is the 4×4's Method, Reduction, in its 14 Stages.
var method4x4 = []stage4x4{
	{
		id: "white-center-block", goal: a4x4.whiteCenterBlockOnTop, opened: a4x4.anyWay,
		setup: []string{"x", "y", "z", "U", "F"}, algorithms: centerInsert,
	},
	{
		id: "yellow-center-block", goal: a4x4.yellowCenterBlockOnBottom, opened: a4x4.whiteCenterBlockOnTopOrBottom,
		setup: []string{"x", "y", "z", "U", "F"}, algorithms: centerInsert,
	},
	{
		id: "side-center-blocks", goal: a4x4.centerBlocksInColorScheme, opened: a4x4.anyWay,
		setup: []string{"x", "y", "z", "U", "F"}, algorithms: centerInsert,
	},
	{
		id: "edge-pairs", goal: a4x4.twoEdgePairsLeft, opened: a4x4.anyWay,
		setup:      []string{"y", "U", "D", "L", "B", "R", "F", "Uw", "Dw"},
		algorithms: map[string]string{"Pairing flip": "R U R' F R' F' R"},
	},
	{
		id: "last-two-edge-pairs", goal: a4x4.edgesPaired, opened: a4x4.anyWay,
		setup:      []string{"y", "U", "D", "L", "B", "R", "F"},
		algorithms: map[string]string{"Last two edges": "Dw R F' U R' F Dw'"},
	},
	{
		id: "white-cross", goal: a4x4.whiteCrossOnTop, opened: a4x4.whiteCenterBlockOnTop,
		setup: []string{"R", "L", "U", "D", "F", "B"},
	},
	{
		id: "white-corners", goal: a4x4.whiteLayerOnTop, opened: a4x4.whiteCenterBlockOnTop,
		setup:      []string{"y", "D"},
		algorithms: map[string]string{"Corner trigger": "R' D' R D"},
	},
	{
		id: "middle-edges", goal: a4x4.firstTwoLayersWhiteDown, opened: a4x4.whiteCenterBlockOnBottom,
		setup:      []string{"y", "U"},
		algorithms: map[string]string{"Right insert": "U R U' R' U' F' U F", "Left insert": "U' L' U L U F U' F'"},
	},
	{
		id: "edge-flip-parity", goal: a4x4.noEdgeFlipParity, opened: a4x4.whiteCenterBlockOnBottom,
		setup:      []string{"U"},
		algorithms: map[string]string{"Edge-flip parity": "Rw U2 x Rw U2 Rw U2 Rw' U2 Lw U2 Rw' U2 Rw U2 Rw' U2 Rw'"},
	},
	{
		id: "yellow-cross", goal: a4x4.yellowCrossOnTop, opened: a4x4.whiteCenterBlockOnBottom,
		setup:      []string{"U"},
		algorithms: map[string]string{"Edge flip": "F R U R' U' F'"},
	},
	{
		id: "yellow-face", goal: a4x4.yellowFaceOnTop, opened: a4x4.whiteCenterBlockOnBottom,
		setup:      []string{"U"},
		algorithms: map[string]string{"Sune": "R U R' U R U2 R'"},
	},
	{
		id: "yellow-corners", goal: a4x4.yellowCornersInPlace, opened: a4x4.whiteCenterBlockOnBottom,
		setup:      []string{"y", "U"},
		algorithms: map[string]string{"A-perm": "R' F R' B2 R F' R' B2 R2"},
	},
	{
		id: "edge-swap-parity", goal: a4x4.noEdgeSwapParity, opened: a4x4.whiteCenterBlockOnBottom,
		setup:      []string{"y"},
		algorithms: map[string]string{"Edge-swap parity": "2R2 U2 2R2 Uw2 2R2 2U2"},
	},
	{
		id: "yellow-edges", goal: a4x4.solvedWhiteDown, opened: a4x4.whiteCenterBlockOnBottom,
		setup:      []string{"y"},
		algorithms: map[string]string{"U-perm": "R U' R U R U R U' R' U' R2"},
	},
}

func method4x4Index(id string) int {
	return slices.IndexFunc(method4x4, func(s stage4x4) bool { return s.id == id })
}

// finished4x4Anywhere reports whether a Stage's goal holds on the 4×4 turned
// one of the ways that bring a face to the top.
func finished4x4Anywhere(st stage4x4, c a4x4) bool {
	for _, turn := range []string{"", "x", "x'", "x2", "z", "z'"} {
		if st.goal(c.turned(the4x4.MustParseMoves(turn)...)) {
			return true
		}
	}
	return false
}

// The goals, read off the Stickers' colors.

const faces4x4 = "URFDLB"

// A face's centers are its Stickers in rows 1 and 2, columns 1 and 2.
var centersOfAFace = []int{5, 6, 9, 10}

// centerBlock returns the color letter of a face's Center block, and
// whether its four centers all have that color.
func (c a4x4) centerBlock(face byte) (byte, bool) {
	f := strings.IndexByte(faces4x4, face) * 16
	color := c.letters[f+centersOfAFace[0]]
	for _, i := range centersOfAFace {
		if c.letters[f+i] != color {
			return color, false
		}
	}
	return color, true
}

// centerBlockOf reports whether a face's centers all have the color letter
// color.
func (c a4x4) centerBlockOf(face, color byte) bool {
	got, ok := c.centerBlock(face)
	return ok && got == color
}

// centerOf returns the color letter of a face's Center block.
func (c a4x4) centerOf(face byte) byte {
	color, _ := c.centerBlock(face)
	return color
}

func (a4x4) anyWay() bool { return true }

func (c a4x4) whiteCenterBlockOnTop() bool    { return c.centerBlockOf('U', 'W') }
func (c a4x4) whiteCenterBlockOnBottom() bool { return c.centerBlockOf('D', 'W') }

// whiteCenterBlockOnTopOrBottom holds for the yellow Center block's opening:
// built on the bottom, it may be built with the 4×4 turned over.
func (c a4x4) whiteCenterBlockOnTopOrBottom() bool {
	return c.whiteCenterBlockOnTop() || c.whiteCenterBlockOnBottom()
}

func (c a4x4) yellowCenterBlockOnBottom() bool {
	return c.whiteCenterBlockOnTop() && c.centerBlockOf('D', 'Y')
}

// orientations4x4 are the 24 ways to turn the 4×4, each as the Puzzle
// rotations that turn it that way.
var orientations4x4 = func() [][]engine.Move {
	var all [][]engine.Move
	for _, up := range []string{"", "x", "x'", "x2", "z", "z'"} {
		for _, about := range []string{"", "y", "y'", "y2"} {
			all = append(all, the4x4.MustParseMoves(up+" "+about))
		}
	}
	return all
}()

// centerBlocksInColorScheme reports whether every Center block is built in
// the solved 4×4's color scheme: turned some way, each face's Center block
// has the color the solved 4×4 has there.
func (c a4x4) centerBlocksInColorScheme() bool {
	for _, f := range []byte(faces4x4) {
		if _, ok := c.centerBlock(f); !ok {
			return false
		}
	}
	solved := read4x4(the4x4.Solved())
	for _, turn := range orientations4x4 {
		turned, ok := c.turned(turn...), true
		for _, f := range []byte(faces4x4) {
			ok = ok && turned.centerOf(f) == solved.centerOf(f)
		}
		if ok {
			return true
		}
	}
	return false
}

var def4x4 = cube4x4.Definition()

// edgePlaces4x4 lists the 4×4's edges by the place they sit in: the two
// edges whose Stickers are on the same two faces, each as its Stickers.
var edgePlaces4x4 = func() [][2][]int {
	byFaces := map[string][][]int{}
	var order []string
	for _, p := range def4x4.Pieces {
		if len(p.Stickers) != 2 {
			continue
		}
		var on []string
		for _, s := range p.Stickers {
			on = append(on, def4x4.Stickers[s].Face)
		}
		slices.Sort(on)
		key := strings.Join(on, "")
		if _, ok := byFaces[key]; !ok {
			order = append(order, key)
		}
		byFaces[key] = append(byFaces[key], p.Stickers)
	}
	var places [][2][]int
	for _, key := range order {
		places = append(places, [2][]int{byFaces[key][0], byFaces[key][1]})
	}
	return places
}()

// colorsOf returns the colors of the Stickers given, sorted, so that the two
// edges of an Edge pair give the same.
func (c a4x4) colorsOf(stickers []int) string {
	var cs []byte
	for _, s := range stickers {
		cs = append(cs, c.letters[s])
	}
	slices.Sort(cs)
	return string(cs)
}

// unpaired counts the edge places whose two edges have different colors.
func (c a4x4) unpaired() int {
	n := 0
	for _, pl := range edgePlaces4x4 {
		if c.colorsOf(pl[0]) != c.colorsOf(pl[1]) {
			n++
		}
	}
	return n
}

func (c a4x4) twoEdgePairsLeft() bool { return c.unpaired() <= 2 && c.centerBlocksInColorScheme() }
func (c a4x4) edgesPaired() bool      { return c.unpaired() == 0 && c.centerBlocksInColorScheme() }

// Once Reduction has built the Center blocks and paired the edges, the
// 4×4's goals are the 3×3's, read off its Pieces by where they sit: the top
// layer is the Pieces at y = 1.5, and the first two layers, under the yellow
// ones, those at y = 0.5 or below.

func top4x4(y float64) bool      { return y == 1.5 }
func firstTwo4x4(y float64) bool { return y <= 0.5 }

// piecesMatchCenters reports whether every Sticker of each Piece at a
// height at has the color of the Center block on its face.
func (c a4x4) piecesMatchCenters(at func(y float64) bool) bool {
	for _, p := range def4x4.Pieces {
		if !at(p.Position[1]) {
			continue
		}
		for _, s := range p.Stickers {
			if c.letters[s] != c.centerOf(faces4x4[s/16]) {
				return false
			}
		}
	}
	return true
}

// whiteCrossOnTop reports whether the white Center block is on top with the
// four white Edge pairs around it, white up, each matching the Center block
// beside it.
func (c a4x4) whiteCrossOnTop() bool {
	if !c.whiteCenterBlockOnTop() {
		return false
	}
	for _, p := range def4x4.Pieces {
		if len(p.Stickers) != 2 || !top4x4(p.Position[1]) {
			continue
		}
		up, side := p.Stickers[0], p.Stickers[1]
		if c.letters[up] != 'W' || c.letters[side] != c.centerOf(faces4x4[side/16]) {
			return false
		}
	}
	return c.edgesPaired()
}

func (c a4x4) whiteLayerOnTop() bool {
	return c.whiteCenterBlockOnTop() && c.piecesMatchCenters(top4x4) && c.edgesPaired()
}

func (c a4x4) firstTwoLayersWhiteDown() bool {
	return c.whiteCenterBlockOnBottom() && c.piecesMatchCenters(firstTwo4x4) && c.edgesPaired()
}

// topEdgesYellowUp counts the edges on top with yellow facing up.
func (c a4x4) topEdgesYellowUp() int {
	n := 0
	for _, p := range def4x4.Pieces {
		if len(p.Stickers) == 2 && top4x4(p.Position[1]) && c.letters[p.Stickers[0]] == 'Y' {
			n++
		}
	}
	return n
}

// noEdgeFlipParity reports whether the first two layers are done, with white
// on the bottom, and the top Edge pairs with yellow up come in an even
// number, as a 3×3's top edges always do.
func (c a4x4) noEdgeFlipParity() bool {
	return c.topEdgesYellowUp()%4 == 0 && c.firstTwoLayersWhiteDown()
}

func (c a4x4) yellowCrossOnTop() bool {
	return c.topEdgesYellowUp() == 8 && c.firstTwoLayersWhiteDown()
}

func (c a4x4) yellowFaceOnTop() bool {
	return c.letters[:16] == strings.Repeat("Y", 16) && c.firstTwoLayersWhiteDown()
}

// yellowCornersInPlace reports whether the whole top is yellow, with every
// top corner matching the Center blocks beside it.
func (c a4x4) yellowCornersInPlace() bool {
	if !c.yellowFaceOnTop() {
		return false
	}
	for _, p := range def4x4.Pieces {
		if len(p.Stickers) == 3 && top4x4(p.Position[1]) {
			for _, s := range p.Stickers {
				if c.letters[s] != c.centerOf(faces4x4[s/16]) {
					return false
				}
			}
		}
	}
	return true
}

// topEdgesSwappedOddly reports whether the top Edge pairs need an odd number
// of swaps to reach their places, going round the sides from the side each
// is on to the side whose Center block has its side color. No 3×3 has that
// with its corners in place.
func (c a4x4) topEdgesSwappedOddly() bool {
	to := map[byte]byte{} // by the side an Edge pair is on, the side it belongs on
	for _, p := range def4x4.Pieces {
		if len(p.Stickers) == 2 && top4x4(p.Position[1]) {
			side := p.Stickers[1]
			for _, f := range []byte("RFLB") {
				if c.centerOf(f) == c.letters[side] {
					to[faces4x4[side/16]] = f
				}
			}
		}
	}
	// A cycle of k sides takes k-1 swaps.
	swaps, seen := 0, map[byte]bool{}
	for _, f := range []byte("RFLB") {
		if seen[f] {
			continue
		}
		for g := f; !seen[g]; g = to[g] {
			seen[g] = true
			swaps++
		}
		swaps--
	}
	return swaps%2 == 1
}

func (c a4x4) noEdgeSwapParity() bool {
	return c.yellowCornersInPlace() && !c.topEdgesSwappedOddly()
}

func (c a4x4) solvedWhiteDown() bool { return c.whiteCenterBlockOnBottom() && c.IsSolved() }

// check4x4Solution checks a 4×4's Solution against its Method, as
// checkSolution does the 3×3's: the Method's Stages in order from the first
// one that isn't finished, each goal met at the end of its Stage, the
// Stage's own Algorithms where they say they are, the 4×4 turned the way the
// Stage wants it after its opening rotations, only the Stage's setup Moves
// outside its Algorithms, and a note on each of those.
func check4x4Solution(t *testing.T, scramble, history string, s solutionBody) {
	t.Helper()
	c := fourByFourAfter(scramble + " " + history)
	input := "solving the 4×4 " + quote(scramble) + " then " + quote(history)
	if s.Solved != c.IsSolved() {
		t.Errorf("%s: solved=%v for a 4×4 that is %v", input, s.Solved, c.State)
	}
	if s.Solved && s.Stages != nil {
		t.Errorf("%s: a solved 4×4 got Stages %v", input, stageIDs(s))
	}
	if !s.Solved && s.Stages == nil {
		t.Errorf("%s: an unsolved 4×4 got no Stages list", input)
	}

	// A Stage is skipped only if it and every earlier Stage are finished.
	if !s.Solved {
		first := slices.IndexFunc(method4x4, func(st stage4x4) bool { return !finished4x4Anywhere(st, c) })
		if first < 0 {
			first = len(method4x4)
		}
		want := []string{}
		for _, st := range method4x4[first:] {
			want = append(want, st.id)
		}
		if got := stageIDs(s); !slices.Equal(got, want) {
			t.Errorf("%s: got Stages %v, want %v", input, got, want)
		}
	}

	for _, st := range s.Stages {
		i := method4x4Index(st.ID)
		if i < 0 {
			t.Errorf("%s: unknown Stage %q", input, st.ID)
			return
		}
		want := method4x4[i]
		moves, err := the4x4.ParseMoves(st.Moves)
		if err != nil {
			t.Errorf("%s: Stage %s: Moves %q: %v", input, st.ID, st.Moves, err)
			return
		}

		inAlgorithm := make([]bool, len(moves))
		for _, a := range st.Algorithms {
			notation, err := the4x4.ParseMoves(a.Notation)
			if err != nil || a.Start < 0 || a.Length != len(notation) || a.Start+a.Length > len(moves) ||
				!slices.Equal(moves[a.Start:a.Start+a.Length], notation) {
				t.Errorf("%s: Stage %s: Algorithm %+v does not match its Moves %q", input, st.ID, a, st.Moves)
				continue
			}
			if want.algorithms[a.Name] != a.Notation {
				t.Errorf("%s: Stage %s uses Algorithm %q %q, which isn't one of its own", input, st.ID, a.Name, a.Notation)
			}
			for j := range a.Length {
				inAlgorithm[a.Start+j] = true
			}
		}

		j := 0
		for j < len(moves) && moves[j].IsRotation() && !inAlgorithm[j] {
			j++
		}
		if opened := c.turned(moves[:j]...); !want.opened(opened) {
			t.Errorf("%s: Stage %s: its opening rotations in %q don't turn the 4×4 the way it wants: %v", input, st.ID, st.Moves, opened.State)
		}
		// A Stage that earlier ones happen to finish does nothing, apart
		// from the rotations that turn the 4×4 the way it wants.
		if finished4x4Anywhere(want, c) && len(moves) > j {
			t.Errorf("%s: Stage %s is finished at its start, yet has the Moves %q", input, st.ID, st.Moves)
		}
		for ; j < len(moves); j++ {
			if m := moves[j]; !inAlgorithm[j] && !slices.Contains(want.setup, m.Layer()+m.Rotation()) {
				t.Errorf("%s: Stage %s: Move %d (%v) of %q is outside its Algorithms and isn't one of its setup Moves", input, st.ID, j, m, st.Moves)
			}
		}
		noted := make([]bool, len(moves))
		for j, n := range st.Notes {
			if n.At < 0 || n.At >= len(moves) || (j > 0 && n.At <= st.Notes[j-1].At) || n.Text == "" {
				t.Errorf("%s: Stage %s: bad note %+v for Moves %q", input, st.ID, n, st.Moves)
				continue
			}
			noted[n.At] = true
		}
		for j := range moves {
			if !inAlgorithm[j] && !noted[j] {
				t.Errorf("%s: Stage %s: Move %d (%v) is outside any Algorithm and has no note", input, st.ID, j, moves[j])
			}
		}

		c = c.turned(moves...)
		if !want.goal(c) {
			t.Errorf("%s: the goal of Stage %s does not hold at its end: %v", input, st.ID, c.State)
		}
	}

	if !c.IsSolved() {
		t.Errorf("%s: applying the Solution's Stages %v leaves the 4×4 unsolved: %v", input, stageIDs(s), c.State)
	}
}
