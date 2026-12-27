package cube4x4_test

import (
	"math/rand/v2"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stevemiketa/rubiks-tutor/internal/engine"
	"github.com/stevemiketa/rubiks-tutor/internal/puzzles/cube4x4"
	"github.com/stevemiketa/rubiks-tutor/internal/puzzles/cube4x4/cube4x4test"
	"github.com/stevemiketa/rubiks-tutor/internal/stage"
)

// The Method's 14 Stages in order, from the spec (#67).
var stageIDs = []string{
	"white-center-block", "yellow-center-block", "side-center-blocks", "edge-pairs", "last-two-edge-pairs",
	"white-cross", "white-corners", "middle-edges", "edge-flip-parity",
	"yellow-cross", "yellow-face", "yellow-corners", "edge-swap-parity", "yellow-edges",
}

// method is what the tests know of each of those Stages: its goal, its
// setup Moves and its Algorithms, which internal/server's tests check too.
var method = cube4x4test.Method

// solveTimeLimit is the 95th-percentile time a 4×4's Solve must stay under.
const solveTimeLimit = 250 * time.Millisecond

func TestTheMethodSolvesSeededScrambles(t *testing.T) {
	p := cube4x4.Puzzle()
	for _, moves := range seeded(2026, 500) {
		input := "solving " + moves
		s := p.Solved().Apply(p.MustParseMoves(moves)...)
		sol := cube4x4.Method().Solve(s)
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
			t.Errorf("%s: the Solution's Stages %v leave the 4×4 unsolved: %v", input, ids, s)
		}
	}
}

func TestTheMethodSolvesRandomStatesFromAllItsMoves(t *testing.T) {
	// As the registry's test of every Puzzle does: 30 Moves drawn from all
	// 90, so the Center blocks start anywhere and the 4×4 faces any way.
	p := cube4x4.Puzzle()
	moves := p.Moves()
	r := rand.New(rand.NewPCG(2026, 56))
	for range 100 {
		seq := make([]engine.Move, 30)
		for i := range seq {
			seq[i] = moves[r.IntN(len(moves))]
		}
		s := p.Solved().Apply(seq...)
		for _, st := range cube4x4.Method().Solve(s).Stages {
			s = s.Apply(moveSeq(st.Moves)...)
		}
		if !s.IsSolved() {
			t.Errorf("solving %s: the Solution leaves the 4×4 unsolved: %v", engine.FormatMoves(seq), s)
		}
	}
}

func TestA4x4SolveTakesUnder250msAtThe95thPercentile(t *testing.T) {
	p := cube4x4.Puzzle()
	var times []time.Duration
	// The seeded cases TestTheMethodSolvesSeededScrambles solves.
	for _, moves := range seeded(2026, 500) {
		s := p.Solved().Apply(p.MustParseMoves(moves)...)
		start := time.Now()
		cube4x4.Method().Solve(s)
		times = append(times, time.Since(start))
	}
	slices.Sort(times)
	p95 := times[len(times)*95/100]
	t.Logf("%d solves: median %v, 95th percentile %v, slowest %v", len(times), times[len(times)/2], p95, times[len(times)-1])
	if p95 >= solveTimeLimit {
		t.Errorf("Solve took %v at the 95th percentile, want under %v", p95, solveTimeLimit)
	}
}

func TestTheSameStateAlwaysGetsTheSameSolution(t *testing.T) {
	p := cube4x4.Puzzle()
	for _, moves := range seeded(58, 50) {
		s := p.Solved().Apply(p.MustParseMoves(moves)...)
		if first, again := cube4x4.Method().Solve(s), cube4x4.Method().Solve(s); !reflect.DeepEqual(first, again) {
			t.Errorf("solving %s twice gave different Solutions", moves)
		}
	}
}

func TestTheMethodSkipsOnlyTheStagesAlreadyFinished(t *testing.T) {
	p := cube4x4.Puzzle()
	for _, moves := range seeded(56, 300) {
		start := p.Solved().Apply(p.MustParseMoves(moves)...)
		sol := cube4x4.Method().Solve(start)

		// Playing the first k Stages, then solving again, skips exactly the
		// Stages finished by then: those k, and any later ones they happen
		// to finish too.
		s := start
		for k, st := range sol.Stages {
			s = s.Apply(moveSeq(st.Moves)...)
			var want []string
			for _, later := range sol.Stages[k+1:] {
				if len(want) > 0 || !cube4x4test.FinishedAnywhere(method[cube4x4test.StageIndex(later.ID)], s) {
					want = append(want, later.ID)
				}
			}
			var got []string
			for _, st := range cube4x4.Method().Solve(s).Stages {
				got = append(got, st.ID)
			}
			if !slices.Equal(got, want) {
				t.Errorf("solving %s after playing %d Stage(s): got Stages %v, want %v", moves, k+1, got, want)
			}
		}
	}
}

// seeded gives random 4×4 States: a Scramble of 40 Turns of R L U D F B Rw
// Uw Fw, as the spec's Scrambles are, then Moves of every kind, Inner slabs
// and Puzzle rotations included, so the 4×4 faces any way. Rerun with the
// same seed for the same States.
func seeded(seed uint64, n int) []string {
	p := cube4x4.Puzzle()
	var scrambleTurns, every []engine.Move
	for _, m := range p.Moves() {
		every = append(every, m)
		if slices.Contains([]string{"R", "L", "U", "D", "F", "B", "Rw", "Uw", "Fw"}, m.Layer()) {
			scrambleTurns = append(scrambleTurns, m)
		}
	}
	pick := func(r *rand.Rand, from []engine.Move, n int) []engine.Move {
		ms := make([]engine.Move, n)
		for i := range ms {
			ms[i] = from[r.IntN(len(from))]
		}
		return ms
	}
	r := rand.New(rand.NewPCG(seed, 73))
	var inputs []string
	for range n {
		inputs = append(inputs, engine.FormatMoves(slices.Concat(pick(r, scrambleTurns, 40), pick(r, every, r.IntN(20)))))
	}
	return inputs
}

func TestEachStageMeetsItsGoalWithItsOwnAlgorithmsAndNotes(t *testing.T) {
	p := cube4x4.Puzzle()
	seen := map[string]bool{}
	for _, moves := range seeded(67, 500) {
		input := "solving " + moves
		s := p.Solved().Apply(p.MustParseMoves(moves)...)
		stages := cube4x4.Method().Solve(s).Stages
		var ids, wantIDs []string
		for _, st := range stages {
			ids = append(ids, st.ID)
		}
		for _, st := range method[len(method)-min(len(ids), len(method)):] {
			wantIDs = append(wantIDs, st.ID)
		}
		if !slices.Equal(ids, wantIDs) {
			t.Fatalf("%s: got Stages %v, want the last %d of the Method's", input, ids, len(ids))
		}
		for _, st := range stages {
			i := cube4x4test.StageIndex(st.ID)
			if i < 0 {
				t.Fatalf("%s: unknown Stage %q", input, st.ID)
			}
			want := method[i]

			inAlgorithm := make([]bool, len(st.Moves))
			for _, a := range st.Algorithms {
				if want.Algorithms[a.Name] != engine.FormatMoves(a.Moves) {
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
			if !want.Opened(opened) {
				t.Errorf("%s: Stage %s: its opening rotations in %v don't turn the 4×4 the way it wants: %v", input, st.ID, moveSeq(st.Moves), opened)
			}
			// A Stage that earlier ones happen to finish does nothing, apart
			// from the rotation that turns the 4×4 the way it wants.
			if cube4x4test.FinishedAnywhere(want, s) && len(st.Moves) > j {
				t.Errorf("%s: Stage %s is finished at its start, yet has the Moves %v", input, st.ID, moveSeq(st.Moves))
			}
			for ; j < len(st.Moves); j++ {
				m := st.Moves[j].Move
				if !inAlgorithm[j] && !slices.Contains(want.Setup, m.Layer()+m.Rotation()) {
					t.Errorf("%s: Stage %s: Move %d (%v) is outside its Algorithms and isn't one of its setup Moves", input, st.ID, j, m)
				}
			}
			for j, m := range st.Moves {
				if (m.Note == "") != inAlgorithm[j] {
					t.Errorf("%s: Stage %s: Move %d (%v) has note %q; want a note on each Move outside an Algorithm, and only there", input, st.ID, j, m.Move, m.Note)
				}
			}

			s = s.Apply(moveSeq(st.Moves)...)
			if !want.Goal(s) {
				t.Errorf("%s: the goal of Stage %s does not hold at its end: %v", input, st.ID, s)
			}
		}
	}
	for _, st := range method {
		for name := range st.Algorithms {
			if !seen[name] {
				t.Errorf("no Solution used the %s", name)
			}
		}
	}
}

func TestAParityStageHasMovesOnlyWhenThe4x4NeedsIt(t *testing.T) {
	// Two of the seeded Scrambles: the first needs both Parities, the
	// second neither.
	p := cube4x4.Puzzle()
	for _, tc := range []struct {
		name, scramble string
		parity         bool
	}{
		{
			"both Parities",
			"Fw2 U R2 L2 Fw2 Rw2 F2 Rw2 L2 F2 D B2 B Uw' D U2 B' D L2 D D2 Uw F' U2 L Rw2 Fw' B F2 Rw' Rw' Rw' Rw' D F' F' U' R R B2 U' Uw2 Rw L' " +
				"y2 3Rw2 2D2 3Uw F' E2 2L' 2F2 y2 D' 3Bw' 3Bw' x' Dw2",
			true,
		},
		{
			"neither Parity",
			"D' F R Uw Fw L' Rw2 Rw Uw' B R L' F' R2 B' L B2 R' Uw2 Rw U2 D2 D' B Rw Fw' Uw Uw' D R' F Fw' Uw' R2 Uw2 L' F2 B Rw2 Rw' " +
				"D 2D2 3Dw' D' 3Rw2 3Lw E",
			false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := p.Solved().Apply(p.MustParseMoves(tc.scramble)...)
			sol := cube4x4.Method().Solve(s)
			for _, st := range sol.Stages {
				s = s.Apply(moveSeq(st.Moves)...)
				if st.ID != "edge-flip-parity" && st.ID != "edge-swap-parity" {
					continue
				}
				if got := len(st.Moves) > 0; got != tc.parity {
					t.Errorf("Stage %s has the Moves %v; want Moves %v", st.ID, moveSeq(st.Moves), tc.parity)
				}
				if tc.parity && (len(st.Algorithms) != 1 || st.Algorithms[0].Name != st.Name) {
					t.Errorf("Stage %s uses the Algorithms %+v; want %s once", st.ID, st.Algorithms, st.Name)
				}
			}
			if len(sol.Stages) != len(stageIDs) || !s.IsSolved() {
				t.Errorf("the Solution has Stages %d and leaves the 4×4 %v; want all %d, solving it", len(sol.Stages), s, len(stageIDs))
			}
		})
	}
}

// Each Algorithm's card shows its name and notation. These check that each
// does what its name and its Stage say it does, Sticker by Sticker, so a
// wrong notation, such as an Inner slab where a Wide Turn belongs, fails.
// Stickers are named by face and index, as the package doc's net numbers
// them: face*16 + row*4 + col, with faces in the order U R F D L B.

// def is the 4×4's definition, which gives where each Piece is and which
// Stickers it has.
var def = cube4x4.Definition()

var faces = "URFDLB"

// A face's centers are its Stickers in rows 1 and 2, columns 1 and 2.
var centerStickers = []int{5, 6, 9, 10}

// stickerNamed returns the Sticker a name such as "U13" names.
func stickerNamed(name string) int {
	i, err := strconv.Atoi(name[1:])
	if err != nil {
		panic(err)
	}
	return strings.IndexByte(faces, name[0])*16 + i
}

// movedBy returns where the Moves in notation take each Sticker: the Piece
// at Sticker s ends up at movedBy(notation)[s].
func movedBy(notation string) []int {
	to := make([]int, 96)
	for s := range to {
		to[s] = s
	}
	for _, m := range cube4x4.Puzzle().MustParseMoves(notation) {
		perm := m.Perm()
		for s := range to {
			to[s] = perm[to[s]]
		}
	}
	return to
}

// pieceAt gives each Sticker's Piece, and placeOf each Piece's place, named
// by the faces it touches.
var pieceAt, placeOf = func() ([]int, []string) {
	at, places := make([]int, len(def.Stickers)), []string{}
	for i, p := range def.Pieces {
		var on []string
		for _, s := range p.Stickers {
			at[s] = i
			on = append(on, def.Stickers[s].Face)
		}
		slices.Sort(on)
		places = append(places, strings.Join(on, ""))
	}
	return at, places
}()

func isCenter(s int) bool { return slices.Contains(centerStickers, s%16) }

// moves checks that the Piece at each Sticker named on the left ends up at
// the one named on the right.
func moves(t *testing.T, to []int, pairs ...[2]string) {
	t.Helper()
	for _, p := range pairs {
		if got := to[stickerNamed(p[0])]; got != stickerNamed(p[1]) {
			t.Errorf("the Piece at %s goes to Sticker %d, want %s", p[0], got, p[1])
		}
	}
}

// centersStayOnTheirFaces checks that no center leaves its face: so each
// Center block stays built.
func centersStayOnTheirFaces(t *testing.T, to []int) {
	t.Helper()
	for s, at := range to {
		if isCenter(s) && s/16 != at/16 {
			t.Errorf("the center at %c%d goes to another face, %c%d", faces[s/16], s%16, faces[at/16], at%16)
		}
	}
}

// stay checks that every Piece but the centers and those keep picks stays
// where it is.
func stay(t *testing.T, to []int, moving func(s int) bool) {
	t.Helper()
	for s, at := range to {
		if !isCenter(s) && !moving(s) && at != s {
			t.Errorf("the Piece at %c%d moves to %c%d", faces[s/16], s%16, faces[at/16], at%16)
		}
	}
}

// edgesMoveInPairs checks that the two edges in each place but the ones
// named go to the same place, so an Edge pair stays paired.
func edgesMoveInPairs(t *testing.T, to []int, except ...string) {
	t.Helper()
	goes := map[string][]string{} // by edge place, where its edges go
	for i, p := range def.Pieces {
		if len(p.Stickers) == 2 && !slices.Contains(except, placeOf[i]) {
			goes[placeOf[i]] = append(goes[placeOf[i]], placeOf[pieceAt[to[p.Stickers[0]]]])
		}
	}
	for from, places := range goes {
		if places[0] != places[1] {
			t.Errorf("the edges at %s go to %s and %s, not together", from, places[0], places[1])
		}
	}
}

func inPlace(s int, names ...string) bool { return slices.Contains(names, placeOf[pieceAt[s]]) }

func TestEachAlgorithmDoesWhatItsCardSays(t *testing.T) {
	algorithm := func(stage, name string) string {
		return method[cube4x4test.StageIndex(stage)].Algorithms[name]
	}

	t.Run("Center insert brings a center up from the front's bottom-right, for one from the top's back-left", func(t *testing.T) {
		to := movedBy(algorithm("white-center-block", "Center insert"))
		moves(t, to, [2]string{"F10", "U9"}, [2]string{"U9", "U5"}, [2]string{"U5", "F6"}, [2]string{"F6", "F10"})
		for s, at := range to {
			if isCenter(s) && !slices.Contains([]int{stickerNamed("F10"), stickerNamed("U9"), stickerNamed("U5"), stickerNamed("F6")}, s) && at != s {
				t.Errorf("the center at %c%d moves to %c%d", faces[s/16], s%16, faces[at/16], at%16)
			}
		}
	})

	t.Run("Pairing flip flips the front-right Edge pair in place, moving no edge below the top but those", func(t *testing.T) {
		to := movedBy(algorithm("edge-pairs", "Pairing flip"))
		moves(t, to, [2]string{"F7", "R8"}, [2]string{"R8", "F7"}, [2]string{"R4", "F11"}, [2]string{"F11", "R4"})
		centersStayOnTheirFaces(t, to)
		edgesMoveInPairs(t, to)
		stay(t, to, func(s int) bool { return inPlace(s, "FR", "DFR") || strings.Contains(placeOf[pieceAt[s]], "U") })
	})

	// Edge pairs lines an edge up level with one at front-right, at
	// front-left or back-right, then turns the top or bottom two slabs, does
	// the Pairing flip, and turns them back.
	for _, tc := range []struct {
		wide  string
		with  string      // where the edge swapped with one at front-right is
		swap  [][2]string // the swapped edges' Stickers
		stays [4]string   // the Stickers of the other edges at front-right and with
	}{
		{"Uw", "back-right", [][2]string{{"F11", "B4"}, {"R8", "R7"}}, [4]string{"F7", "R4", "B8", "R11"}},
		{"Uw'", "front-left", [][2]string{{"F11", "F4"}, {"R8", "L7"}}, [4]string{"F7", "R4", "F8", "L11"}},
		{"Dw", "front-left", [][2]string{{"F7", "F8"}, {"R4", "L11"}}, [4]string{"F11", "R8", "F4", "L7"}},
		{"Dw'", "back-right", [][2]string{{"F7", "B8"}, {"R4", "R11"}}, [4]string{"F11", "R8", "B4", "R7"}},
	} {
		inverse := cube4x4.Puzzle().MustParseMoves(tc.wide)[0].Inverse().String()
		t.Run(tc.wide+" Pairing flip "+inverse+" swaps an edge at front-right with the one level with it at "+tc.with, func(t *testing.T) {
			to := movedBy(tc.wide + " " + algorithm("edge-pairs", "Pairing flip") + " " + inverse)
			for _, p := range tc.swap {
				moves(t, to, p, [2]string{p[1], p[0]})
			}
			for _, s := range tc.stays {
				moves(t, to, [2]string{s, s})
			}
			centersStayOnTheirFaces(t, to)
			edgesMoveInPairs(t, to, "FR", placeOf[pieceAt[stickerNamed(tc.swap[0][1])]])
		})
	}

	t.Run("Last two edges swaps the edge at the top of front-right with the one at the bottom of front-left", func(t *testing.T) {
		to := movedBy(algorithm("last-two-edge-pairs", "Last two edges"))
		moves(t, to, [2]string{"F7", "F8"}, [2]string{"F8", "F7"}, [2]string{"R4", "L11"}, [2]string{"L11", "R4"})
		moves(t, to, [2]string{"F11", "F11"}, [2]string{"F4", "F4"})
		centersStayOnTheirFaces(t, to)
		edgesMoveInPairs(t, to, "FR", "FL")
		stay(t, to, func(s int) bool { return len(placeOf[pieceAt[s]]) != 2 || !inPlace(s, "BR", "BL") })
	})

	t.Run("Edge-flip parity flips the front Edge pair on top, swapping the top's front corners and left and right Edge pairs", func(t *testing.T) {
		to := movedBy(algorithm("edge-flip-parity", "Edge-flip parity"))
		moves(t, to, [2]string{"U13", "F2"}, [2]string{"F2", "U13"}, [2]string{"U14", "F1"}, [2]string{"F1", "U14"})
		// The left and right Edge pairs swap with yellow up, and the front
		// corners swap, as the later Stages expect.
		moves(t, to, [2]string{"U4", "U11"}, [2]string{"U11", "U4"}, [2]string{"U8", "U7"}, [2]string{"U7", "U8"})
		moves(t, to, [2]string{"U12", "F3"}, [2]string{"U15", "F0"})
		centersStayOnTheirFaces(t, to)
		edgesMoveInPairs(t, to, "FU")
		stay(t, to, func(s int) bool { return inPlace(s, "FU", "LU", "RU", "FLU", "FRU") })
	})

	t.Run("Edge-swap parity swaps the front and back Edge pairs on top, and nothing else you can see", func(t *testing.T) {
		to := movedBy(algorithm("edge-swap-parity", "Edge-swap parity"))
		moves(t, to, [2]string{"U13", "U2"}, [2]string{"U2", "U13"}, [2]string{"U14", "U1"}, [2]string{"U1", "U14"},
			[2]string{"F1", "B1"}, [2]string{"B1", "F1"}, [2]string{"F2", "B2"}, [2]string{"B2", "F2"})
		centersStayOnTheirFaces(t, to)
		stay(t, to, func(s int) bool { return inPlace(s, "FU", "BU") })
	})
}

func moveSeq(ms []stage.SolutionMove) []engine.Move {
	seq := make([]engine.Move, len(ms))
	for i, m := range ms {
		seq[i] = m.Move
	}
	return seq
}
