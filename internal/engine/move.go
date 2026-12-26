package engine

import (
	"fmt"
	"slices"
	"strings"
)

// move is one of a Puzzle's Moves, with its reordering worked out.
type move struct {
	puzzle  *Puzzle
	index   int // its index in Puzzle.Moves
	def     MoveDef
	perm    []int // the Sticker at index s moves to perm[s]
	inverse *move

	// For a Puzzle rotation, relabeled[i] is Puzzle.Moves()[i] relabeled
	// through it.
	relabeled []*move
}

// Move is one of a Puzzle's Moves: a single Turn or Puzzle rotation. Moves
// compare with ==. The zero Move is invalid.
type Move struct{ m *move }

// String returns the Move's name in its Puzzle's notation, such as "R'".
func (m Move) String() string { return m.m.def.Name }

// Inverse returns the Move that undoes m: the same Layer or Puzzle rotation
// turned back by the same angle, such as R' for R, and R2 for R2.
func (m Move) Inverse() Move { return Move{m.m.inverse} }

// IsRotation reports whether m is a Puzzle rotation rather than a Turn.
func (m Move) IsRotation() bool { return m.m.def.Rotation != "" }

// Layer returns the name of the Layer a Turn turns, or "" for a Puzzle
// rotation.
func (m Move) Layer() string { return m.m.def.Layer }

// Rotation returns the name of the Puzzle rotation m makes, or "" for a
// Turn.
func (m Move) Rotation() string { return m.m.def.Rotation }

// Angle returns how far m turns, in degrees clockwise as seen from the tip
// of its axis.
func (m Move) Angle() int { return m.m.def.Angle }

// Perm returns how m reorders the Stickers: the Sticker at index i moves to
// index Perm()[i].
func (m Move) Perm() []int { return slices.Clone(m.m.perm) }

// Relabel returns the Move that does physically what m did, once the Puzzle
// rotation rotation has been made: applying m then rotation gives the same
// State as applying rotation then m.Relabel(rotation). On the 3×3, for
// example, F relabeled through y is L, because y brings the front Layer to
// the left. It panics if rotation is not a Puzzle rotation of m's Puzzle.
func (m Move) Relabel(rotation Move) Move {
	if rotation.m.puzzle != m.m.puzzle || !rotation.IsRotation() {
		panic(fmt.Sprintf("engine: relabeling through %v, which is not a Puzzle rotation of this Puzzle", rotation))
	}
	return Move{rotation.m.relabeled[m.m.index]}
}

// Invert returns the sequence that undoes moves: each Move inverted, in
// reverse order.
func Invert(moves []Move) []Move {
	inverse := make([]Move, len(moves))
	for i, m := range moves {
		inverse[len(moves)-1-i] = m.Inverse()
	}
	return inverse
}

// ParseError reports the first invalid token in a Move sequence.
type ParseError struct {
	Token  string // the invalid token's text
	Offset int    // the 0-based character offset where the token starts
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("invalid Move %q at offset %d", e.Token, e.Offset)
}

// isSpace reports whether c separates Move tokens. Only ASCII whitespace
// does, so the TypeScript engine splits a string at the same places.
func isSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r'
}

// ParseMove parses one Move token, such as R' on the 3×3.
func (p *Puzzle) ParseMove(token string) (Move, error) {
	m, ok := p.byName[token]
	if !ok {
		return Move{}, &ParseError{Token: token}
	}
	return Move{m}, nil
}

// ParseMoves parses a whitespace-separated sequence of the Puzzle's Move
// names. An empty or all-whitespace string is an empty sequence. A token that
// is not one of the names is rejected with a *ParseError for the first one.
func (p *Puzzle) ParseMoves(notation string) ([]Move, error) {
	moves := []Move{}
	for i := 0; i < len(notation); {
		if isSpace(notation[i]) {
			i++
			continue
		}
		start := i
		for i < len(notation) && !isSpace(notation[i]) {
			i++
		}
		m, ok := p.byName[notation[start:i]]
		if !ok {
			// Every byte before start is ASCII (Move names and separators
			// are), so the byte offset is also the character offset.
			return nil, &ParseError{Token: notation[start:i], Offset: start}
		}
		moves = append(moves, Move{m})
	}
	return moves, nil
}

// MustParseMoves is ParseMoves for notation known to be valid, such as an
// Algorithm written in the source. It panics on invalid notation.
func (p *Puzzle) MustParseMoves(notation string) []Move {
	moves, err := p.ParseMoves(notation)
	if err != nil {
		panic(err)
	}
	return moves
}

// FormatMoves prints a Move sequence in its Puzzle's notation, separated by
// single spaces.
func FormatMoves(moves []Move) string {
	parts := make([]string, len(moves))
	for i, m := range moves {
		parts[i] = m.String()
	}
	return strings.Join(parts, " ")
}
