package stage

import (
	"slices"

	"github.com/stevemiketa/rubiks-tutor/internal/engine"
)

// The Reduction Method's Parity Stages, for a Cube reduced to a 3×3's
// Pieces, as the 4×4 is once its Center blocks are built and its edges
// paired. Each comes just before the last-layer Stage that a 3×3 can't
// pass without it, starts with white on the bottom, as that Stage does,
// and has no Moves when there is no Parity to fix.

// EdgeFlipParity is Reduction's Edge-flip parity, with this name and goal,
// before the yellow cross. A 3×3 always has an even number of top edges
// with yellow facing up, and the yellow cross can't be made from any other;
// a reduced Cube with an odd number has Edge-flip parity. It turns the top
// so the front Edge pair has yellow facing the front, and does Edge-flip
// parity, which flips it so yellow faces up. Edge-flip parity also swaps the
// two top front corners, and the Edge pairs on the left and right of the
// top, which keep yellow facing the way it did, so the number facing up
// becomes even. The later Stages put the top's Pieces in place, wherever
// they are. It leaves the layers below the top as they were.
func (c *Cube) EdgeFlipParity(name, goal string) Spec {
	const id = "edge-flip-parity"
	p := &edgeFlipParity{
		lastLayer: c.lastLayer(id),
		flip:      c.algorithm(id, "Edge-flip parity", "Rw U2 x Rw U2 Rw U2 Rw' U2 Lw U2 Rw' U2 Rw U2 Rw' U2 Rw'"),
		u:         c.needs(id, "U U' U2"),
	}
	return Spec{
		ID:       id,
		Name:     name,
		Goal:     goal,
		Pieces:   p.yellowEdgeNames(),
		Finished: p.finished(p.even),
		Solve:    p.solve,
	}
}

type edgeFlipParity struct {
	lastLayer
	flip Algorithm
	u    []engine.Move
}

// even reports whether an even number of the top Edge pairs have yellow
// facing up.
func (p *edgeFlipParity) even(st engine.State) bool { return p.countYellowUp(st, p.edges)%2 == 0 }

func (p *edgeFlipParity) solve(b *Builder) {
	p.putWhiteOnBottom(b)
	if p.even(b.State()) {
		return
	}
	front := p.edges[0]
	b.SetUp(p.u, func(st engine.State) bool { return p.colorOn(st, front, p.faceU) != p.yellow },
		"turn the top so the front "+p.names.Edge+" has yellow facing the front, to flip it")
	b.Use(p.flip)
	if !p.even(b.State()) || !p.firstLayersDone(b.State()) {
		panic("stage: Edge-flip parity did not fix the Edge-flip parity")
	}
}

// EdgeSwapParity is Reduction's Edge-swap parity, with this name and goal,
// before the yellow edges. With the top corners in place, a 3×3's top edges
// always need an even number of swaps to reach their places, and the
// yellow edges can't be finished from any other; a reduced Cube that needs
// an odd number has Edge-swap parity. Edge-swap parity swaps the front and
// back Edge pairs on top, and nothing else you can see, which makes the
// number even. If it would put every top Edge pair in place from a rotation
// about y, the Stage rotates first, so the yellow edges have nothing left to
// do.
func (c *Cube) EdgeSwapParity(name, goal string) Spec {
	const id = "edge-swap-parity"
	p := &edgeSwapParity{
		lastLayer: c.lastLayer(id),
		swap:      c.algorithm(id, "Edge-swap parity", "2R2 U2 2R2 Uw2 2R2 2U2"),
		y:         c.needs(id, "y y' y2"),
	}
	return Spec{
		ID:     id,
		Name:   name,
		Goal:   goal,
		Pieces: p.yellowEdgeNames(),
		Finished: p.finished(func(st engine.State) bool {
			return p.yellowFaceOnTop(st) && p.topInPlace(st, p.corners) == len(p.corners) && p.even(st)
		}),
		Solve: p.solve,
	}
}

type edgeSwapParity struct {
	lastLayer
	swap Algorithm
	y    []engine.Move
}

// even reports whether the top Edge pairs need an even number of swaps to
// reach their places: whether taking each from the place it is in to the
// place it belongs in makes an even permutation of the places.
func (p *edgeSwapParity) even(st engine.State) bool {
	fr := p.sides.frame(st)
	to := make([]int, len(p.edges)) // by place, the place its Edge pair belongs in
	for i, pl := range p.edges {
		cs := p.colorsIn(st, pl)
		to[i] = slices.IndexFunc(p.edges, func(into Place) bool { return p.belongsAt(fr, into, cs...) })
		if to[i] < 0 {
			panic("stage: the " + p.call(cs...) + " doesn't belong on top")
		}
	}
	swaps, seen := 0, make([]bool, len(to))
	for i := range to {
		if seen[i] {
			continue
		}
		for j := i; !seen[j]; j = to[j] {
			seen[j] = true
			swaps++
		}
		swaps-- // a cycle of k places takes k-1 swaps
	}
	return swaps%2 == 0
}

func (p *edgeSwapParity) solve(b *Builder) {
	p.putWhiteOnBottom(b)
	if p.even(b.State()) {
		return
	}
	solvesIt := func(st engine.State) bool {
		return p.topInPlace(st.Apply(p.swap.Moves...), p.edges) == len(p.edges)
	}
	if !solvesIt(b.State()) && slices.ContainsFunc(p.y, func(m engine.Move) bool { return solvesIt(b.State().Apply(m)) }) {
		b.SetUp(p.y, solvesIt, "rotate so the two "+p.names.Edge+"s that need swapping are at the front and back")
	}
	b.Use(p.swap)
	if !p.even(b.State()) || !p.firstLayersDone(b.State()) {
		panic("stage: Edge-swap parity did not fix the Edge-swap parity")
	}
}
