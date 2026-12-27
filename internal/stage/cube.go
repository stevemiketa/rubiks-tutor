package stage

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/stevemiketa/rubiks-tutor/internal/cube"
	"github.com/stevemiketa/rubiks-tutor/internal/engine"
)

// Cube is a Cube as the library's Stage components see it: its Puzzle on the
// engine, the places, faces and colors read from its definition, and what
// its Method configures, which is where each side's color comes from and
// what it calls the Pieces a place holds. A Cube's module makes one with
// NewCube, then lists its Method's Stages as components made from it, each
// given the Stage's name and goal:
//
//	cube := stage.NewCube(puzzle, stage.ByCenters, stage.Names{Center: "center", Edge: "edge", Corner: "corner"})
//	method := stage.Method{cube.WhiteCross("White cross", "Make a white cross on top, …"), …}
//
// A component owns the rest: its steps, its Algorithms and their notation,
// its note templates, its Stage id, its finished check and its panic guards.
// It finds Pieces by the faces a place touches and the colors of the Pieces
// it holds, never by a coordinate or a Slot name, and it parses its Moves by
// name on the Puzzle as it is made. So a component that needs a Move its
// Puzzle lacks panics when the module that configures it loads.
type Cube struct {
	puzzle *engine.Puzzle
	pieces *Pieces[color]
	places []Place
	names  Names

	// The faces, as their index in the definition's faces, and the face
	// opposite each.
	faceNames                                []string
	faceU, faceR, faceF, faceD, faceL, faceB int
	opposite                                 []int

	colorNames    []string // by color
	white, yellow color
	oppositeColor []color // by color: the color opposite it on the solved Cube
	// sidePairs are the four pairs of side colors that meet: the side
	// colors of a white corner, or of a yellow one, and the colors of a
	// middle-layer edge. Each pair is in the order Piece names list colors
	// in.
	sidePairs [][2]color

	// sides reads the sides' colors for every Stage but the white corners,
	// which may build the first layer as any of firstLayer reads them.
	sides      reading
	firstLayer []reading
}

// color is a Sticker color, as its index in the definition's colors.
type color int

// Names says what a Cube's Method calls the Pieces a place holds, by how
// many faces the place touches, as its notes name them: the 3×3 says
// "white-green edge", and the 4×4 "white-green Edge pair". Notes make the
// plural by adding "s".
type Names struct {
	Center string // what a place on one face holds: "center", or "Center block"
	Edge   string // on two faces: "edge", or "Edge pair"
	Corner string // on three: "corner"
}

// of returns what a place holding Pieces of kind k holds.
func (n Names) of(k cube.Kind) string {
	return [...]string{cube.Center: n.Center, cube.Edge: n.Edge, cube.Corner: n.Corner}[k]
}

// Sides says where a Cube's Method reads each side's color from: the color
// a Piece's Sticker on that side has once the Piece is in place.
type Sides struct {
	anchor string // the color of the corners ByAnchorCorner reads; "" for ByCenters
}

// ByCenters reads each side's color off the center on it: the 3×3's center
// Piece, or the 4×4's Center block once Reduction has built it. The centers
// say where every Piece belongs, whichever way the Cube faces.
var ByCenters = Sides{}

// ByAnchorCorner reads the sides' colors off a corner with the color named
// c, such as "white", for a Cube with no centers, as the 2×2 is: each face
// the corner touches has the color of its Sticker there, and the face
// opposite has the opposite color. The white corners Stage may build the
// first layer round any corner with that color, and picks the one that
// takes the fewest Moves. Once it is built, each of its corners gives the
// same colors, so the later Stages read them off any one.
func ByAnchorCorner(c string) Sides { return Sides{anchor: c} }

// A reading is one way to read the sides' colors off a State.
type reading struct {
	frame func(engine.State) frame
	// so finishes a note on a Puzzle rotation that turns the white side
	// where, such as "on top", by saying what the rotation is for: "the
	// white center is on top".
	so func(where string) string
}

// frame gives, for each face, the color a Piece's Sticker on that face has
// when the Piece is in place.
type frame [6]color

// on returns the color fr gives face f.
func (fr frame) on(f int) color { return fr[f] }

// faceColored returns the face fr gives color c, or -1 if there is none.
func (fr frame) faceColored(c color) int { return slices.Index(fr[:], c) }

// NewCube reads a Cube's definition for the library's components, which
// read each side's color as sides says and name what a place holds as names
// says. It panics if the definition isn't a Cube's: six faces named U R F D
// L B, and white and yellow among its colors.
func NewCube(p *engine.Puzzle, sides Sides, names Names) *Cube {
	def := p.Definition()
	c := &Cube{puzzle: p, pieces: PiecesOf[color](p), names: names}
	c.places = c.pieces.Places()

	for _, f := range def.Faces {
		c.faceNames = append(c.faceNames, f.Name)
	}
	if len(c.faceNames) != len(frame{}) {
		panic(fmt.Sprintf("stage: the %s has %d faces, not a Cube's %d", p.ID(), len(c.faceNames), len(frame{})))
	}
	c.faceU, c.faceR, c.faceF = c.faceNamed("U"), c.faceNamed("R"), c.faceNamed("F")
	c.faceD, c.faceL, c.faceB = c.faceNamed("D"), c.faceNamed("L"), c.faceNamed("B")
	c.opposite = make([]int, len(def.Faces))
	for a, b := range map[string]string{"U": "D", "D": "U", "R": "L", "L": "R", "F": "B", "B": "F"} {
		c.opposite[c.faceNamed(a)] = c.faceNamed(b)
	}

	for _, col := range def.Colors {
		c.colorNames = append(c.colorNames, col.Name)
	}
	c.white, c.yellow = c.colorNamed("white"), c.colorNamed("yellow")
	colorOn := func(f int) color { return c.colorNamed(def.Faces[f].Color) }
	c.oppositeColor = make([]color, len(def.Colors))
	for f := range def.Faces {
		c.oppositeColor[colorOn(f)] = colorOn(c.opposite[f])
	}
	for a := range color(len(c.colorNames)) {
		for b := a + 1; b < color(len(c.colorNames)); b++ {
			if !slices.Contains([]color{c.white, c.yellow}, a) && !slices.Contains([]color{c.white, c.yellow}, b) && c.oppositeColor[a] != b {
				c.sidePairs = append(c.sidePairs, [2]color{a, b})
			}
		}
	}

	c.sides, c.firstLayer = sides.read(c)
	return c
}

// read returns how a Cube's Stages read its sides: the reading every Stage
// uses, and the readings the white corners Stage may build the first layer
// in.
func (s Sides) read(c *Cube) (reading, []reading) {
	if s.anchor == "" {
		r := c.byCenters()
		return r, []reading{r}
	}
	anchor := c.colorNamed(s.anchor)
	var corners []reading
	for _, pair := range c.sidePairs {
		cs := []color{anchor, pair[0], pair[1]}
		corners = append(corners, reading{
			frame: func(st engine.State) frame { return c.frameAround(st, cs) },
			so:    func(where string) string { return "the " + c.call(cs...) + " has white " + where },
		})
	}
	settled := reading{
		frame: corners[0].frame,
		so:    func(where string) string { return "the white face is " + where },
	}
	return settled, corners
}

// byCenters reads each side's color off the place on that face alone.
func (c *Cube) byCenters() reading {
	var on [len(frame{})]int // the Sticker on each face that gives its color
	for f := range on {
		on[f] = -1
	}
	for _, pl := range c.places {
		if s := pl.Slots[0].Stickers; kindOf(s) == cube.Center {
			on[c.pieces.FaceOf(s[0])] = s[0]
		}
	}
	if slices.Contains(on[:], -1) {
		panic("stage: ByCenters reads each side's color off its center, and the " + c.puzzle.ID() + " has none")
	}
	return reading{
		frame: func(st engine.State) frame {
			var fr frame
			for f, s := range on {
				fr[f] = colorAt(st, s)
			}
			return fr
		},
		so: func(where string) string { return "the " + c.call(c.white) + " is " + where },
	}
}

// frameAround returns the frame in which the Pieces with these colors are in
// place, wherever they are and however they are twisted: each face they
// touch has the color of their Sticker there, and the face opposite has the
// opposite color.
func (c *Cube) frameAround(st engine.State, cs []color) frame {
	var fr frame
	for _, x := range c.where(st, cs...).Slots[0].Stickers {
		col, f := colorAt(st, x), c.pieces.FaceOf(x)
		fr[f], fr[c.opposite[f]] = col, c.oppositeColor[col]
	}
	return fr
}

func (c *Cube) faceNamed(name string) int {
	f := slices.Index(c.faceNames, name)
	if f < 0 {
		panic(fmt.Sprintf("stage: the %s has no face %s", c.puzzle.ID(), name))
	}
	return f
}

func (c *Cube) colorNamed(name string) color {
	col := slices.Index(c.colorNames, name)
	if col < 0 {
		panic(fmt.Sprintf("stage: the %s has no color %s", c.puzzle.ID(), name))
	}
	return color(col)
}

// colorAt returns the color of Sticker s.
func colorAt(st engine.State, s int) color { return color(st.Color(s)) }

// kindOf returns the kind of Piece with one of these on each face it
// touches, such as a Slot's Stickers or a Piece's colors.
func kindOf[T any](onEachFace []T) cube.Kind { return cube.Kind(len(onEachFace)) }

func isCenter(p Piece[color]) bool { return kindOf(p.Colors) == cube.Center }
func isEdge(p Piece[color]) bool   { return kindOf(p.Colors) == cube.Edge }
func isCorner(p Piece[color]) bool { return kindOf(p.Colors) == cube.Corner }

// call names the Pieces with these colors, given in any order, as the
// Method calls them, such as "white-green edge".
func (c *Cube) call(cs ...color) string { return c.colorsName(cs...) + " " + c.names.of(kindOf(cs)) }

// colorsName joins the names of these colors, given in any order, in the
// order Piece names list them, such as "white-green".
func (c *Cube) colorsName(cs ...color) string {
	var names []string
	for _, col := range slices.Sorted(slices.Values(cs)) {
		names = append(names, c.colorNames[col])
	}
	return strings.Join(names, "-")
}

// Moves

// needs returns the Moves in notation on c's Puzzle, for the Stage with this
// id. It panics if the Puzzle lacks one, so that a component that needs a
// Move its Puzzle lacks panics as it is made.
func (c *Cube) needs(id, notation string) []engine.Move {
	moves, err := c.puzzle.ParseMoves(notation)
	if pe := (*engine.ParseError)(nil); errors.As(err, &pe) {
		panic(fmt.Sprintf("stage: the %s Stage needs the Move %q, which the %s lacks", id, pe.Token, c.puzzle.ID()))
	} else if err != nil {
		panic(err)
	}
	return moves
}

// algorithm returns one of the Algorithms of the Stage with this id,
// written in Cube notation, on c's Puzzle.
func (c *Cube) algorithm(id, name, notation string) Algorithm {
	return Algorithm{Name: name, Moves: c.needs(id, notation)}
}

// moved returns where moves take each Sticker's Piece: the Piece at Sticker
// s ends up at Sticker moved(moves)[s]. A component reads what its
// Algorithms do from it, rather than from where their Pieces are.
func moved(moves []engine.Move) []int {
	var to []int
	for _, m := range moves {
		perm := m.Perm()
		if to == nil {
			to = perm
			continue
		}
		for s := range to {
			to[s] = perm[to[s]]
		}
	}
	return to
}

// turning gives, for each face, the Puzzle rotations that turn it where it
// says: none, or one of x, x', x2, z, z'.
type turning struct {
	where string // such as "on top"
	from  [len(frame{})][]engine.Move
}

// toTop and toBottom give, by name, the Puzzle rotation that turns each face
// to the top or to the bottom.
var (
	toTop    = map[string]string{"U": "", "D": "x2", "F": "x", "B": "x'", "R": "z'", "L": "z"}
	toBottom = map[string]string{"U": "x2", "D": "", "F": "x'", "B": "x", "R": "z", "L": "z'"}
)

// turning returns the rotations notation gives, by face name, for the Stage
// with this id.
func (c *Cube) turning(id, where string, notation map[string]string) turning {
	t := turning{where: where}
	for f, name := range c.faceNames {
		t.from[f] = c.needs(id, notation[name])
	}
	return t
}

// turnWhite appends the Puzzle rotations, if any, that turn the side r reads
// as white to where t turns it, each with a note saying what it is for.
func (c *Cube) turnWhite(b *Builder, r reading, t turning) {
	f := r.frame(b.State()).faceColored(c.white)
	if f < 0 {
		panic("stage: no side of the " + c.puzzle.ID() + " is white")
	}
	for _, m := range t.from[f] {
		note := "rotate the Cube so " + r.so(t.where)
		if m.Angle() == 180 {
			note = "turn the Cube over so " + r.so(t.where)
		}
		b.Move(m, note)
	}
}

// turnedWhite returns st rotated so that the side c's sides read as white is
// where t turns it, and whether any side is white.
func (c *Cube) turnedWhite(st engine.State, t turning) (engine.State, bool) {
	f := c.sides.frame(st).faceColored(c.white)
	if f < 0 {
		return st, false
	}
	return st.Apply(t.from[f]...), true
}

// Places

// place returns the place that touches exactly these faces, and whether
// there is one.
func (c *Cube) place(faces ...int) (Place, bool) {
	for _, pl := range c.places {
		if len(pl.Slots[0].Stickers) == len(faces) && !slices.ContainsFunc(faces, func(f int) bool { return !c.touches(pl, f) }) {
			return pl, true
		}
	}
	return Place{}, false
}

// mustPlace is place for a place every Cube has, such as a corner's.
func (c *Cube) mustPlace(faces ...int) Place {
	pl, ok := c.place(faces...)
	if !ok {
		var names []string
		for _, f := range faces {
			names = append(names, c.faceNames[f])
		}
		panic(fmt.Sprintf("stage: the %s has no place on %s alone", c.puzzle.ID(), strings.Join(names, " ")))
	}
	return pl
}

// stickerOn returns place pl's Sticker on face f, or -1 if pl doesn't touch
// f. A place holding several Slots gives its first Slot's, which speaks for
// the rest once their Pieces are matched, as Reduction matches them before
// the layer-by-layer Stages.
func (c *Cube) stickerOn(pl Place, f int) int {
	for _, x := range pl.Slots[0].Stickers {
		if c.pieces.FaceOf(x) == f {
			return x
		}
	}
	return -1
}

// touches reports whether place pl touches face f.
func (c *Cube) touches(pl Place, f int) bool { return c.stickerOn(pl, f) >= 0 }

// The layers a Stage works in, by the faces a place touches.

func (c *Cube) inTop(pl Place) bool    { return c.touches(pl, c.faceU) }
func (c *Cube) belowTop(pl Place) bool { return !c.inTop(pl) }
func (c *Cube) inMiddle(pl Place) bool { return !c.touches(pl, c.faceU) && !c.touches(pl, c.faceD) }

// colorOn returns the color of place pl's Sticker on face f, which it
// touches.
func (c *Cube) colorOn(st engine.State, pl Place, f int) color {
	return colorAt(st, c.stickerOn(pl, f))
}

// colorsIn returns the colors of the Pieces in place pl.
func (c *Cube) colorsIn(st engine.State, pl Place) []color {
	var cs []color
	for _, x := range pl.Slots[0].Stickers {
		cs = append(cs, colorAt(st, x))
	}
	return cs
}

// holds reports whether each Slot in place pl holds a Piece with these
// colors, however it is twisted.
func (c *Cube) holds(st engine.State, pl Place, cs ...color) bool {
	for _, s := range pl.Slots {
		if !c.pieces.Holds(st, s, cs...) {
			return false
		}
	}
	return true
}

// where returns the one place that holds the Pieces with these colors. Every
// Stage that asks has them matched in one place, so it panics if none or
// several do.
func (c *Cube) where(st engine.State, cs ...color) Place {
	var at []Place
	for _, pl := range c.places {
		if c.holds(st, pl, cs...) {
			at = append(at, pl)
		}
	}
	if len(at) != 1 {
		panic(fmt.Sprintf("stage: %d places hold the %s, want one", len(at), c.call(cs...)))
	}
	return at[0]
}

// inPlace reports whether the Pieces in place pl are in place in frame fr:
// each of their Stickers has the color fr gives the face it is on.
func (c *Cube) inPlace(st engine.State, fr frame, pl Place) bool {
	for _, s := range pl.Slots {
		if !c.pieces.InPlace(st, s, fr.on) {
			return false
		}
	}
	return true
}

// allInPlace reports whether the Pieces in every place that in picks are in
// place in the frame c's sides read off st.
func (c *Cube) allInPlace(st engine.State, in func(Place) bool) bool {
	fr := c.sides.frame(st)
	for _, pl := range c.places {
		if in(pl) && !c.inPlace(st, fr, pl) {
			return false
		}
	}
	return true
}

// belongsAt reports whether the Pieces with these colors belong in place pl
// in frame fr: fr gives the faces pl touches their colors.
func (c *Cube) belongsAt(fr frame, pl Place, cs ...color) bool {
	return c.pieces.BelongsAt(pl.Slots[0], fr.on, cs...)
}
