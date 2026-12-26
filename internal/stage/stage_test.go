package stage_test

import (
	"slices"
	"testing"

	"github.com/stevemiketa/rubiks-tutor/internal/engine"
	"github.com/stevemiketa/rubiks-tutor/internal/puzzles/cube3x3"
	"github.com/stevemiketa/rubiks-tutor/internal/stage"
)

// The Stage machinery knows no Puzzle; these tests borrow the 3×3's Moves.

var puzzle = cube3x3.Puzzle()

func moves(notation string) []engine.Move { return puzzle.MustParseMoves(notation) }

func never(engine.State) bool  { return false }
func always(engine.State) bool { return true }

// stageMoves returns a Stage's Moves, without their notes.
func stageMoves(st stage.Stage) []engine.Move {
	ms := []engine.Move{}
	for _, m := range st.Moves {
		ms = append(ms, m.Move)
	}
	return ms
}

func TestASolvedPuzzleGetsNoStages(t *testing.T) {
	m := stage.Method{{ID: "only", Finished: never, Solve: func(*stage.Builder) { t.Error("a Stage ran on a solved Puzzle") }}}
	s := m.Solve(puzzle.Solved())
	if !s.Solved || s.Stages != nil {
		t.Errorf("got solved=%v with Stages %+v, want solved with no Stages", s.Solved, s.Stages)
	}
}

func TestStagesRunInOrderFromWhereTheEarlierOnesLeaveThePuzzle(t *testing.T) {
	start := puzzle.Solved().Apply(moves("F")...)
	sexy := stage.Algorithm{Name: "Sexy move", Moves: moves("R U R' U'")}
	var seen []engine.State
	m := stage.Method{
		{
			ID: "first", Name: "First", Goal: "Be finished already.", Pieces: []string{"a"},
			Finished: always,
			Solve:    func(*stage.Builder) { t.Error("the first Stage ran, though it was finished") },
		},
		{
			ID: "second", Name: "Second", Goal: "Turn the top, then do the sexy move.", Pieces: []string{"b", "c"},
			Finished: never,
			Solve: func(b *stage.Builder) {
				seen = append(seen, b.State())
				b.Move(moves("U")[0], "turn the top")
				b.Use(sexy)
				seen = append(seen, b.State())
			},
		},
		{
			// Finished too, but it runs: a Stage is skipped only if every
			// earlier one is finished as well.
			ID: "third", Name: "Third", Goal: "Rotate.",
			Finished: always,
			Solve: func(b *stage.Builder) {
				seen = append(seen, b.State())
				b.Move(moves("y")[0], "rotate")
			},
		},
	}

	s := m.Solve(start)
	if s.Solved || len(s.Stages) != 2 {
		t.Fatalf("got solved=%v with Stages %+v, want the second and third", s.Solved, s.Stages)
	}
	second, third := s.Stages[0], s.Stages[1]

	if second.ID != "second" || second.Name != "Second" || second.Goal != "Turn the top, then do the sexy move." ||
		!slices.Equal(second.Pieces, []string{"b", "c"}) {
		t.Errorf("the second Stage is %+v", second)
	}
	wantMoves := []stage.SolutionMove{
		{Move: moves("U")[0], Note: "turn the top"},
		{Move: moves("R")[0]}, {Move: moves("U")[0]}, {Move: moves("R'")[0]}, {Move: moves("U'")[0]},
	}
	if !slices.Equal(second.Moves, wantMoves) {
		t.Errorf("the second Stage's Moves are %+v, want %+v", second.Moves, wantMoves)
	}
	if len(second.Algorithms) != 1 || second.Algorithms[0].Name != "Sexy move" ||
		!slices.Equal(second.Algorithms[0].Moves, moves("R U R' U'")) || second.Algorithms[0].Start != 1 {
		t.Errorf("the second Stage's Algorithms are %+v, want the sexy move from Move 1", second.Algorithms)
	}

	if third.ID != "third" || !slices.Equal(stageMoves(third), moves("y")) || third.Moves[0].Note != "rotate" {
		t.Errorf("the third Stage is %+v, want y, noted", third)
	}
	if third.Algorithms == nil || len(third.Algorithms) != 0 || third.Pieces == nil || len(third.Pieces) != 0 {
		t.Errorf("the third Stage has Algorithms %#v and Pieces %#v, want both empty, not nil", third.Algorithms, third.Pieces)
	}

	afterSecond := start.Apply(moves("U R U R' U'")...)
	if want := []engine.State{start, afterSecond, afterSecond}; !slices.Equal(seen, want) {
		t.Errorf("the Stages saw the States %v, want %v", seen, want)
	}
}

// solveOne runs a one-Stage Method that does do, from State s, and returns
// the Stage. s must not be solved.
func solveOne(t *testing.T, s engine.State, do func(*stage.Builder)) stage.Stage {
	t.Helper()
	sol := stage.Method{{ID: "only", Finished: never, Solve: do}}.Solve(s)
	if len(sol.Stages) != 1 {
		t.Fatalf("got Stages %+v, want one", sol.Stages)
	}
	return sol.Stages[0]
}

func TestSetUpMakesTheFirstMoveThatGetsReady(t *testing.T) {
	start := puzzle.Solved().Apply(moves("F")...)
	ys := moves("y y' y2")
	after := func(notation string) func(engine.State) bool {
		want := start.Apply(moves(notation)...)
		return func(s engine.State) bool { return s == want }
	}
	for _, tc := range []struct {
		name  string
		ready func(engine.State) bool
		want  []stage.SolutionMove
	}{
		{"already ready", always, nil},
		{"ready after the first", after("y"), []stage.SolutionMove{{Move: ys[0], Note: "set up"}}},
		{"ready after the last", after("y2"), []stage.SolutionMove{{Move: ys[2], Note: "set up"}}},
		{"ready after any of them", func(s engine.State) bool { return s != start }, []stage.SolutionMove{{Move: ys[0], Note: "set up"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st := solveOne(t, start, func(b *stage.Builder) { b.SetUp(ys, tc.ready, "set up") })
			if !slices.Equal(st.Moves, tc.want) {
				t.Errorf("got Moves %+v, want %+v", st.Moves, tc.want)
			}
		})
	}

	t.Run("none gets ready", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Error("SetUp did not panic when no Move got ready")
			}
		}()
		solveOne(t, start, func(b *stage.Builder) { b.SetUp(ys, after("x"), "set up") })
	})
}

func TestCheapestPicksTheItemThatTakesFewestMoves(t *testing.T) {
	start := puzzle.Solved().Apply(moves("F")...)
	// Each item is a Move sequence to append; the trial Builders start where
	// b is.
	do := func(b *stage.Builder, notation string) {
		if b.State() != start.Apply(moves("R")...) {
			t.Errorf("a trial started from %v, want where b is", b.State())
		}
		for _, m := range moves(notation) {
			b.Move(m, "")
		}
	}
	for _, tc := range []struct {
		name  string
		items []string
		want  int
	}{
		{"one", []string{"U"}, 0},
		{"the fewest", []string{"U R", "U R U", "L", "U2 D2"}, 2},
		{"the first of the fewest", []string{"U R", "L D", "B F"}, 0},
		{"none at all", []string{"U", "", "D"}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got int
			st := solveOne(t, start, func(b *stage.Builder) {
				b.Move(moves("R")[0], "first")
				got = stage.Cheapest(b, tc.items, do)
				b.Move(moves("U")[0], "after")
			})
			if got != tc.want {
				t.Errorf("Cheapest(%q) = %d, want %d", tc.items, got, tc.want)
			}
			// The trials leave b as it was.
			want := []stage.SolutionMove{{Move: moves("R")[0], Note: "first"}, {Move: moves("U")[0], Note: "after"}}
			if !slices.Equal(st.Moves, want) || len(st.Algorithms) != 0 {
				t.Errorf("the Stage has Moves %+v and Algorithms %+v, want only %+v", st.Moves, st.Algorithms, want)
			}
		})
	}
}
