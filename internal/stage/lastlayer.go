package stage

import "github.com/stevemiketa/rubiks-tutor/internal/engine"

// The layer-by-layer last layer: the yellow cross, face, corners and edges.
// Each Stage starts by turning white to the bottom, as the middle layer
// leaves it, so the yellow layer is on top, and panics if the layers below
// it aren't done. Each repeats one Algorithm, setting it up with Turns of
// the top or rotations about y, until its goal holds. The Algorithms change
// only the top layer, so the layers below stay done.

// lastLayer is what the last-layer Stages share.
type lastLayer struct {
	*Cube
	toBottom turning
	// edges are the top layer's edge places, none on a Cube with no edges,
	// and corners its corner places.
	edges, corners []Place
}

func (c *Cube) lastLayer(id string) lastLayer {
	l := lastLayer{Cube: c, toBottom: c.turning(id, "on the bottom", toBottom)}
	for _, side := range []int{c.faceF, c.faceR, c.faceB, c.faceL} {
		if edge, ok := c.place(c.faceU, side); ok {
			l.edges = append(l.edges, edge)
		}
	}
	for _, fb := range []int{c.faceF, c.faceB} {
		for _, rl := range []int{c.faceR, c.faceL} {
			l.corners = append(l.corners, c.mustPlace(c.faceU, fb, rl))
		}
	}
	return l
}

// yellowEdgeNames and yellowCornerNames name the last layer's Pieces.
func (l lastLayer) yellowEdgeNames() []string {
	return l.pieces.NamesWhere(func(p Piece[color]) bool { return isEdge(p) && p.Has(l.yellow) })
}

func (l lastLayer) yellowCornerNames() []string {
	return l.pieces.NamesWhere(func(p Piece[color]) bool { return isCorner(p) && p.Has(l.yellow) })
}

// firstLayersDone reports whether every Piece below the top layer is in
// place.
func (l lastLayer) firstLayersDone(st engine.State) bool { return l.allInPlace(st, l.belowTop) }

// finished returns a last-layer Stage's finished check: with white turned
// to the bottom, the layers below the top are done and done holds for the
// top.
func (l lastLayer) finished(done func(engine.State) bool) func(engine.State) bool {
	return func(st engine.State) bool {
		st, ok := l.turnedWhite(st, l.toBottom)
		return ok && l.firstLayersDone(st) && done(st)
	}
}

// putWhiteOnBottom appends the Puzzle rotations, if any, that bring the
// white side to the bottom: after the middle layer, none, and after the
// white corners on a Cube with no middle layer, the x2 that turns it over.
func (l lastLayer) putWhiteOnBottom(b *Builder) {
	l.turnWhite(b, l.sides, l.toBottom)
	if !l.firstLayersDone(b.State()) {
		panic("stage: the layers below the yellow layer aren't done")
	}
}

// yellowUp reports whether each of these top places has yellow facing up.
func (l lastLayer) yellowUp(st engine.State, top ...Place) bool {
	return l.countYellowUp(st, top) == len(top)
}

// countYellowUp counts the places among top that have yellow facing up.
func (l lastLayer) countYellowUp(st engine.State, top []Place) int {
	n := 0
	for _, pl := range top {
		if l.colorOn(st, pl, l.faceU) == l.yellow {
			n++
		}
	}
	return n
}

func (l lastLayer) yellowCrossOnTop(st engine.State) bool { return l.yellowUp(st, l.edges...) }

func (l lastLayer) yellowFaceOnTop(st engine.State) bool {
	return l.yellowCrossOnTop(st) && l.yellowUp(st, l.corners...)
}

// topInPlace counts the Pieces in these top places that are in place.
func (l lastLayer) topInPlace(st engine.State, top []Place) int {
	fr := l.sides.frame(st)
	n := 0
	for _, pl := range top {
		if l.inPlace(st, fr, pl) {
			n++
		}
	}
	return n
}

// YellowCross is the layer-by-layer yellow cross, with this name and goal.
// It counts the top edges with yellow facing up: none, two side by side (an
// L), two opposite (a line), or all four. It turns the top so a line goes
// from left to right, or an L is at the back and left, and does the edge
// flip, until all four face up: a line takes one, an L two, and none three.
func (c *Cube) YellowCross(name, goal string) Spec {
	const id = "yellow-cross"
	y := &yellowCross{
		lastLayer: c.lastLayer(id),
		edgeFlip:  c.algorithm(id, "Edge flip", "F R U R' U' F'"),
		u:         c.needs(id, "U U' U2"),
	}
	return Spec{
		ID:       id,
		Name:     name,
		Goal:     goal,
		Pieces:   y.yellowEdgeNames(),
		Finished: y.finished(y.yellowCrossOnTop),
		Solve:    y.solve,
	}
}

type yellowCross struct {
	lastLayer
	edgeFlip Algorithm
	u        []engine.Move
}

func (y *yellowCross) solve(b *Builder) {
	y.putWhiteOnBottom(b)
	front, right, back, left := y.edges[0], y.edges[1], y.edges[2], y.edges[3]
	for range 3 {
		st := b.State()
		if y.yellowCrossOnTop(st) {
			return
		}
		if y.countYellowUp(st, y.edges) == 2 {
			if y.yellowUp(st, front, back) || y.yellowUp(st, left, right) {
				b.SetUp(y.u, func(st engine.State) bool { return y.yellowUp(st, left, right) },
					"turn the top so the yellow line goes from left to right")
			} else {
				b.SetUp(y.u, func(st engine.State) bool { return y.yellowUp(st, back, left) },
					"turn the top so the yellow L is at the back and left")
			}
		}
		b.Use(y.edgeFlip)
	}
	if !y.yellowCrossOnTop(b.State()) {
		panic("stage: the edge flip did not make the yellow cross")
	}
}

// YellowFace is the layer-by-layer yellow face, with this name and goal. It
// counts the top corners with yellow facing up. With one, it turns the top so
// that corner is at front-left; with none, so the front-left corner has
// yellow facing left; with two, so the front-left corner has yellow facing
// the front. Then it does Sune, and looks again, until all four face up.
func (c *Cube) YellowFace(name, goal string) Spec {
	const id = "yellow-face"
	y := &yellowFace{
		lastLayer: c.lastLayer(id),
		sune:      c.algorithm(id, "Sune", "R U R' U R U2 R'"),
		u:         c.needs(id, "U U' U2"),
		frontLeft: c.mustPlace(c.faceU, c.faceF, c.faceL),
	}
	return Spec{
		ID:       id,
		Name:     name,
		Goal:     goal,
		Pieces:   y.yellowCornerNames(),
		Finished: y.finished(y.yellowFaceOnTop),
		Solve:    y.solve,
	}
}

type yellowFace struct {
	lastLayer
	sune      Algorithm
	u         []engine.Move
	frontLeft Place
}

// frontLeftYellowOn reports whether the front-left corner's yellow Sticker
// is on face f.
func (y *yellowFace) frontLeftYellowOn(st engine.State, f int) bool {
	return y.touches(y.frontLeft, f) && y.colorOn(st, y.frontLeft, f) == y.yellow
}

func (y *yellowFace) solve(b *Builder) {
	y.putWhiteOnBottom(b)
	corner := y.names.Corner
	for range 3 {
		st := b.State()
		if y.yellowFaceOnTop(st) {
			return
		}
		switch y.countYellowUp(st, y.corners) {
		case 1:
			b.SetUp(y.u, func(st engine.State) bool { return y.frontLeftYellowOn(st, y.faceU) },
				"turn the top so the one "+corner+" with yellow on top is at front-left")
		case 0:
			b.SetUp(y.u, func(st engine.State) bool { return y.frontLeftYellowOn(st, y.faceL) },
				"turn the top so the front-left "+corner+" has yellow facing left")
		default:
			b.SetUp(y.u, func(st engine.State) bool { return y.frontLeftYellowOn(st, y.faceF) },
				"turn the top so the front-left "+corner+" has yellow facing the front")
		}
		b.Use(y.sune)
	}
	if !y.yellowFaceOnTop(b.State()) {
		panic("stage: Sune did not make the yellow face")
	}
}

// YellowCorners is the layer-by-layer yellow corners, with this name and
// goal. If a Turn of the top puts every top corner in place, it does that.
// Otherwise, if a Turn puts exactly one in place, it does that Turn (the one
// that needs fewer A-perms, if two do), rotates the Cube about y so that
// corner is at front-left, where the A-perm leaves it, and repeats the
// A-perm, which moves the other three round, until they are in place too.
// If no Turn puts exactly one in place, it does the A-perm first, from where
// it is, and looks again.
func (c *Cube) YellowCorners(name, goal string) Spec {
	const id = "yellow-corners"
	y := &yellowCorners{
		lastLayer: c.lastLayer(id),
		aPerm:     c.algorithm(id, "A-perm", "R' F R' B2 R F' R' B2 R2"),
		u:         c.needs(id, "U U' U2"),
		y:         c.needs(id, "y y' y2"),
		frontLeft: c.mustPlace(c.faceU, c.faceF, c.faceL),
	}
	// The ways to turn the top: not at all, then each Turn of it, in the
	// order SetUp tries them.
	y.topTurns = [][]engine.Move{nil}
	for _, m := range y.u {
		y.topTurns = append(y.topTurns, []engine.Move{m})
	}
	return Spec{
		ID:     id,
		Name:   name,
		Goal:   goal,
		Pieces: y.yellowCornerNames(),
		Finished: y.finished(func(st engine.State) bool {
			return y.yellowFaceOnTop(st) && y.topInPlace(st, y.corners) == len(y.corners)
		}),
		Solve: y.solve,
	}
}

type yellowCorners struct {
	lastLayer
	aPerm     Algorithm
	u, y      []engine.Move
	topTurns  [][]engine.Move
	frontLeft Place
}

func (y *yellowCorners) solve(b *Builder) {
	y.putWhiteOnBottom(b)
	cornersInPlace := func(st engine.State) bool { return y.topInPlace(st, y.corners) == len(y.corners) }
	for range 2 {
		var oneInPlace [][]engine.Move
		for _, turn := range y.topTurns {
			switch y.topInPlace(b.State().Apply(turn...), y.corners) {
			case len(y.corners):
				b.SetUp(y.u, cornersInPlace, "turn the top so the yellow "+y.names.Corner+"s are in place")
				return
			case 1:
				oneInPlace = append(oneInPlace, turn)
			}
		}
		if len(oneInPlace) > 0 {
			y.cycle(b, oneInPlace[Cheapest(b, oneInPlace, y.cycle)])
			return
		}
		b.Use(y.aPerm)
	}
	panic("stage: the A-perm did not put a yellow corner in place")
}

// cycle turns the top by turn, which puts exactly one top corner in place,
// rotates the Cube so that corner is at front-left, and repeats the A-perm
// until the other three are in place.
func (y *yellowCorners) cycle(b *Builder, turn []engine.Move) {
	turned := b.State().Apply(turn...)
	var inPlace []color
	for _, pl := range y.corners {
		if y.topInPlace(turned, []Place{pl}) == 1 {
			inPlace = y.colorsIn(turned, pl)
		}
	}
	name := y.call(inPlace...)
	for _, m := range turn {
		b.Move(m, "turn the top so the "+name+" is in place")
	}
	b.SetUp(y.y, func(st engine.State) bool { return y.holds(st, y.frontLeft, inPlace...) },
		"rotate so the "+name+", which is in place, is at front-left")
	for range 2 {
		if y.topInPlace(b.State(), y.corners) == len(y.corners) {
			return
		}
		b.Use(y.aPerm)
	}
	if y.topInPlace(b.State(), y.corners) != len(y.corners) {
		panic("stage: the A-perm did not put the yellow corners in place")
	}
}

// YellowEdges is the layer-by-layer yellow edges, with this name and goal.
// With every corner in place, only the top edges are left. If one edge is in
// place, it rotates the Cube about y so that edge is at the back, where the
// U-perm leaves it, and repeats the U-perm, which moves the other three
// round, until they are in place too. If none is, it does the U-perm first,
// from where it is, which leaves one in place.
func (c *Cube) YellowEdges(name, goal string) Spec {
	const id = "yellow-edges"
	y := &yellowEdges{
		lastLayer: c.lastLayer(id),
		uPerm:     c.algorithm(id, "U-perm", "R U' R U R U R U' R' U' R2"),
		y:         c.needs(id, "y y' y2"),
	}
	return Spec{
		ID:       id,
		Name:     name,
		Goal:     goal,
		Pieces:   y.yellowEdgeNames(),
		Finished: y.finished(engine.State.IsSolved),
		Solve:    y.solve,
	}
}

type yellowEdges struct {
	lastLayer
	uPerm Algorithm
	y     []engine.Move
}

func (y *yellowEdges) solve(b *Builder) {
	y.putWhiteOnBottom(b)
	if b.State().IsSolved() {
		return
	}
	if y.topInPlace(b.State(), y.edges) == 0 {
		b.Use(y.uPerm)
	}
	var inPlace []color
	for _, pl := range y.edges {
		if y.topInPlace(b.State(), []Place{pl}) == 1 {
			inPlace = y.colorsIn(b.State(), pl)
		}
	}
	back := y.edges[2]
	name := y.call(inPlace...)
	b.SetUp(y.y, func(st engine.State) bool { return y.holds(st, back, inPlace...) },
		"rotate so the "+name+", which is in place, is at the back")
	for range 2 {
		if b.State().IsSolved() {
			return
		}
		b.Use(y.uPerm)
	}
	if !b.State().IsSolved() {
		panic("stage: the U-perm did not put the yellow edges in place")
	}
}
