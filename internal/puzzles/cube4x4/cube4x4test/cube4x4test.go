// Package cube4x4test is what the 4×4's tests know of its Method, Reduction,
// from the spec (#67): each Stage's goal, how its opening Puzzle rotations
// turn the 4×4, the Moves it may set up with and the Algorithms it may use.
// The goals read the 4×4 straight from its definition on the engine, so the
// checks don't share the Method's own helpers. The module's tests check the
// Method's Solutions with them, and internal/server's tests what reaches the
// client.
package cube4x4test

import (
	"slices"
	"strings"

	"github.com/stevemiketa/rubiks-tutor/internal/engine"
	"github.com/stevemiketa/rubiks-tutor/internal/puzzles/cube4x4"
)

// Stage is what the tests know of one Stage of the 4×4's Method.
type Stage struct {
	ID string
	// Goal reports whether the Stage's goal holds on the 4×4 as it faces.
	Goal func(engine.State) bool
	// Opened reports whether the Stage's opening Puzzle rotations, if any,
	// have turned the 4×4 the way the Stage wants it.
	Opened func(engine.State) bool
	// Setup names the Layers and Puzzle rotations the Stage may turn outside
	// its Algorithms, after its opening rotations.
	Setup []string
	// Algorithms gives the notation of each Algorithm the Stage may use, by
	// name.
	Algorithms map[string]string
}

var centerInsert = map[string]string{"Center insert": "2R U 2R'"}

// Method is the 4×4's Method, Reduction, in its 14 Stages. The parity
// Algorithms are as the spec gives them, with ADR 0007's names: Rw and Lw
// are Wide Turns two slabs deep, and 2R and 2U the Inner slabs alone.
var Method = []Stage{
	{
		ID: "white-center-block", Goal: on(fourByFour.whiteCenterBlockOnTop), Opened: anyWay,
		Setup: []string{"x", "y", "z", "U", "F"}, Algorithms: centerInsert,
	},
	{
		ID: "yellow-center-block", Goal: on(fourByFour.yellowCenterBlockOnBottom), Opened: on(fourByFour.whiteCenterBlockOnTopOrBottom),
		Setup: []string{"x", "y", "z", "U", "F"}, Algorithms: centerInsert,
	},
	{
		ID: "side-center-blocks", Goal: on(fourByFour.centerBlocksInColorScheme), Opened: anyWay,
		Setup: []string{"x", "y", "z", "U", "F"}, Algorithms: centerInsert,
	},
	{
		ID: "edge-pairs", Goal: on(fourByFour.twoEdgePairsLeft), Opened: anyWay,
		Setup:      []string{"y", "U", "D", "L", "B", "R", "F", "Uw", "Dw"},
		Algorithms: map[string]string{"Pairing flip": "R U R' F R' F' R"},
	},
	{
		ID: "last-two-edge-pairs", Goal: on(fourByFour.edgesPaired), Opened: anyWay,
		Setup:      []string{"y", "U", "D", "L", "B", "R", "F"},
		Algorithms: map[string]string{"Last two edges": "Dw R F' U R' F Dw'"},
	},
	{
		ID: "white-cross", Goal: on(fourByFour.whiteCrossOnTop), Opened: on(fourByFour.whiteCenterBlockOnTop),
		Setup: []string{"R", "L", "U", "D", "F", "B"},
	},
	{
		ID: "white-corners", Goal: on(fourByFour.whiteLayerOnTop), Opened: on(fourByFour.whiteCenterBlockOnTop),
		Setup:      []string{"y", "D"},
		Algorithms: map[string]string{"Corner trigger": "R' D' R D"},
	},
	{
		ID: "middle-edges", Goal: on(fourByFour.firstTwoLayersWhiteDown), Opened: on(fourByFour.whiteCenterBlockOnBottom),
		Setup:      []string{"y", "U"},
		Algorithms: map[string]string{"Right insert": "U R U' R' U' F' U F", "Left insert": "U' L' U L U F U' F'"},
	},
	{
		ID: "edge-flip-parity", Goal: on(fourByFour.noEdgeFlipParity), Opened: on(fourByFour.whiteCenterBlockOnBottom),
		Setup:      []string{"U"},
		Algorithms: map[string]string{"Edge-flip parity": "Rw U2 x Rw U2 Rw U2 Rw' U2 Lw U2 Rw' U2 Rw U2 Rw' U2 Rw'"},
	},
	{
		ID: "yellow-cross", Goal: on(fourByFour.yellowCrossOnTop), Opened: on(fourByFour.whiteCenterBlockOnBottom),
		Setup:      []string{"U"},
		Algorithms: map[string]string{"Edge flip": "F R U R' U' F'"},
	},
	{
		ID: "yellow-face", Goal: on(fourByFour.yellowFaceOnTop), Opened: on(fourByFour.whiteCenterBlockOnBottom),
		Setup:      []string{"U"},
		Algorithms: map[string]string{"Sune": "R U R' U R U2 R'"},
	},
	{
		ID: "yellow-corners", Goal: on(fourByFour.yellowCornersInPlace), Opened: on(fourByFour.whiteCenterBlockOnBottom),
		Setup:      []string{"y", "U"},
		Algorithms: map[string]string{"A-perm": "R' F R' B2 R F' R' B2 R2"},
	},
	{
		ID: "edge-swap-parity", Goal: on(fourByFour.noEdgeSwapParity), Opened: on(fourByFour.whiteCenterBlockOnBottom),
		Setup:      []string{"y"},
		Algorithms: map[string]string{"Edge-swap parity": "2R2 U2 2R2 Uw2 2R2 2U2"},
	},
	{
		ID: "yellow-edges", Goal: on(fourByFour.solvedWhiteDown), Opened: on(fourByFour.whiteCenterBlockOnBottom),
		Setup:      []string{"y"},
		Algorithms: map[string]string{"U-perm": "R U' R U R U R U' R' U' R2"},
	},
}

// StageIndex returns the index in Method of the Stage with this id, or -1
// if there is none.
func StageIndex(id string) int {
	return slices.IndexFunc(Method, func(s Stage) bool { return s.ID == id })
}

// FinishedAnywhere reports whether a Stage's goal holds on the 4×4 turned
// one of the ways that bring a face to the top.
func FinishedAnywhere(st Stage, s engine.State) bool {
	for _, turn := range []string{"", "x", "x'", "x2", "z", "z'"} {
		if st.Goal(s.Apply(the4x4.MustParseMoves(turn)...)) {
			return true
		}
	}
	return false
}

// The goals, read off the Stickers' colors as the 4×4's package doc lays
// them out: face*16 + row*4 + col, with faces in the order U R F D L B.

var (
	the4x4 = cube4x4.Puzzle()
	def    = cube4x4.Definition()
)

// fourByFour is a State of the 4×4, with the color letter of every Sticker,
// by index, as the goals read it.
type fourByFour struct {
	engine.State
	letters string
}

func read(s engine.State) fourByFour {
	return fourByFour{s, strings.ReplaceAll(s.String(), " ", "")}
}

// on makes a goal of a check on the 4×4's Stickers.
func on(check func(fourByFour) bool) func(engine.State) bool {
	return func(s engine.State) bool { return check(read(s)) }
}

// turned returns the 4×4 after these Moves.
func (c fourByFour) turned(moves ...engine.Move) fourByFour { return read(c.Apply(moves...)) }

func anyWay(engine.State) bool { return true }

const faces = "URFDLB"

// A face's centers are its Stickers in rows 1 and 2, columns 1 and 2.
var centersOfAFace = []int{5, 6, 9, 10}

// centerBlock returns the color letter of a face's Center block, and
// whether its four centers all have that color.
func (c fourByFour) centerBlock(face byte) (byte, bool) {
	f := strings.IndexByte(faces, face) * 16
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
func (c fourByFour) centerBlockOf(face, color byte) bool {
	got, ok := c.centerBlock(face)
	return ok && got == color
}

// centerOf returns the color letter of a face's Center block.
func (c fourByFour) centerOf(face byte) byte {
	color, _ := c.centerBlock(face)
	return color
}

func (c fourByFour) whiteCenterBlockOnTop() bool    { return c.centerBlockOf('U', 'W') }
func (c fourByFour) whiteCenterBlockOnBottom() bool { return c.centerBlockOf('D', 'W') }

// whiteCenterBlockOnTopOrBottom holds for the yellow Center block's opening:
// built on the bottom, it may be built with the 4×4 turned over.
func (c fourByFour) whiteCenterBlockOnTopOrBottom() bool {
	return c.whiteCenterBlockOnTop() || c.whiteCenterBlockOnBottom()
}

func (c fourByFour) yellowCenterBlockOnBottom() bool {
	return c.whiteCenterBlockOnTop() && c.centerBlockOf('D', 'Y')
}

// orientations are the 24 ways to turn the 4×4, each as the Puzzle
// rotations that turn it that way.
var orientations = func() [][]engine.Move {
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
// has the color the solved 4×4 has there. Where a Center block is doesn't
// matter until the 3×3 Stages, as the 4×4 may face any way.
func (c fourByFour) centerBlocksInColorScheme() bool {
	for _, f := range []byte(faces) {
		if _, ok := c.centerBlock(f); !ok {
			return false
		}
	}
	solved := read(the4x4.Solved())
	for _, turn := range orientations {
		turned, ok := c.turned(turn...), true
		for _, f := range []byte(faces) {
			ok = ok && turned.centerOf(f) == solved.centerOf(f)
		}
		if ok {
			return true
		}
	}
	return false
}

// edgePlaces lists the 4×4's edges by the place they sit in: the two edges
// whose Stickers are on the same two faces, each as its Stickers.
var edgePlaces = func() [][2][]int {
	byFaces := map[string][][]int{}
	var order []string
	for _, p := range def.Pieces {
		if len(p.Stickers) != 2 {
			continue
		}
		var on []string
		for _, s := range p.Stickers {
			on = append(on, def.Stickers[s].Face)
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
func (c fourByFour) colorsOf(stickers []int) string {
	var cs []byte
	for _, s := range stickers {
		cs = append(cs, c.letters[s])
	}
	slices.Sort(cs)
	return string(cs)
}

// unpaired counts the edge places whose two edges have different colors.
func (c fourByFour) unpaired() int {
	n := 0
	for _, pl := range edgePlaces {
		if c.colorsOf(pl[0]) != c.colorsOf(pl[1]) {
			n++
		}
	}
	return n
}

// twoEdgePairsLeft reports whether every Center block is built and every
// edge place but two at most holds an Edge pair.
func (c fourByFour) twoEdgePairsLeft() bool {
	return c.unpaired() <= 2 && c.centerBlocksInColorScheme()
}

// edgesPaired reports whether every Center block is built and every edge
// place holds an Edge pair.
func (c fourByFour) edgesPaired() bool {
	return c.unpaired() == 0 && c.centerBlocksInColorScheme()
}

// Once Reduction has built the Center blocks and paired the edges, the
// 4×4's goals are the 3×3's, read off its Pieces by where they sit: the top
// layer is the Pieces at y = 1.5, and the first two layers, under the yellow
// ones, those at y = 0.5 or below.

func top(y float64) bool      { return y == 1.5 }
func firstTwo(y float64) bool { return y <= 0.5 }

// piecesMatchCenters reports whether every Sticker of each Piece at a
// height at has the color of the Center block on its face.
func (c fourByFour) piecesMatchCenters(at func(y float64) bool) bool {
	for _, p := range def.Pieces {
		if !at(p.Position[1]) {
			continue
		}
		for _, s := range p.Stickers {
			if c.letters[s] != c.centerOf(faces[s/16]) {
				return false
			}
		}
	}
	return true
}

// whiteCrossOnTop reports whether the white Center block is on top with the
// four white Edge pairs around it, white up, each matching the Center block
// beside it.
func (c fourByFour) whiteCrossOnTop() bool {
	if !c.whiteCenterBlockOnTop() {
		return false
	}
	for _, p := range def.Pieces {
		if len(p.Stickers) != 2 || !top(p.Position[1]) {
			continue
		}
		up, side := p.Stickers[0], p.Stickers[1]
		if c.letters[up] != 'W' || c.letters[side] != c.centerOf(faces[side/16]) {
			return false
		}
	}
	return c.edgesPaired()
}

func (c fourByFour) whiteLayerOnTop() bool {
	return c.whiteCenterBlockOnTop() && c.piecesMatchCenters(top) && c.edgesPaired()
}

// firstTwoLayersWhiteDown reports whether the white Center block is on the
// bottom with the first two layers done: every Sticker of their Pieces
// matching the Center block on its face.
func (c fourByFour) firstTwoLayersWhiteDown() bool {
	return c.whiteCenterBlockOnBottom() && c.piecesMatchCenters(firstTwo) && c.edgesPaired()
}

// topEdgesYellowUp counts the edges on top with yellow facing up.
func (c fourByFour) topEdgesYellowUp() int {
	n := 0
	for _, p := range def.Pieces {
		if len(p.Stickers) == 2 && top(p.Position[1]) && c.letters[p.Stickers[0]] == 'Y' {
			n++
		}
	}
	return n
}

// noEdgeFlipParity reports whether the first two layers are done, with white
// on the bottom, and the top Edge pairs with yellow up come in an even
// number, as a 3×3's top edges always do.
func (c fourByFour) noEdgeFlipParity() bool {
	return c.topEdgesYellowUp()%4 == 0 && c.firstTwoLayersWhiteDown()
}

func (c fourByFour) yellowCrossOnTop() bool {
	return c.topEdgesYellowUp() == 8 && c.firstTwoLayersWhiteDown()
}

func (c fourByFour) yellowFaceOnTop() bool {
	return c.letters[:16] == strings.Repeat("Y", 16) && c.firstTwoLayersWhiteDown()
}

// yellowCornersInPlace reports whether the whole top is yellow, with every
// top corner matching the Center blocks beside it.
func (c fourByFour) yellowCornersInPlace() bool {
	if !c.yellowFaceOnTop() {
		return false
	}
	for _, p := range def.Pieces {
		if len(p.Stickers) == 3 && top(p.Position[1]) {
			for _, s := range p.Stickers {
				if c.letters[s] != c.centerOf(faces[s/16]) {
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
func (c fourByFour) topEdgesSwappedOddly() bool {
	to := map[byte]byte{} // by the side an Edge pair is on, the side it belongs on
	for _, p := range def.Pieces {
		if len(p.Stickers) == 2 && top(p.Position[1]) {
			side := p.Stickers[1]
			for _, f := range []byte("RFLB") {
				if c.centerOf(f) == c.letters[side] {
					to[faces[side/16]] = f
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

// noEdgeSwapParity reports whether the top is yellow with its corners in
// place, over the first two layers with white on the bottom, and the top
// Edge pairs need an even number of swaps.
func (c fourByFour) noEdgeSwapParity() bool {
	return c.yellowCornersInPlace() && !c.topEdgesSwappedOddly()
}

func (c fourByFour) solvedWhiteDown() bool { return c.whiteCenterBlockOnBottom() && c.IsSolved() }
