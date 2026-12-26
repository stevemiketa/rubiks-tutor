// Package enginetest checks a Puzzle defined on the shared engine (ADR
// 0005). Every Puzzle's module runs Run, which checks what holds for any
// Puzzle, and RunCases on its shared case files, which give known states for
// known sequences.
package enginetest

import (
	"testing"

	"github.com/stevemiketa/rubiks-tutor/internal/engine"
)

// Run checks what holds for every Puzzle: each Move undoes its inverse and
// comes back round after a full turn, Turns unsolve the solved Puzzle and
// Puzzle rotations don't, every Move relabels through every rotation, and
// Moves and states print and parse back.
func Run(t *testing.T, p *engine.Puzzle) {
	t.Helper()
	moves := p.Moves()
	if len(moves) == 0 {
		t.Fatal("the Puzzle has no Moves")
	}
	solved := p.Solved()
	if !solved.IsSolved() {
		t.Fatalf("the solved Puzzle is not solved: %s", solved)
	}
	// mixed is the solved Puzzle after every Turn once, so that most Moves
	// change it visibly.
	var turns []engine.Move
	for _, m := range moves {
		if !m.IsRotation() {
			turns = append(turns, m)
		}
	}
	mixed := solved.Apply(turns...)

	t.Run("each Move's inverse undoes it", func(t *testing.T) {
		for _, m := range moves {
			if got := mixed.Apply(m, m.Inverse()); got != mixed {
				t.Errorf("%v then %v:\n got  %s\n want %s", m, m.Inverse(), got, mixed)
			}
			if m.Inverse().Inverse() != m {
				t.Errorf("the inverse of %v's inverse %v is %v", m, m.Inverse(), m.Inverse().Inverse())
			}
		}
	})

	t.Run("each Move comes back round after a full turn", func(t *testing.T) {
		for _, m := range moves {
			n := 360 / gcd(m.Angle(), 360)
			s := mixed
			for i := 1; i < n; i++ {
				if s = s.Apply(m); s == mixed {
					t.Errorf("%v made %d times changes nothing; want %d times", m, i, n)
				}
			}
			if s = s.Apply(m); s != mixed {
				t.Errorf("%v made %d times:\n got  %s\n want %s", m, n, s, mixed)
			}
		}
	})

	t.Run("a Turn unsolves the solved Puzzle and a Puzzle rotation does not", func(t *testing.T) {
		for _, m := range moves {
			if got := solved.Apply(m).IsSolved(); got != m.IsRotation() {
				t.Errorf("IsSolved() = %v after %v from solved; want %v", got, m, m.IsRotation())
			}
		}
	})

	t.Run("every Move relabels through every Puzzle rotation", func(t *testing.T) {
		for _, r := range moves {
			if !r.IsRotation() {
				continue
			}
			for _, m := range moves {
				relabeled := m.Relabel(r)
				if before, after := mixed.Apply(m, r), mixed.Apply(r, relabeled); before != after {
					t.Errorf("%v then %v differs from %v then %v", m, r, r, relabeled)
				}
			}
		}
	})

	t.Run("Moves print and parse back", func(t *testing.T) {
		notation := engine.FormatMoves(moves)
		parsed, err := p.ParseMoves(notation)
		if err != nil {
			t.Fatalf("ParseMoves(%q): %v", notation, err)
		}
		if len(parsed) != len(moves) {
			t.Fatalf("ParseMoves(%q) gave %d Moves; want %d", notation, len(parsed), len(moves))
		}
		for i, m := range moves {
			if parsed[i] != m {
				t.Errorf("%v printed and parsed back as %v", m, parsed[i])
			}
		}
	})

	t.Run("states print and parse back", func(t *testing.T) {
		for _, s := range []engine.State{solved, mixed} {
			parsed, err := p.ParseState(s.String())
			if err != nil {
				t.Fatalf("ParseState(%q): %v", s, err)
			}
			if parsed != s {
				t.Errorf("%s parsed back as %s", s, parsed)
			}
		}
	})
}

// gcd returns the greatest common divisor of |a| and b.
func gcd(a, b int) int {
	if a < 0 {
		a = -a
	}
	for b != 0 {
		a, b = b, a%b
	}
	return a
}
