package stage

import (
	"fmt"
	"slices"

	"github.com/stevemiketa/rubiks-tutor/internal/engine"
)

// The Reduction Method's Center block Stages, for a Cube whose centers
// aren't fixed, as the 4×4's aren't: the white Center block, the yellow one
// opposite it, then the side Center blocks. Each builds a block on the side
// it turns to the top, one center at a time, with the Center insert: it
// rotates the Cube so a side holding a center of the block's color is in
// front, turns the top so a center of another color is where the Center
// insert takes one out, turns the front so a center of the block's color is
// where the Center insert brings one up, and does the Center insert. The
// Center insert moves centers only between the top and the front, so the
// blocks on the other sides stay built. A center on the side opposite the
// block goes the long way round, by a side beside it, as no Center insert
// joins opposite sides.

// centerBlocks are where a Cube's Center blocks go, which the Center block
// Stages build and the later Stages need built.
type centerBlocks struct {
	// blocks holds the center Stickers of each face: one for each Slot of
	// the place on that face alone.
	blocks [len(frame{})][]int
}

// centerBlocks reads where c's Center blocks go, for the Stage with this id.
// It panics if a face has no centers.
func (c *Cube) centerBlocks(id string) centerBlocks {
	var cb centerBlocks
	for _, pl := range c.places {
		if len(pl.Slots[0].Stickers) != 1 {
			continue
		}
		face := c.pieces.FaceOf(pl.Slots[0].Stickers[0])
		for _, s := range pl.Slots {
			cb.blocks[face] = append(cb.blocks[face], s.Stickers[0])
		}
	}
	for f, block := range cb.blocks {
		if len(block) == 0 {
			panic(fmt.Sprintf("stage: the %s Stage needs Center blocks, and the %s has no centers on %s", id, c.puzzle.ID(), c.faceNames[f]))
		}
	}
	return cb
}

// count counts the centers of color col on face f.
func (cb centerBlocks) count(st engine.State, f int, col color) int {
	n := 0
	for _, s := range cb.blocks[f] {
		if colorAt(st, s) == col {
			n++
		}
	}
	return n
}

// blockOf returns the face whose centers all have color col, or -1 if
// there is none.
func (cb centerBlocks) blockOf(st engine.State, col color) int {
	for f, block := range cb.blocks {
		if cb.count(st, f, col) == len(block) {
			return f
		}
	}
	return -1
}

// allBuilt reports whether every Center block is built: whether each face's
// centers all have one color.
func (cb centerBlocks) allBuilt(st engine.State) bool {
	for f, block := range cb.blocks {
		if cb.count(st, f, colorAt(st, block[0])) != len(block) {
			return false
		}
	}
	return true
}

// centers is what the Center block Stages share.
type centers struct {
	*Cube
	centerBlocks
	// insert is the Center insert. It takes the center at gap out of the
	// top, to the front, and brings the center at source up from the front
	// to the top. No other center leaves its side.
	insert      Algorithm
	gap, source int
	u, f        []engine.Move
	// rotations are the Puzzle rotations, in the order ties between equally
	// short runs of them are broken: those that bring a side to the top
	// first, then those about y.
	rotations []engine.Move
	// faceAfter[r][f] is the face that face f is turned to by rotations[r].
	faceAfter [][len(frame{})]int
	// toTopFront[t][s] is the shortest run of rotations that turns face t to
	// the top and face s, beside it, to the front.
	toTopFront [len(frame{})][len(frame{})][]engine.Move
}

func (c *Cube) centers(id string) *centers {
	cn := &centers{
		Cube:      c,
		insert:    c.algorithm(id, "Center insert", "2R U 2R'"),
		u:         c.needs(id, "U U' U2"),
		f:         c.needs(id, "F F' F2"),
		rotations: c.needs(id, "x x' x2 z z' z2 y y' y2"),
	}
	cn.centerBlocks = c.centerBlocks(id)

	to := moved(cn.insert.Moves)
	cn.gap, cn.source = -1, -1
	for _, s := range cn.blocks[c.faceU] {
		if c.pieces.FaceOf(to[s]) != c.faceU {
			cn.gap = s
		}
	}
	for _, s := range cn.blocks[c.faceF] {
		if c.pieces.FaceOf(to[s]) == c.faceU {
			cn.source = s
		}
	}
	if cn.gap < 0 || cn.source < 0 {
		panic("stage: the Center insert doesn't move a center between the top and the front")
	}

	for _, r := range cn.rotations {
		var after [len(frame{})]int
		perm := r.Perm()
		for f, block := range cn.blocks {
			after[f] = c.pieces.FaceOf(perm[block[0]])
		}
		cn.faceAfter = append(cn.faceAfter, after)
	}
	for t := range cn.toTopFront {
		for s := range cn.toTopFront[t] {
			if s != t && s != c.opposite[t] {
				cn.toTopFront[t][s] = cn.shortestTurn(t, s)
			}
		}
	}
	return cn
}

// shortestTurn searches breadth first for the rotations that turn face t to
// the top and face s to the front.
func (cn *centers) shortestTurn(t, s int) []engine.Move {
	type faces struct{ t, s int }
	paths := map[faces][]engine.Move{{t, s}: {}}
	frontier := []faces{{t, s}}
	for len(frontier) > 0 {
		var next []faces
		for _, at := range frontier {
			if at == (faces{cn.faceU, cn.faceF}) {
				return paths[at]
			}
			for r, m := range cn.rotations {
				to := faces{cn.faceAfter[r][at.t], cn.faceAfter[r][at.s]}
				if _, ok := paths[to]; !ok {
					paths[to] = append(slices.Clone(paths[at]), m)
					next = append(next, to)
				}
			}
		}
		frontier = next
	}
	panic("stage: no Puzzle rotation turns one side to the top and the side beside it to the front")
}

// turned returns the face that face f is on after the rotations in moves.
func (cn *centers) turned(moves []engine.Move, f int) int {
	for _, m := range moves {
		f = cn.faceAfter[slices.Index(cn.rotations, m)][f]
	}
	return f
}

// built reports whether face f holds a whole Center block of one of the
// colors in done.
func (cn *centers) built(st engine.State, f int, done []color) bool {
	return slices.ContainsFunc(done, func(col color) bool { return cn.count(st, f, col) == len(cn.blocks[f]) })
}

// faces lists every face, in face order.
func (cn *centers) faces() []int {
	var all []int
	for f := range cn.blocks {
		all = append(all, f)
	}
	return all
}

// adjacent lists the faces beside face f, in face order.
func (cn *centers) adjacent(f int) []int {
	var beside []int
	for g := range cn.blocks {
		if g != f && g != cn.opposite[f] {
			beside = append(beside, g)
		}
	}
	return beside
}

// mostOf returns, of the faces in from, the one with the most centers of
// color col, then the fewest on the face opposite, then the first.
func (cn *centers) mostOf(st engine.State, from []int, col color) int {
	best := from[0]
	for _, f := range from[1:] {
		if n, m := cn.count(st, f, col), cn.count(st, best, col); n > m ||
			n == m && cn.count(st, cn.opposite[f], col) < cn.count(st, cn.opposite[best], col) {
			best = f
		}
	}
	return best
}

// build gathers the centers of color col into a Center block on face to,
// never moving a center to or from a face that holds a whole block of a
// color in done. It leaves the block on top, unless it was already whole.
func (cn *centers) build(b *Builder, col color, to int, done []color) {
	block := cn.call(col)
	for cn.count(b.State(), to, col) < len(cn.blocks[to]) {
		st := b.State()
		var from []int
		for _, f := range cn.adjacent(to) {
			if !cn.built(st, f, done) && cn.count(st, f, col) > 0 {
				from = append(from, f)
			}
		}
		if len(from) > 0 {
			f := cheapestOf(from, func(f int) int { return cn.transferCost(st, col, to, f) })
			note := "rotate so the " + block + " is on top and a side with a " + cn.colorNames[col] + " center is in front"
			if to == cn.faceU {
				note = "rotate so a side with a " + cn.colorNames[col] + " center is in front"
			}
			cn.transfer(b, col, to, f, note)
			to = cn.faceU
			continue
		}

		// Every center of the color left is on the side opposite the
		// block. As many as the block needs go to a side beside both
		// first, from where the loop brings them on.
		opposite, needed := cn.opposite[to], len(cn.blocks[to])-cn.count(st, to, col)
		if cn.count(st, opposite, col) == 0 {
			panic("stage: no " + cn.colorNames[col] + " center is left to bring to the " + block)
		}
		var via []int
		for _, f := range cn.adjacent(to) {
			if !cn.built(st, f, done) {
				via = append(via, f)
			}
		}
		if len(via) == 0 {
			panic("stage: no side is free to bring a " + cn.colorNames[col] + " center round to the " + block + " by")
		}
		v := cheapestOf(via, func(v int) int { return cn.transferCost(st, col, v, opposite) })
		to = cn.turned(cn.toTopFront[v][opposite], to)
		cn.transfer(b, col, v, opposite, "rotate so the side opposite the "+block+" is in front: its "+cn.colorNames[col]+
			" centers go to the side on top first, then on to the block")
		// The side they go to stays on top, and the one they come from in
		// front, so the next transfers need no rotation, nor its note.
		for cn.count(b.State(), cn.faceF, col) > 0 && cn.count(b.State(), cn.faceU, col) < needed {
			cn.transfer(b, col, cn.faceU, cn.faceF, "")
		}
	}
}

// cheapestOf returns the face of faces that cost gives the least, or the
// first of them on a tie.
func cheapestOf(faces []int, cost func(f int) int) int {
	best, bestCost := -1, 0
	for _, f := range faces {
		if c := cost(f); best < 0 || c < bestCost {
			best, bestCost = f, c
		}
	}
	return best
}

// transferCost is how many Moves a transfer of a center of color col from
// face from to face to takes, not counting the Center insert.
func (cn *centers) transferCost(st engine.State, col color, to, from int) int {
	rotation := cn.toTopFront[to][from]
	st = st.Apply(rotation...)
	cost := len(rotation)
	if colorAt(st, cn.gap) == col {
		cost++
	}
	if colorAt(st, cn.source) != col {
		cost++
	}
	return cost
}

// transfer brings a center of color col from face from to face to, beside
// it: it rotates the Cube so to is on top and from in front, with note,
// sets up the top and the front, and does the Center insert.
func (cn *centers) transfer(b *Builder, col color, to, from int, note string) {
	for _, m := range cn.toTopFront[to][from] {
		b.Move(m, note)
	}
	name := cn.colorNames[col]
	b.SetUp(cn.u, func(st engine.State) bool { return colorAt(st, cn.gap) != col },
		"turn the top so a center that isn't "+name+" is at its back-left, where the Center insert takes one out")
	b.SetUp(cn.f, func(st engine.State) bool { return colorAt(st, cn.source) == col },
		"turn the front so a "+name+" center is at its bottom-right, where the Center insert brings one up")
	b.Use(cn.insert)
}

func isCenter(p Piece[color]) bool { return len(p.Colors) == 1 }

// WhiteCenterBlock is Reduction's white Center block, with this name and
// goal. It builds the block on the side with the most white centers, then
// the fewest on the side opposite, and ends with it on top.
func (c *Cube) WhiteCenterBlock(name, goal string) Spec {
	const id = "white-center-block"
	cn := c.centers(id)
	return Spec{
		ID:       id,
		Name:     name,
		Goal:     goal,
		Pieces:   c.pieces.NamesWhere(func(p Piece[color]) bool { return isCenter(p) && p.Has(c.white) }),
		Finished: func(st engine.State) bool { return cn.blockOf(st, c.white) >= 0 },
		Solve: func(b *Builder) {
			cn.build(b, c.white, cn.mostOf(b.State(), cn.faces(), c.white), nil)
		},
	}
}

// YellowCenterBlock is Reduction's yellow Center block, with this name and
// goal. It turns the Cube over to build the block on top, opposite the
// white one, then turns it back so white is on top.
func (c *Cube) YellowCenterBlock(name, goal string) Spec {
	const id = "yellow-center-block"
	cn := c.centers(id)
	toTop := c.turning(id, "on top", toTop)
	return Spec{
		ID:     id,
		Name:   name,
		Goal:   goal,
		Pieces: c.pieces.NamesWhere(func(p Piece[color]) bool { return isCenter(p) && p.Has(c.yellow) }),
		Finished: func(st engine.State) bool {
			w := cn.blockOf(st, c.white)
			return w >= 0 && cn.count(st, c.opposite[w], c.yellow) == len(cn.blocks[c.opposite[w]])
		},
		Solve: func(b *Builder) {
			w := cn.blockOf(b.State(), c.white)
			if w < 0 {
				panic("stage: the yellow Center block goes opposite the white one, which isn't built")
			}
			cn.build(b, c.yellow, c.opposite[w], []color{c.white})
			c.turnWhite(b, c.sides, toTop)
		},
	}
}

// SideCenterBlocks is Reduction's side Center blocks, with this name and
// goal, built once the white and yellow ones are. It builds them in the
// color-scheme order of the solved Cube, which has white on top, green in
// front, red on the right and blue at the back: the green block on the side
// with the most green centers, then the red block on the side to its right
// with white on top, then the blue block opposite the green one, which
// leaves the orange centers on the last side. With the white and yellow
// blocks beside the top and front throughout, every Center insert leaves
// them built.
func (c *Cube) SideCenterBlocks(name, goal string) Spec {
	const id = "side-center-blocks"
	cn := c.centers(id)
	var scheme frame // each face's color on the solved Cube
	for f, face := range c.puzzle.Definition().Faces {
		scheme[f] = c.colorNamed(face.Color)
	}
	inScheme := func(st engine.State) bool {
		for t, row := range cn.toTopFront {
			for s, rotation := range row {
				if s == t || s == c.opposite[t] {
					continue
				}
				all := true
				for f, block := range cn.blocks {
					all = all && cn.count(st, f, scheme[cn.turned(rotation, f)]) == len(block)
				}
				if all {
					return true
				}
			}
		}
		return false
	}
	return Spec{
		ID:   id,
		Name: name,
		Goal: goal,
		Pieces: c.pieces.NamesWhere(func(p Piece[color]) bool {
			return isCenter(p) && !p.Has(c.white) && !p.Has(c.yellow)
		}),
		Finished: inScheme,
		Solve: func(b *Builder) {
			w := cn.blockOf(b.State(), c.white)
			if w < 0 || cn.blockOf(b.State(), c.yellow) != c.opposite[w] {
				panic("stage: the side Center blocks go between the white and yellow ones, which aren't built")
			}
			front, right, back := scheme[c.faceF], scheme[c.faceR], scheme[c.faceB]
			cn.build(b, front, cn.mostOf(b.State(), cn.adjacent(w), front), []color{c.white, c.yellow})

			w, g := cn.blockOf(b.State(), c.white), cn.blockOf(b.State(), front)
			rotation := cn.toTopFront[w][g]
			r := slices.IndexFunc(cn.faces(), func(f int) bool { return cn.turned(rotation, f) == c.faceR })
			cn.build(b, right, r, []color{c.white, c.yellow, front})

			g = cn.blockOf(b.State(), front)
			cn.build(b, back, c.opposite[g], []color{c.white, c.yellow, front, right})
			if !inScheme(b.State()) {
				panic("stage: the side Center blocks aren't in the color scheme")
			}
		},
	}
}
