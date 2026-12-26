package cube

import (
	"fmt"
	"strings"

	"github.com/stevemiketa/rubiks-tutor/internal/engine"
	"github.com/stevemiketa/rubiks-tutor/internal/puzzles/cube3x3"
)

// The 3×3's Stickers, Pieces and Moves come from its definition in
// internal/puzzles/cube3x3, on the shared engine (ADR 0005). This file
// translates between this package's types and the engine's: a Cube's Colors
// and Stickers are the definition's color and Sticker indexes, and each Move
// is the engine Move of the same name.

var puzzle = cube3x3.Puzzle()

// init checks that this package's Face and Color constants are the
// definition's faces and colors, in the same order.
func init() {
	def := puzzle.Definition()
	var faces, colors strings.Builder
	for _, f := range def.Faces {
		faces.WriteString(f.Name)
	}
	for i, c := range def.Colors {
		colors.WriteString(c.Letter)
		if c.Name != Color(i).String() {
			panic(fmt.Sprintf("cube: the 3×3's color %d is %s, not %s", i, c.Name, Color(i)))
		}
	}
	if faces.String() != faceLetters || colors.String() != colorLetters || len(def.Stickers) != len(Cube{}) {
		panic("cube: the 3×3's definition does not match this package's faces, colors and Stickers")
	}
}

// toState returns c as an engine State.
func toState(c Cube) engine.State {
	colors := make([]int, len(c))
	for s, color := range c {
		colors[s] = int(color)
	}
	state, err := puzzle.StateOf(colors)
	if err != nil {
		panic(err)
	}
	return state
}

// fromState returns an engine State of the 3×3 as a Cube.
func fromState(state engine.State) Cube {
	var c Cube
	for s := range c {
		c[s] = Color(state.Color(s))
	}
	return c
}

var amounts = [3]Amount{Clockwise, Counterclockwise, Half}

// moveIndex returns m's index in allMoves. It panics on an invalid Move.
func moveIndex(m Move) int {
	li := strings.IndexByte(letters, byte(m.Letter))
	for ai, a := range amounts {
		if li >= 0 && a == m.Amount {
			return li*3 + ai
		}
	}
	panic(fmt.Sprintf("cube: invalid Move %+v", m))
}

// allMoves lists every Move, in moveIndex order.
var allMoves = func() []Move {
	var ms []Move
	for i := range len(letters) {
		for _, a := range amounts {
			ms = append(ms, Move{Letter(letters[i]), a})
		}
	}
	return ms
}()

// engineMoves[moveIndex(m)] is m on the engine, and fromEngine undoes it.
var engineMoves, fromEngine = func() ([]engine.Move, map[engine.Move]Move) {
	to := make([]engine.Move, len(allMoves))
	from := map[engine.Move]Move{}
	for i, m := range allMoves {
		em, err := puzzle.ParseMove(m.String())
		if err != nil {
			panic(fmt.Sprintf("cube: the 3×3 has no Move %v", m))
		}
		to[i], from[em] = em, m
	}
	if len(from) != len(puzzle.Moves()) {
		panic("cube: the 3×3 has Moves this package doesn't know")
	}
	return to, from
}()

func toEngine(m Move) engine.Move { return engineMoves[moveIndex(m)] }

func toEngineMoves(moves []Move) []engine.Move {
	ems := make([]engine.Move, len(moves))
	for i, m := range moves {
		ems[i] = toEngine(m)
	}
	return ems
}

func fromEngineMoves(ems []engine.Move) []Move {
	moves := make([]Move, len(ems))
	for i, em := range ems {
		moves[i] = fromEngine[em]
	}
	return moves
}

// perm says where each Sticker goes: the Sticker at index i moves to perm[i].
type perm [54]Sticker

func permute[T any](state [54]T, p perm) [54]T {
	var next [54]T
	for i, to := range p {
		next[to] = state[i]
	}
	return next
}

// isCornerSticker reports whether Sticker s is one of the 24 corner Stickers:
// the four positions 0, 2, 6 and 8 on each face. The other 30 Stickers are
// Phantom Stickers (edges and centers), which a 2x2 Pocket Cube leaves frozen.
func isCornerSticker(s Sticker) bool {
	switch int(s) % 9 {
	case 0, 2, 6, 8:
		return true
	default:
		return false
	}
}

// cornerMovePerms is each Move's reordering restricted to the corner
// Stickers: it permutes the 24 corner Stickers exactly as the full 3x3 does
// and is the identity on every Phantom Sticker. Applying any sequence of these
// leaves all 30 Phantom Stickers where they started, so a solved 2x2 keeps its
// edges and centers solved (ADR 0005).
var cornerMovePerms = func() []perm {
	perms := make([]perm, len(allMoves))
	for i, em := range engineMoves {
		full := em.Perm()
		for s := range Sticker(54) {
			if isCornerSticker(s) {
				perms[i][s] = Sticker(full[s])
			} else {
				perms[i][s] = s
			}
		}
	}
	return perms
}()

func cornerMovePerm(m Move) perm { return cornerMovePerms[moveIndex(m)] }
