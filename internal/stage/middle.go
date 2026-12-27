package stage

import "github.com/stevemiketa/rubiks-tutor/internal/engine"

// MiddleEdges is the layer-by-layer middle layer, with this name and goal.
// It rotates the Cube so white is on the bottom, then puts the four
// middle-layer edges in one at a time, the one taking the fewest Moves first.
// For each edge on top, it rotates the Cube about y so the side matching the
// edge's side color is in front, turns the top to bring the edge above that
// side's center, and inserts it to the right or to the left, toward the side
// matching its top color. An edge in the middle layer in the wrong place, or
// flipped in its own, is first rotated to front-right and taken out with a
// right insert.
func (c *Cube) MiddleEdges(name, goal string) Spec {
	const id = "middle-edges"
	m := &middleEdges{
		Cube:        c,
		rightInsert: c.algorithm(id, "Right insert", "U R U' R' U' F' U F"),
		leftInsert:  c.algorithm(id, "Left insert", "U' L' U L U F U' F'"),
		y:           c.needs(id, "y y' y2"),
		u:           c.needs(id, "U U' U2"),
		toBottom:    c.turning(id, "on the bottom", toBottom),
		frontRight:  c.mustPlace(c.faceF, c.faceR),
		frontLeft:   c.mustPlace(c.faceF, c.faceL),
		upFront:     c.mustPlace(c.faceU, c.faceF),
	}
	return Spec{
		ID:   id,
		Name: name,
		Goal: goal,
		Pieces: c.pieces.NamesWhere(func(p Piece[color]) bool {
			return isEdge(p) && !p.Has(c.white) && !p.Has(c.yellow)
		}),
		Finished: m.finished,
		Solve:    m.solve,
	}
}

type middleEdges struct {
	*Cube
	rightInsert, leftInsert        Algorithm
	y, u                           []engine.Move
	toBottom                       turning
	frontRight, frontLeft, upFront Place
}

// finished reports whether, with white on the bottom, every Piece of the
// bottom and middle layers is in place.
func (m *middleEdges) finished(st engine.State) bool {
	st, ok := m.turnedWhite(st, m.toBottom)
	return ok && m.allInPlace(st, m.belowTop)
}

func (m *middleEdges) solve(b *Builder) {
	m.turnWhite(b, m.sides, m.toBottom)
	todo := [][2]color{}
	for _, pair := range m.sidePairs {
		st := b.State()
		if !m.inPlace(st, m.sides.frame(st), m.where(st, pair[:]...)) {
			todo = append(todo, pair)
		}
	}
	for len(todo) > 0 {
		next := Cheapest(b, todo, m.insert)
		m.insert(b, todo[next])
		todo = append(todo[:next], todo[next+1:]...)
	}
}

// insert puts the middle-layer edge with these colors in place, with white
// on the bottom, leaving the first layer and the other middle-layer edges as
// they were.
func (m *middleEdges) insert(b *Builder, pair [2]color) {
	pieceColors := pair[:]
	name := "the " + m.call(pieceColors...)

	if at := m.where(b.State(), pieceColors...); m.inMiddle(at) {
		note := "rotate so " + name + " is at front-right, to take it out of the wrong place"
		if m.belongsAt(m.sides.frame(b.State()), at, pieceColors...) {
			note = "rotate so " + name + ", flipped in its place, is at front-right, to take it out"
		}
		b.SetUp(m.y, func(st engine.State) bool { return m.holds(st, m.frontRight, pieceColors...) }, note)
		b.Use(m.rightInsert) // takes it up to the top layer
	}

	// The edge is on top: side is the color of its Sticker facing the side,
	// top the color of the one facing up.
	at := m.where(b.State(), pieceColors...)
	var top, side color
	for _, x := range at.Slots[0].Stickers {
		if m.pieces.FaceOf(x) == m.faceU {
			top = colorAt(b.State(), x)
		} else {
			side = colorAt(b.State(), x)
		}
	}
	b.SetUp(m.y, func(st engine.State) bool { return m.sides.frame(st)[m.faceF] == side },
		"rotate so the "+m.call(side)+" is in front, for "+name)
	b.SetUp(m.u, func(st engine.State) bool { return m.holds(st, m.upFront, pieceColors...) },
		"turn the top so "+name+" is above the "+m.call(side))
	insert, into := m.leftInsert, m.frontLeft
	if m.sides.frame(b.State())[m.faceR] == top {
		insert, into = m.rightInsert, m.frontRight
	}
	b.Use(insert)
	if !m.inPlace(b.State(), m.sides.frame(b.State()), into) {
		panic("stage: the " + insert.Name + " did not put " + name + " in place")
	}
}
