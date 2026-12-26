package cube2x2_test

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/stevemiketa/rubiks-tutor/internal/engine"
	"github.com/stevemiketa/rubiks-tutor/internal/puzzles/cube2x2"
	"github.com/stevemiketa/rubiks-tutor/internal/stage"
)

// The Method's three Stages in order, from the spec (#43).
var stageIDs = []string{"white-corners", "yellow-face", "yellow-corners"}

// seeded gives random 2×2 States: a Scramble of Turns, then Moves of every
// kind, so the 2×2 faces any way. Rerun with the same seed for the same
// States.
func seeded(seed uint64, n int) []string {
	p := cube2x2.Puzzle()
	var turns, every []engine.Move
	for _, m := range p.Moves() {
		every = append(every, m)
		if !m.IsRotation() {
			turns = append(turns, m)
		}
	}
	pick := func(r *rand.Rand, from []engine.Move, n int) []engine.Move {
		ms := make([]engine.Move, n)
		for i := range ms {
			ms[i] = from[r.IntN(len(from))]
		}
		return ms
	}
	r := rand.New(rand.NewPCG(seed, 57))
	var inputs []string
	for range n {
		inputs = append(inputs, engine.FormatMoves(slices.Concat(pick(r, turns, 15), pick(r, every, r.IntN(20)))))
	}
	return inputs
}

func TestTheMethodSolvesSeededScrambles(t *testing.T) {
	p := cube2x2.Puzzle()
	for _, moves := range seeded(2026, 500) {
		input := "solving " + moves
		s := p.Solved().Apply(p.MustParseMoves(moves)...)
		sol := cube2x2.Method().Solve(s)
		if sol.Solved != s.IsSolved() {
			t.Fatalf("%s: solved=%v", input, sol.Solved)
		}

		var ids []string
		for _, st := range sol.Stages {
			ids = append(ids, st.ID)
			for _, a := range st.Algorithms {
				if end := a.Start + len(a.Moves); a.Start < 0 || end > len(st.Moves) || !slices.Equal(moveSeq(st.Moves[a.Start:end]), a.Moves) {
					t.Errorf("%s: Stage %s: Algorithm %s is not at Move %d", input, st.ID, a.Name, a.Start)
				}
			}
			s = s.Apply(moveSeq(st.Moves)...)
		}
		if len(ids) > 0 && !slices.Equal(ids, stageIDs[len(stageIDs)-len(ids):]) {
			t.Errorf("%s: got Stages %v, want the last of %v", input, ids, stageIDs)
		}
		if !s.IsSolved() {
			t.Errorf("%s: the Solution's Stages %v leave the 2×2 unsolved: %v", input, ids, s)
		}
	}
}

// methodStage is what the tests know of one Stage of the Method, from the
// spec.
type methodStage struct {
	id string
	// goal reports whether the Stage's goal holds on the 2×2 as it faces.
	goal func(engine.State) bool
	// opened reports whether the Stage's opening Puzzle rotations, if any,
	// have turned the 2×2 the way the Stage wants it.
	opened func(engine.State) bool
	// setup names the Layers and rotations the Stage may turn outside its
	// Algorithms, after its opening rotations.
	setup []string
	// algorithms gives the notation of each Algorithm the Stage may use, by
	// name.
	algorithms map[string]string
}

var method = []methodStage{
	{
		id: "white-corners", goal: whiteLayerOnTop, opened: func(s engine.State) bool { return strings.Contains(face(s, "U"), "W") },
		setup:      []string{"y", "D"},
		algorithms: map[string]string{"Corner trigger": "R' D' R D"},
	},
	{
		id: "yellow-face", goal: yellowFaceOnTop, opened: whiteLayerOnBottom,
		setup:      []string{"U"},
		algorithms: map[string]string{"Sune": "R U R' U R U2 R'"},
	},
	{
		id: "yellow-corners", goal: solvedWhiteDown, opened: whiteLayerOnBottom,
		setup:      []string{"y", "U"},
		algorithms: map[string]string{"A-perm": "R' F R' B2 R F' R' B2 R2"},
	},
}

// The Stage goals, read off the Stickers' colors as the package doc lays
// them out: face*4 + row*2 + col, with faces in the order U R F D L B.

var faces = []string{"U", "R", "F", "D", "L", "B"}

// face returns the color letters of a face's Stickers, row by row.
func face(s engine.State, name string) string {
	return strings.Split(s.String(), " ")[slices.Index(faces, name)]
}

func allOf(letters, color string) bool { return letters == strings.Repeat(color, len(letters)) }

// sideRows reports whether each side face's top row (0) or bottom row (1)
// is one color.
func sideRows(s engine.State, row int) bool {
	for _, f := range []string{"R", "F", "L", "B"} {
		if l := face(s, f); l[row*2] != l[row*2+1] {
			return false
		}
	}
	return true
}

// whiteLayerOnTop reports whether the top is white, with the four corners
// round it matching beside each other.
func whiteLayerOnTop(s engine.State) bool { return allOf(face(s, "U"), "W") && sideRows(s, 0) }

// whiteLayerOnBottom is whiteLayerOnTop for the bottom.
func whiteLayerOnBottom(s engine.State) bool { return allOf(face(s, "D"), "W") && sideRows(s, 1) }

func yellowFaceOnTop(s engine.State) bool { return whiteLayerOnBottom(s) && allOf(face(s, "U"), "Y") }

func solvedWhiteDown(s engine.State) bool { return whiteLayerOnBottom(s) && s.IsSolved() }

// finishedAnywhere reports whether a Stage's goal holds on the 2×2 turned one
// of the ways that bring a face to the top.
func finishedAnywhere(st methodStage, s engine.State) bool {
	for _, turn := range []string{"", "x", "x'", "x2", "z", "z'"} {
		if st.goal(s.Apply(cube2x2.Puzzle().MustParseMoves(turn)...)) {
			return true
		}
	}
	return false
}

func TestEachStageMeetsItsGoalWithItsOwnAlgorithmsAndNotes(t *testing.T) {
	p := cube2x2.Puzzle()
	seen := map[string]bool{}
	for _, moves := range seeded(43, 500) {
		input := "solving " + moves
		s := p.Solved().Apply(p.MustParseMoves(moves)...)
		for _, st := range cube2x2.Method().Solve(s).Stages {
			i := slices.IndexFunc(method, func(m methodStage) bool { return m.id == st.ID })
			if i < 0 {
				t.Fatalf("%s: unknown Stage %q", input, st.ID)
			}
			want := method[i]

			inAlgorithm := make([]bool, len(st.Moves))
			for _, a := range st.Algorithms {
				if want.algorithms[a.Name] != engine.FormatMoves(a.Moves) {
					t.Errorf("%s: Stage %s uses Algorithm %q %q, which isn't one of its own", input, st.ID, a.Name, engine.FormatMoves(a.Moves))
				}
				seen[a.Name] = true
				for j := range a.Moves {
					inAlgorithm[a.Start+j] = true
				}
			}

			opened, j := s, 0
			for ; j < len(st.Moves) && st.Moves[j].Move.IsRotation() && !inAlgorithm[j]; j++ {
				opened = opened.Apply(st.Moves[j].Move)
			}
			if !want.opened(opened) {
				t.Errorf("%s: Stage %s: its opening rotations in %v don't turn the 2×2 the way it wants: %v", input, st.ID, moveSeq(st.Moves), opened)
			}
			// A Stage that earlier ones happen to finish does nothing, apart
			// from the rotation that turns the 2×2 the way it wants.
			if finishedAnywhere(want, s) && len(st.Moves) > j {
				t.Errorf("%s: Stage %s is finished at its start, yet has the Moves %v", input, st.ID, moveSeq(st.Moves))
			}
			for ; j < len(st.Moves); j++ {
				m := st.Moves[j].Move
				if !inAlgorithm[j] && !slices.Contains(want.setup, m.Layer()+m.Rotation()) {
					t.Errorf("%s: Stage %s: Move %d (%v) is outside its Algorithms and isn't one of its setup Moves", input, st.ID, j, m)
				}
			}
			for j, m := range st.Moves {
				if (m.Note == "") != inAlgorithm[j] {
					t.Errorf("%s: Stage %s: Move %d (%v) has note %q; want a note on each Move outside an Algorithm, and only there", input, st.ID, j, m.Move, m.Note)
				}
			}

			s = s.Apply(moveSeq(st.Moves)...)
			if !want.goal(s) {
				t.Errorf("%s: the goal of Stage %s does not hold at its end: %v", input, st.ID, s)
			}
		}
	}
	for _, name := range []string{"Corner trigger", "Sune", "A-perm"} {
		if !seen[name] {
			t.Errorf("no Solution used the %s", name)
		}
	}
}

func TestTheMethodSkipsOnlyTheStagesAlreadyFinished(t *testing.T) {
	p := cube2x2.Puzzle()
	for _, moves := range seeded(56, 300) {
		start := p.Solved().Apply(p.MustParseMoves(moves)...)
		sol := cube2x2.Method().Solve(start)

		// Playing the first k Stages, then solving again, skips exactly the
		// Stages finished by then: those k, and any later ones they happen
		// to finish too.
		s := start
		for k, st := range sol.Stages {
			s = s.Apply(moveSeq(st.Moves)...)
			var want []string
			for _, later := range sol.Stages[k+1:] {
				i := slices.IndexFunc(method, func(m methodStage) bool { return m.id == later.ID })
				if len(want) > 0 || !finishedAnywhere(method[i], s) {
					want = append(want, later.ID)
				}
			}
			var got []string
			for _, st := range cube2x2.Method().Solve(s).Stages {
				got = append(got, st.ID)
			}
			if !slices.Equal(got, want) {
				t.Errorf("solving %s after playing %d Stage(s): got Stages %v, want %v", moves, k+1, got, want)
			}
		}
	}
}

func moveSeq(ms []stage.SolutionMove) []engine.Move {
	seq := make([]engine.Move, len(ms))
	for i, m := range ms {
		seq[i] = m.Move
	}
	return seq
}
