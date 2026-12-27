package stage

import "github.com/stevemiketa/rubiks-tutor/internal/engine"

// WhiteCorners is the layer-by-layer white corners, with this name and goal,
// which finish the first layer with white on top. If the Cube's sides offer
// several ways to read the first layer's colors, as ByAnchorCorner does, it
// builds it the way that takes the fewest Moves. It rotates the Cube so
// white is on top, then puts the white corners in one at a time, the one
// taking the fewest Moves first. For each, it rotates the Cube about y so
// the corner's place is at front-right, turns the bottom Layer to bring the
// corner below it, and repeats the corner trigger until the corner is in
// place. A corner on top in the wrong place, or twisted in its own, is first
// rotated to front-right: one corner trigger takes it out, and repeating it
// twists one in its place round.
func (c *Cube) WhiteCorners(name, goal string) Spec {
	const id = "white-corners"
	w := &whiteCorners{
		Cube:          c,
		cornerTrigger: c.algorithm(id, "Corner trigger", "R' D' R D"),
		y:             c.needs(id, "y y' y2"),
		d:             c.needs(id, "D D' D2"),
		toTop:         c.turning(id, "on top", toTop),
		frontRight:    c.mustPlace(c.faceU, c.faceF, c.faceR),
		below:         c.mustPlace(c.faceD, c.faceF, c.faceR),
	}
	return Spec{
		ID:       id,
		Name:     name,
		Goal:     goal,
		Pieces:   c.pieces.NamesWhere(func(p Piece[color]) bool { return isCorner(p) && p.Has(c.white) }),
		Finished: w.finished,
		Solve:    w.solve,
	}
}

type whiteCorners struct {
	*Cube
	cornerTrigger Algorithm
	y, d          []engine.Move
	toTop         turning
	// frontRight is the top front-right corner's place, and below the one
	// beneath it.
	frontRight, below Place
}

// finished reports whether, with white on top, every Piece of the top layer
// is in place.
func (w *whiteCorners) finished(st engine.State) bool {
	st, ok := w.turnedWhite(st, w.toTop)
	return ok && w.allInPlace(st, w.inTop)
}

func (w *whiteCorners) solve(b *Builder) {
	if len(w.firstLayer) == 1 {
		w.build(b, w.firstLayer[0])
		return
	}
	w.build(b, w.firstLayer[Cheapest(b, w.firstLayer, w.build)])
}

// build builds the first layer on top, in the frame r reads.
func (w *whiteCorners) build(b *Builder, r reading) {
	w.turnWhite(b, r, w.toTop)
	todo := [][2]color{}
	for _, pair := range w.sidePairs {
		st := b.State()
		if !w.inPlace(st, r.frame(st), w.where(st, w.whiteCorner(pair)...)) {
			todo = append(todo, pair)
		}
	}
	insert := func(b *Builder, pair [2]color) { w.insert(b, r.frame, pair) }
	for len(todo) > 0 {
		next := Cheapest(b, todo, insert)
		insert(b, todo[next])
		todo = append(todo[:next], todo[next+1:]...)
	}
}

func (w *whiteCorners) whiteCorner(pair [2]color) []color { return []color{w.white, pair[0], pair[1]} }

// insert puts the white corner with these side colors in place, in the
// frame frameOf reads, with white on top, leaving the rest of the top layer
// as it was.
func (w *whiteCorners) insert(b *Builder, frameOf func(engine.State) frame, pair [2]color) {
	pieceColors := w.whiteCorner(pair)
	name := w.call(pieceColors...)
	placeAtFrontRight := func(st engine.State) bool { return w.belongsAt(frameOf(st), w.frontRight, pieceColors...) }

	if at := w.where(b.State(), pieceColors...); w.inTop(at) {
		note := "rotate so the " + name + " is at front-right, to take it out of the wrong place"
		if w.belongsAt(frameOf(b.State()), at, pieceColors...) {
			note = "rotate so the " + name + ", twisted in its place, is at front-right"
		}
		b.SetUp(w.y, func(st engine.State) bool { return w.holds(st, w.frontRight, pieceColors...) }, note)
		if !placeAtFrontRight(b.State()) {
			b.Use(w.cornerTrigger) // takes it down to the bottom layer
		}
	}
	b.SetUp(w.y, placeAtFrontRight, "rotate so the "+name+"'s place is at front-right")
	belowOrInItsPlace := func(st engine.State) bool {
		return w.holds(st, w.below, pieceColors...) || w.holds(st, w.frontRight, pieceColors...)
	}
	b.SetUp(w.d, belowOrInItsPlace, "turn the bottom so the "+name+" is below its place")
	for range 5 {
		if w.inPlace(b.State(), frameOf(b.State()), w.frontRight) {
			return
		}
		b.Use(w.cornerTrigger)
	}
	if !w.inPlace(b.State(), frameOf(b.State()), w.frontRight) {
		panic("stage: the corner trigger did not put the " + name + " in place")
	}
}
