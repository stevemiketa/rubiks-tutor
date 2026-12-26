package engine

import (
	"fmt"
	"slices"
)

// Puzzle is a checked Definition, with every Move's reordering of the
// Stickers worked out. Make one with New; it never changes afterward.
type Puzzle struct {
	def        Definition
	faceOf     []int // faceOf[s] is the index of Sticker s's face
	firstOn    []int // firstOn[f] is the first Sticker on face f
	stickersOn []int // stickersOn[f] is how many Stickers face f has
	solved     string
	moves      []*move
	byName     map[string]*move
}

// New checks a Definition and works out how each Move reorders the Stickers:
// it turns each moving Sticker's position and normal about the axis by the
// angle, and finds the Sticker that was there. Besides the Definition's own
// consistency, it checks that each Turn keeps its Layer's Pieces in the
// Layer, that no two Moves reorder the Stickers alike, that every Move has
// one that undoes it, and that every Move made after a Puzzle rotation does
// what one of the Moves did before it, so Relabel always has an answer.
func New(def Definition) (*Puzzle, error) {
	def = clone(def)
	if err := check(def); err != nil {
		return nil, err
	}
	p := &Puzzle{def: def, byName: map[string]*move{}}

	solved := make([]byte, len(def.Stickers))
	p.faceOf = make([]int, len(def.Stickers))
	p.firstOn = make([]int, len(def.Faces))
	p.stickersOn = make([]int, len(def.Faces))
	for s, st := range def.Stickers {
		f := indexOfFace(def.Faces, st.Face)
		p.faceOf[s] = f
		if p.stickersOn[f] == 0 {
			p.firstOn[f] = s
		}
		p.stickersOn[f]++
		solved[s] = byte(indexOfColor(def.Colors, def.Faces[f].Color))
	}
	p.solved = string(solved)

	pieceOf := make([]int, len(def.Stickers))
	for i, piece := range def.Pieces {
		for _, s := range piece.Stickers {
			pieceOf[s] = i
		}
	}
	for i, md := range def.Moves {
		var axis Vec
		inLayer := func(int) bool { return true }
		if md.Layer != "" {
			l := def.Layers[indexOfLayer(def.Layers, md.Layer)]
			axis = l.Axis
			inLayer = func(s int) bool { return slices.Contains(l.Pieces, pieceOf[s]) }
		} else {
			axis = def.Rotations[indexOfRotation(def.Rotations, md.Rotation)].Axis
		}
		perm, err := reordering(def.Stickers, axis, md.Angle, inLayer)
		if err != nil {
			return nil, fmt.Errorf("engine: Move %q: %w", md.Name, err)
		}
		for _, other := range p.moves {
			if slices.Equal(other.perm, perm) {
				return nil, fmt.Errorf("engine: Moves %q and %q reorder the Stickers alike", other.def.Name, md.Name)
			}
		}
		m := &move{puzzle: p, index: i, def: md, perm: perm}
		p.moves = append(p.moves, m)
		p.byName[md.Name] = m
	}

	for _, m := range p.moves {
		i := slices.IndexFunc(p.moves, func(n *move) bool {
			return n.def.Layer == m.def.Layer && n.def.Rotation == m.def.Rotation && sameAngle(n.def.Angle, -m.def.Angle)
		})
		if i < 0 {
			return nil, fmt.Errorf("engine: no Move undoes %q", m.def.Name)
		}
		m.inverse = p.moves[i]
	}

	for _, r := range p.moves {
		if r.def.Rotation == "" {
			continue
		}
		r.relabeled = make([]*move, len(p.moves))
		for i, m := range p.moves {
			// Undo r, make m, then make r again.
			want := make([]int, len(m.perm))
			for s := range want {
				want[s] = r.perm[m.perm[r.inverse.perm[s]]]
			}
			j := slices.IndexFunc(p.moves, func(n *move) bool { return slices.Equal(n.perm, want) })
			if j < 0 {
				return nil, fmt.Errorf("engine: no Move does what %q does once the Puzzle is rotated by %q", m.def.Name, r.def.Name)
			}
			r.relabeled[i] = p.moves[j]
		}
	}
	return p, nil
}

// reordering works out where each Sticker goes when the Stickers for which
// inLayer is true turn about axis by degrees: perm[s] is where Sticker s
// goes. Each must land where another of them was.
func reordering(stickers []Sticker, axis Vec, degrees int, inLayer func(s int) bool) ([]int, error) {
	perm := make([]int, len(stickers))
	for s, st := range stickers {
		if !inLayer(s) {
			perm[s] = s
			continue
		}
		turned := Sticker{Position: rotate(st.Position, axis, degrees), Normal: rotate(st.Normal, axis, degrees)}
		to := slices.IndexFunc(stickers, func(d Sticker) bool { return sameStickerPlace(d, turned) })
		if to < 0 {
			return nil, fmt.Errorf("Sticker %d turns to %v facing %v, where there is no Sticker", s, turned.Position, turned.Normal)
		}
		if !inLayer(to) {
			return nil, fmt.Errorf("Sticker %d turns to where Sticker %d is, which does not turn with it", s, to)
		}
		perm[s] = to
	}
	return perm, nil
}

// clone copies def deeply, so the Puzzle doesn't change if the caller
// changes def afterward.
func clone(def Definition) Definition {
	def.Colors = slices.Clone(def.Colors)
	def.Faces = slices.Clone(def.Faces)
	def.Stickers = slices.Clone(def.Stickers)
	def.Pieces = slices.Clone(def.Pieces)
	for i := range def.Pieces {
		def.Pieces[i].Stickers = slices.Clone(def.Pieces[i].Stickers)
	}
	def.Layers = slices.Clone(def.Layers)
	for i := range def.Layers {
		def.Layers[i].Angles = slices.Clone(def.Layers[i].Angles)
		def.Layers[i].Pieces = slices.Clone(def.Layers[i].Pieces)
	}
	def.Rotations = slices.Clone(def.Rotations)
	for i := range def.Rotations {
		def.Rotations[i].Angles = slices.Clone(def.Rotations[i].Angles)
	}
	def.Moves = slices.Clone(def.Moves)
	return def
}

// Definition returns a copy of the Definition the Puzzle was made from.
func (p *Puzzle) Definition() Definition { return clone(p.def) }

// ID returns the Puzzle's id, as its Definition gives it.
func (p *Puzzle) ID() string { return p.def.ID }

// Solved returns the solved Puzzle: each Sticker the color of its face.
func (p *Puzzle) Solved() State { return State{p, p.solved} }

// Moves returns every Move, in the order the Definition lists them.
func (p *Puzzle) Moves() []Move {
	moves := make([]Move, len(p.moves))
	for i, m := range p.moves {
		moves[i] = Move{m}
	}
	return moves
}
