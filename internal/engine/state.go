package engine

import (
	"fmt"
	"slices"
	"strings"
)

// State is a Puzzle's state: the color of each of its Stickers as currently
// seen. States are values: Apply returns a new one, and == compares them. The
// zero State belongs to no Puzzle.
type State struct {
	puzzle *Puzzle
	colors string // colors[s] is the index in Definition.Colors of Sticker s's color
}

// Apply returns the State after the Moves, in order. It panics if a Move
// belongs to another Puzzle.
func (s State) Apply(moves ...Move) State {
	if len(moves) == 0 {
		return s
	}
	current, next := []byte(s.colors), make([]byte, len(s.colors))
	for _, m := range moves {
		if m.m == nil || m.m.puzzle != s.puzzle {
			panic("engine: applying a Move of another Puzzle")
		}
		for from, to := range m.m.perm {
			next[to] = current[from]
		}
		current, next = next, current
	}
	return State{s.puzzle, string(current)}
}

// String prints the State as one group of color letters per face, in face
// order, separated by single spaces. Each group lists the face's Stickers in
// index order.
func (s State) String() string {
	var b strings.Builder
	for i := range len(s.colors) {
		if i > 0 && s.puzzle.faceOf[i] != s.puzzle.faceOf[i-1] {
			b.WriteByte(' ')
		}
		b.WriteString(s.puzzle.def.Colors[s.colors[i]].Letter)
	}
	return b.String()
}

// StateOf returns the State in which each Sticker s has color colors[s], an
// index into the Definition's Colors. It fails unless there is one known
// color per Sticker.
func (p *Puzzle) StateOf(colors []int) (State, error) {
	if len(colors) != len(p.def.Stickers) {
		return State{}, fmt.Errorf("engine: %d colors for %d Stickers", len(colors), len(p.def.Stickers))
	}
	b := make([]byte, len(colors))
	for s, c := range colors {
		if c < 0 || c >= len(p.def.Colors) {
			return State{}, fmt.Errorf("engine: Sticker %d has unknown color %d", s, c)
		}
		b[s] = byte(c)
	}
	return State{p, string(b)}, nil
}

// Color returns the color of Sticker s, as an index into the Definition's
// Colors.
func (s State) Color(sticker int) int { return int(s.colors[sticker]) }

// IsSolved reports whether every face is a single color, whichever color
// that is, so a Puzzle rotation never unsolves a Puzzle.
func (s State) IsSolved() bool {
	for st := range len(s.colors) {
		if s.colors[st] != s.colors[s.puzzle.firstOn[s.puzzle.faceOf[st]]] {
			return false
		}
	}
	return true
}

// ParseState parses a state in the format State.String prints. It checks the
// format, not whether Moves can reach the state.
func (p *Puzzle) ParseState(state string) (State, error) {
	groups := strings.Split(state, " ")
	if len(groups) != len(p.def.Faces) {
		return State{}, fmt.Errorf("engine: state %q: want %d space-separated faces", state, len(p.def.Faces))
	}
	colors := make([]byte, 0, len(p.def.Stickers))
	for f, group := range groups {
		if want := p.stickersOn[f]; len(group) != want {
			return State{}, fmt.Errorf("engine: state %q: face %s has %d Stickers, want %d", state, p.def.Faces[f].Name, len(group), want)
		}
		for i := range len(group) {
			c := slices.IndexFunc(p.def.Colors, func(c Color) bool { return c.Letter == group[i:i+1] })
			if c < 0 {
				return State{}, fmt.Errorf("engine: state %q: %q is not a color letter", state, group[i])
			}
			colors = append(colors, byte(c))
		}
	}
	return State{p, string(colors)}, nil
}
