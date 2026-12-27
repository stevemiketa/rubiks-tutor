package stage

import (
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/stevemiketa/rubiks-tutor/internal/cube"
	"github.com/stevemiketa/rubiks-tutor/internal/engine"
)

// The Reduction Method's Edge pair Stages, for a Cube whose edge places
// hold two edges each, as the 4×4's do: the Edge pairs, then the last two.
// An edge's Stickers face the way its Slot says, so two edges of the same
// colors in one place always make an Edge pair: matched, or flipped as a
// pair, which the 3×3 Stages fix. Pairing an edge is getting its partner
// into its place.

// edges is what the Edge pair Stages share.
type edges struct {
	*Cube
	places    []Place // the edge places
	edgeSlots []Slot  // the Slots of the edge places
	// slotAt gives, for each Sticker, the index in edgeSlots of the Slot it
	// is in, or -1, and placeOf the index in places of each edge Slot's
	// place.
	slotAt, placeOf []int
	frontRight      Place
	// frontRightSlots are the index in edgeSlots of each Slot at
	// front-right.
	frontRightSlots [2]int
	// blocks are the Center blocks, which must be built before edges can
	// be paired.
	blocks centerBlocks
}

func (c *Cube) edges(id string) *edges {
	e := &edges{Cube: c, frontRight: c.mustPlace(c.faceF, c.faceR), blocks: c.centerBlocks(id)}
	e.slotAt = make([]int, len(c.puzzle.Definition().Stickers))
	for i := range e.slotAt {
		e.slotAt[i] = -1
	}
	for _, pl := range c.places {
		if kindOf(pl.Slots[0].Stickers) != cube.Edge {
			continue
		}
		if len(pl.Slots) != 2 {
			panic(fmt.Sprintf("stage: the %s Stage pairs edges two to a place, and the %s's %s holds %d", id, c.puzzle.ID(), pl.Name, len(pl.Slots)))
		}
		for _, s := range pl.Slots {
			for _, x := range s.Stickers {
				e.slotAt[x] = len(e.edgeSlots)
			}
			e.edgeSlots = append(e.edgeSlots, s)
			e.placeOf = append(e.placeOf, len(e.places))
		}
		e.places = append(e.places, pl)
	}
	e.frontRightSlots = [2]int{e.indexOf(e.frontRight.Slots[0]), e.indexOf(e.frontRight.Slots[1])}
	return e
}

// slotAfter returns the edge Slot that moves take the edge in edge Slot i
// to, where to is where they take each Sticker's Piece, as moved gives it.
func (e *edges) slotAfter(to []int, i int) int { return e.slotAt[to[e.edgeSlots[i].Stickers[0]]] }

// slotsAfter returns, for each edge Slot, the edge Slot that m moves its
// edge to.
func (e *edges) slotsAfter(m engine.Move) []int {
	perm := m.Perm()
	after := make([]int, len(e.edgeSlots))
	for i := range e.edgeSlots {
		after[i] = e.slotAfter(perm, i)
	}
	return after
}

// swapAtFrontRight reads which edge an Algorithm takes out of front-right,
// where to is where it takes each Sticker's Piece, as moved gives it: the
// front-right Slot the edge leaves, the other front-right Slot, and the edge
// Slot the edge goes to. Each is -1 if the Algorithm takes no edge out of
// front-right.
func (e *edges) swapAtFrontRight(to []int) (out, kept, other int) {
	out, kept, other = -1, -1, -1
	for j, fr := range e.frontRightSlots {
		if after := e.slotAfter(to, fr); after != fr {
			out, kept, other = fr, e.frontRightSlots[1-j], after
		}
	}
	return out, kept, other
}

// indexOf returns the index in edgeSlots of Slot s.
func (e *edges) indexOf(s Slot) int { return e.slotAt[s.Stickers[0]] }

// edgeColors returns the colors of the edge in edge Slot i.
func (e *edges) edgeColors(st engine.State, i int) []color {
	var cs []color
	for _, x := range e.edgeSlots[i].Stickers {
		cs = append(cs, colorAt(st, x))
	}
	return cs
}

// partner returns the other edge Slot holding an edge with the same colors
// as the one in edge Slot i.
func (e *edges) partner(st engine.State, i int) int {
	cs := e.edgeColors(st, i)
	for j, s := range e.edgeSlots {
		if j != i && e.pieces.Holds(st, s, cs...) {
			return j
		}
	}
	panic("stage: the " + e.colorsName(cs...) + " edge has no partner")
}

// paired reports whether the two edges in place pl have the same colors.
func (e *edges) paired(st engine.State, pl Place) bool {
	return e.pieces.Holds(st, pl.Slots[1], e.edgeColors(st, e.indexOf(pl.Slots[0]))...)
}

// unpaired lists the indexes in places of the places that hold two edges of
// different colors.
func (e *edges) unpaired(st engine.State) []int {
	var at []int
	for i, pl := range e.places {
		if !e.paired(st, pl) {
			at = append(at, i)
		}
	}
	return at
}

// edgeNames names the edges in these edge Slots, such as "the white-green
// and blue-red edges".
func (e *edges) edgeNames(st engine.State, slots ...int) string {
	var names []string
	for _, i := range slots {
		names = append(names, e.colorsName(e.edgeColors(st, i)...))
	}
	if len(names) == 1 {
		return "the " + names[0] + " edge"
	}
	return "the " + strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1] + " edges"
}

// A search is a breadth-first search over states numbered 0 to n-1, outward
// from targets, through moves, each of which next applies to a state. Every
// move's inverse is one of the moves too, so the distance out from the
// targets is the distance back.
type search struct {
	moves []engine.Move
	next  func(state, move int) int
	dist  []int8 // the fewest moves from each state to a target, or -1
}

func newSearch(n int, targets []int, moves []engine.Move, next func(state, move int) int) *search {
	s := &search{moves: moves, next: next, dist: make([]int8, n)}
	for i := range s.dist {
		s.dist[i] = -1
	}
	frontier := targets
	for _, t := range targets {
		s.dist[t] = 0
	}
	for d := int8(1); len(frontier) > 0; d++ {
		var next []int
		for _, at := range frontier {
			for m := range moves {
				if to := s.next(at, m); s.dist[to] < 0 {
					s.dist[to] = d
					next = append(next, to)
				}
			}
		}
		frontier = next
	}
	return s
}

// path returns the fewest moves from state to a target: at each step, the
// first move that gets one closer.
func (s *search) path(state int) []engine.Move {
	if s.dist[state] < 0 {
		panic("stage: no moves reach the state wanted")
	}
	var path []engine.Move
	for d := s.dist[state]; d > 0; d-- {
		for m := range s.moves {
			if to := s.next(state, m); s.dist[to] == d-1 {
				path = append(path, s.moves[m])
				state = to
				break
			}
		}
	}
	return path
}

// placeWords describes place pl by the faces it touches, front or back
// first, such as "front-left".
func (c *Cube) placeWords(pl Place) string {
	var words []string
	for _, f := range []int{c.faceF, c.faceB, c.faceU, c.faceD, c.faceR, c.faceL} {
		if c.touches(pl, f) {
			words = append(words, map[int]string{c.faceF: "front", c.faceB: "back", c.faceU: "top", c.faceD: "bottom", c.faceR: "right", c.faceL: "left"}[f])
		}
	}
	return strings.Join(words, "-")
}

// pairing is one way to pair the edge in edge Slot kept, at front-right:
// line its partner up in edge Slot other, then turn wide, do the Pairing
// flip and turn wide back, which swaps the edge in the other front-right
// Slot with it.
type pairing struct {
	wide  engine.Move
	slabs string // what wide turns, such as "the top two slabs"
	kept  int
	other int
	// lineUpSearch finds the fewest Turns that bring an edge to other.
	lineUpSearch func() *search
}

// EdgePairs is Reduction's Edge pairs, with this name and goal, once the
// Center blocks are built. It pairs edges at front-right until two places
// are left unpaired, which the last two Edge pairs Stage pairs. If the
// front-right place is paired, it brings an unpaired place there first, by
// a rotation about y or the fewest outer Turns. Then it keeps one of the two
// edges there, and brings the other edge with the same colors level with it
// in the middle band, at front-left or back-right, with the fewest Turns of
// the top, the bottom, the left and the back, which leave front-right as it
// is. A Wide Turn of the top or bottom two slabs then brings that edge to
// front-right, the Pairing flip flips the place, which swaps the two edges
// there, and the Wide Turn back brings the kept edge home beside its
// partner. Outer Turns, rotations and the Pairing flip, with its Wide Turns,
// leave the Center blocks built and every paired place paired, so each step
// pairs one more place at least.
func (c *Cube) EdgePairs(name, goal string) Spec {
	const id = "edge-pairs"
	e := c.edges(id)
	pairingFlip := c.algorithm(id, "Pairing flip", "R U R' F R' F' R")
	toFrontRight := c.needs(id, "y y' y2 U U' U2 D D' D2 R R' R2 F F' F2 L L' L2 B B' B2")
	lineUp := c.needs(id, "U U' U2 D D' D2 L L' L2 B B' B2")
	wide := c.needs(id, "Uw Uw' Dw Dw'")

	// Each Wide Turn, the Pairing flip and the Wide Turn back swap the edge
	// in one front-right Slot with one in a Slot level with the other.
	var pairings []pairing
	for _, w := range wide {
		to := moved(append(append([]engine.Move{w}, pairingFlip.Moves...), w.Inverse()))
		p := pairing{wide: w, slabs: map[string]string{"Uw": "the top two slabs", "Dw": "the bottom two slabs"}[w.Layer()]}
		_, p.kept, p.other = e.swapAtFrontRight(to)
		if p.kept < 0 || e.slotAfter(to, p.kept) != p.kept || e.slotAfter(to, p.other) == p.other {
			panic("stage: " + w.String() + ", the Pairing flip and " + w.Inverse().String() + " don't swap one edge at front-right")
		}
		pairings = append(pairings, p)
	}

	slotMoves := make([][]int, len(lineUp))
	for m, move := range lineUp {
		slotMoves[m] = e.slotsAfter(move)
	}
	for i := range pairings {
		other := pairings[i].other
		pairings[i].lineUpSearch = sync.OnceValue(func() *search {
			return newSearch(len(e.edgeSlots), []int{other}, lineUp, func(i, m int) int { return slotMoves[m][i] })
		})
	}

	frontRightIndex := e.placeOf[e.frontRightSlots[0]]
	placeMoves := make([][]int, len(toFrontRight))
	for m, move := range toFrontRight {
		after := e.slotsAfter(move)
		placeMoves[m] = make([]int, len(e.places))
		for p := range e.places {
			placeMoves[m][p] = e.placeOf[after[e.indexOf(e.places[p].Slots[0])]]
		}
	}
	toFrontRightSearch := sync.OnceValue(func() *search {
		return newSearch(len(e.places), []int{frontRightIndex}, toFrontRight, func(p, m int) int { return placeMoves[m][p] })
	})

	return Spec{
		ID:     id,
		Name:   name,
		Goal:   goal,
		Pieces: c.pieces.NamesWhere(isEdge),
		Finished: func(st engine.State) bool {
			return e.blocks.allBuilt(st) && len(e.unpaired(st)) <= 2
		},
		Solve: func(b *Builder) {
			for len(e.unpaired(b.State())) > 2 {
				st := b.State()
				if e.paired(st, e.frontRight) {
					s := toFrontRightSearch()
					next := -1
					for _, p := range e.unpaired(st) {
						if next < 0 || s.dist[p] < s.dist[next] {
							next = p
						}
					}
					names := e.edgeNames(st, e.indexOf(e.places[next].Slots[0]), e.indexOf(e.places[next].Slots[1]))
					for _, m := range s.path(next) {
						note := "bring " + names + ", which don't match, to front-right"
						if m.IsRotation() {
							note = "rotate so " + names + ", which don't match, are at front-right"
						}
						b.Move(m, note)
					}
					st = b.State()
				}

				best, bestCost := -1, int8(0)
				for i, p := range pairings {
					if cost := p.lineUpSearch().dist[e.partner(st, p.kept)]; best < 0 || cost < bestCost {
						best, bestCost = i, cost
					}
				}
				p := pairings[best]
				name := e.colorsName(e.edgeColors(st, p.kept)...)
				for _, m := range p.lineUpSearch().path(e.partner(st, p.kept)) {
					b.Move(m, "move the other "+name+" edge to "+c.placeWords(e.places[e.placeOf[p.other]])+", level with the one at front-right")
				}
				b.Move(p.wide, "turn "+p.slabs+" to bring the other "+name+" edge to front-right")
				b.Use(pairingFlip)
				b.Move(p.wide.Inverse(), "turn "+p.slabs+" back, which pairs the "+name+" edges at front-right")
				if !e.paired(b.State(), e.frontRight) {
					panic("stage: the Pairing flip did not pair the " + name + " edges")
				}
			}
		},
	}
}

// LastTwoEdgePairs is Reduction's last two Edge pairs, with this name and
// goal. The two places Edge pairs leaves unpaired hold the edges of two
// Edge pairs, mixed: one of each in each place. With the fewest rotations
// about y and outer Turns, it brings the places to front-right and
// front-left, with the two edges of one pair at the bottom of both, then
// does Last two edges, which swaps the edge at the top of front-right with
// the one at the bottom of front-left, pairing both places.
func (c *Cube) LastTwoEdgePairs(name, goal string) Spec {
	const id = "last-two-edge-pairs"
	e := c.edges(id)
	lastTwo := c.algorithm(id, "Last two edges", "Dw R F' U R' F Dw'")
	setUp := c.needs(id, "y y' y2 U U' U2 D D' D2 R R' R2 F F' F2 L L' L2 B B' B2")

	// Last two edges swaps the edges in edge Slots swapped and other, which
	// pairs both places if kept, the other front-right Slot, and other hold
	// one pair's edges, and so swapped and otherKept the other pair's.
	swapped, kept, other := e.swapAtFrontRight(moved(lastTwo.Moves))
	if swapped < 0 {
		panic("stage: Last two edges doesn't swap an edge at front-right")
	}
	otherPlace := e.places[e.placeOf[other]]
	otherKept := e.indexOf(otherPlace.Slots[0])
	if otherKept == other {
		otherKept = e.indexOf(otherPlace.Slots[1])
	}

	// The search is over where two edges of one pair are: a*n + b for the
	// edges in edge Slots a and b.
	n := len(e.edgeSlots)
	after := make([][]int, len(setUp))
	for m, move := range setUp {
		after[m] = e.slotsAfter(move)
	}
	next := func(state, m int) int { return after[m][state/n]*n + after[m][state%n] }
	search := sync.OnceValue(func() *search {
		return newSearch(n*n, []int{kept*n + other, other*n + kept, swapped*n + otherKept, otherKept*n + swapped}, setUp, next)
	})

	return Spec{
		ID:     id,
		Name:   name,
		Goal:   goal,
		Pieces: c.pieces.NamesWhere(isEdge),
		Finished: func(st engine.State) bool {
			return e.blocks.allBuilt(st) && len(e.unpaired(st)) == 0
		},
		Solve: func(b *Builder) {
			st := b.State()
			unpaired := e.unpaired(st)
			switch len(unpaired) {
			case 0:
				return
			case 2:
			default:
				panic(fmt.Sprintf("stage: %d places are unpaired, not the last two", len(unpaired)))
			}
			first := e.places[unpaired[0]]
			x, y := e.indexOf(first.Slots[0]), e.indexOf(first.Slots[1])
			state := x*n + e.partner(st, x)
			path := search().path(state)
			for m := range path {
				state = next(state, slices.Index(setUp, path[m]))
			}
			below := e.colorsName(e.edgeColors(st, x)...)
			if a := state / n; a != kept && a != other {
				below = e.colorsName(e.edgeColors(st, y)...)
			}
			for _, m := range path {
				b.Move(m, "set up the last unpaired edges at front-right and "+c.placeWords(otherPlace)+", with the two "+below+" edges below the others")
			}
			b.Use(lastTwo)
			if len(e.unpaired(b.State())) > 0 {
				panic("stage: Last two edges did not pair the last two Edge pairs")
			}
		},
	}
}
