package stage

import (
	"fmt"
	"math/bits"
	"strings"
	"sync"

	"github.com/stevemiketa/rubiks-tutor/internal/engine"
)

// WhiteCross is the layer-by-layer white cross, with this name and goal.
// With white on top, it places the four white edges one at a time, the
// easiest first. Each edge goes in by the shortest sequence of outer-Layer
// Turns that leaves the edges already placed where they were; they may move
// out of the way and back in meanwhile. Every Move gets a note saying what it
// does for the edge going in.
func (c *Cube) WhiteCross(name, goal string) Spec {
	const id = "white-cross"
	x := &whiteCross{
		Cube:  c,
		turns: c.needs(id, "F F' F2 R R' R2 U U' U2 L L' L2 B B' B2 D D' D2"),
		toTop: c.turning(id, "on top", toTop),
	}
	for i, side := range []int{c.faceF, c.faceR, c.faceB, c.faceL} {
		x.cross[i] = c.mustPlace(c.faceU, side)
	}
	x.tables = sync.OnceValue(x.makeTables)
	return Spec{
		ID:       id,
		Name:     name,
		Goal:     goal,
		Pieces:   c.pieces.NamesWhere(func(p Piece[color]) bool { return isEdge(p) && p.Has(c.white) }),
		Finished: x.finished,
		Solve:    x.solve,
	}
}

type whiteCross struct {
	*Cube
	// turns are the Turns the cross is made with: every outer Layer, in the
	// order ties between equally short sequences are broken.
	turns []engine.Move
	toTop turning
	// cross holds the top-layer place each cross edge belongs in, indexed 0
	// to 3 in this order: front, right, back, left. A cross is a set of
	// these as a bitmask.
	cross  [4]Place
	tables func() *crossTables
}

const allCrossSlots = 1<<4 - 1

// An edge position is where an edge's white Sticker is: one of the 24
// Stickers of the edge places, which gives both the place and which way the
// edge faces.
type edgePos int8

// crossState is the position of the white edge that belongs in each cross
// place.
type crossState [4]edgePos

// crossTables holds what the cross search needs, worked out once from the
// definition.
type crossTables struct {
	stickers [24]int // the Sticker at each edge position
	// home is the edge position of each cross place's top Sticker: where
	// the white Sticker of the edge that belongs there must end up.
	home [4]edgePos
	// partner is the edge position of the other Sticker in the same place.
	partner [24]edgePos
	// after[t][p] is where the Sticker at edge position p goes after
	// turns[t].
	after [][24]edgePos
	// dist[set] holds, for each crossState of the edges in set, the fewest
	// Turns that bring every one of them home. See distance.
	dist [allCrossSlots + 1][]int8
}

func (x *whiteCross) makeTables() *crossTables {
	t := &crossTables{}
	index := make([]edgePos, len(x.puzzle.Definition().Stickers))
	for i := range index {
		index[i] = -1
	}
	n := 0
	for _, edge := range x.places {
		first := edge.Slots[0].Stickers
		if len(first) != 2 {
			continue
		}
		a, b := edgePos(n), edgePos(n+1)
		t.stickers[a], t.stickers[b] = first[0], first[1]
		t.partner[a], t.partner[b] = b, a
		// Every Slot in the place has its Sticker on each face at the same
		// edge position.
		for _, s := range edge.Slots {
			for _, y := range s.Stickers {
				index[y] = b
				if x.pieces.FaceOf(y) == x.pieces.FaceOf(first[0]) {
					index[y] = a
				}
			}
		}
		n += 2
	}
	for i, home := range x.cross {
		t.home[i] = index[x.stickerOn(home, x.faceU)]
	}

	t.after = make([][24]edgePos, len(x.turns))
	for ti, m := range x.turns {
		perm := m.Perm() // the Sticker at s moves to perm[s]
		for p, s := range t.stickers {
			t.after[ti][p] = index[perm[s]]
		}
	}

	for set := 1; set <= allCrossSlots; set++ {
		t.dist[set] = x.searchFromHome(t, set)
	}
	return t
}

// key packs the positions of the edges in set into an index of dist[set]:
// base 24, the lowest cross place first.
func key(set int, s crossState) int {
	k, scale := 0, 1
	for i := range s {
		if set&(1<<i) != 0 {
			k += int(s[i]) * scale
			scale *= 24
		}
	}
	return k
}

// searchFromHome is a breadth-first search over the positions of the edges
// in set, outward from all of them home. Every Turn's inverse is a Turn too,
// so the distance out from home is the distance back.
func (x *whiteCross) searchFromHome(t *crossTables, set int) []int8 {
	size := 1
	for range bits.OnesCount(uint(set)) {
		size *= 24
	}
	dist := make([]int8, size)
	for i := range dist {
		dist[i] = -1
	}
	home := crossState(t.home)
	dist[key(set, home)] = 0
	frontier := []crossState{home}
	for d := int8(1); len(frontier) > 0; d++ {
		var next []crossState
		for _, s := range frontier {
			for ti := range x.turns {
				moved := t.turn(s, ti)
				if k := key(set, moved); dist[k] < 0 {
					dist[k] = d
					next = append(next, moved)
				}
			}
		}
		frontier = next
	}
	return dist
}

// turn returns the crossState after turns[ti].
func (t *crossTables) turn(s crossState, ti int) crossState {
	for i, p := range s {
		s[i] = t.after[ti][p]
	}
	return s
}

// distance is the fewest Turns that bring every edge in set home from s,
// wherever the other edges end up.
func (t *crossTables) distance(set int, s crossState) int {
	return int(t.dist[set][key(set, s)])
}

// edges finds the white edges on a Cube with white on top: for each cross
// place, the position of the white edge whose other color matches the side
// beside that place.
func (x *whiteCross) edges(st engine.State) crossState {
	t := x.tables()
	var whiteAt [len(frame{})]edgePos // by the edge's other color
	for p, s := range t.stickers {
		if colorAt(st, s) == x.white {
			whiteAt[colorAt(st, t.stickers[t.partner[p]])] = edgePos(p)
		}
	}
	var s crossState
	for i := range s {
		s[i] = whiteAt[x.sideColor(st, i)]
	}
	return s
}

// sideColor is the color of the side beside cross place i.
func (x *whiteCross) sideColor(st engine.State, i int) color {
	t := x.tables()
	side := t.stickers[t.partner[t.home[i]]]
	return x.sides.frame(st)[x.pieces.FaceOf(side)]
}

// placed returns the cross places whose edge is home.
func (x *whiteCross) placed(s crossState) int {
	t := x.tables()
	set := 0
	for i, p := range s {
		if p == t.home[i] {
			set |= 1 << i
		}
	}
	return set
}

func (x *whiteCross) finished(st engine.State) bool {
	st, ok := x.turnedWhite(st, x.toTop)
	return ok && x.placed(x.edges(st)) == allCrossSlots
}

func (x *whiteCross) solve(b *Builder) {
	x.turnWhite(b, x.sides, x.toTop)
	t := x.tables()
	s := x.edges(b.State())
	placed := x.placed(s)
	for placed != allCrossSlots {
		// The edge that takes the fewest Turns goes in next.
		next, nextDist := -1, 0
		for i := range s {
			if placed&(1<<i) == 0 {
				if d := t.distance(placed|1<<i, s); next < 0 || d < nextDist {
					next, nextDist = i, d
				}
			}
		}
		set := placed | 1<<next
		for d := nextDist; d > 0; d-- {
			for ti := range x.turns {
				moved := t.turn(s, ti)
				if t.distance(set, moved) != d-1 {
					continue
				}
				b.Move(x.turns[ti], x.note(b.State(), next, placed, s, moved, d == 1))
				s = moved
				break
			}
		}
		placed = set
	}
}

// note explains a Turn made while edge i goes into the cross, from where the
// edges were before it and after it. last says whether it is the Turn that
// finishes putting the edge in.
func (x *whiteCross) note(st engine.State, i, placed int, before, after crossState, last bool) string {
	t := x.tables()
	edge := "the " + x.call(x.white, x.sideColor(st, i))
	beside := x.call(x.sideColor(st, i))
	var displaced, restored int
	for j := range before {
		if placed&(1<<j) == 0 {
			continue
		}
		wasHome, isHome := before[j] == t.home[j], after[j] == t.home[j]
		if wasHome && !isHome {
			displaced |= 1 << j
		}
		if !wasHome && isHome {
			restored |= 1 << j
		}
	}
	moved := before[i] != after[i]

	switch {
	case last && restored != 0 && !moved:
		return fmt.Sprintf("bring back %s, which completes it with %s in place", x.list(st, restored, placed), edge)
	case last && restored != 0:
		return fmt.Sprintf("put %s in place next to the %s, and bring back %s", edge, beside, x.list(st, restored, placed))
	case last:
		return fmt.Sprintf("put %s in place, white on top, next to the %s", edge, beside)
	case moved && displaced != 0:
		return fmt.Sprintf("move %s toward its place; this moves %s out of the way for now", edge, x.list(st, displaced, placed))
	case moved && restored != 0:
		return fmt.Sprintf("move %s toward its place, and bring back %s", edge, x.list(st, restored, placed))
	case moved:
		return fmt.Sprintf("move %s toward its place next to the %s", edge, beside)
	case displaced != 0:
		list, back := x.list(st, displaced, placed), "it comes"
		if !strings.HasPrefix(list, "the cross") && bits.OnesCount(uint(displaced)) > 1 {
			back = "they come"
		}
		return fmt.Sprintf("move %s out of the way so %s can go in; %s back in a moment", list, edge, back)
	case restored != 0:
		return fmt.Sprintf("bring back %s", x.list(st, restored, placed))
	default:
		return fmt.Sprintf("set up the next Turn for %s", edge)
	}
}

// list names the edges in set, or calls them the cross when they are all of
// the placed edges and there are several.
func (x *whiteCross) list(st engine.State, set, placed int) string {
	if set == placed && bits.OnesCount(uint(set)) > 1 {
		return "the cross"
	}
	var names []string
	for i := range x.cross {
		if set&(1<<i) != 0 {
			names = append(names, x.colorsName(x.white, x.sideColor(st, i)))
		}
	}
	if len(names) == 1 {
		return "the " + names[0] + " " + x.names.Edge
	}
	return "the " + strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1] + " " + x.names.Edge + "s"
}
