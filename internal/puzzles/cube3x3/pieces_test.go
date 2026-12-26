package cube3x3_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/stevemiketa/rubiks-tutor/internal/engine"
	"github.com/stevemiketa/rubiks-tutor/internal/puzzles/cube3x3"
	"github.com/stevemiketa/rubiks-tutor/internal/stage"
)

// The 3×3's Slots and Piece names, which only its modules have, not the
// engines: the shared cases in piecesCases (ADR 0002), which its web module's
// tests run too. They check the 3×3's definition through the Slots and
// Pieces its Method finds Pieces with (internal/stage).
const piecesCases = "../../../testdata/puzzles/3x3/module/pieces.json"

type pieceCase struct {
	Name   string            `json:"name"`
	Start  string            `json:"start"`
	Moves  string            `json:"moves"`
	At     map[string]string `json:"at"`
	Locate map[string]string `json:"locate"`
}

func TestSlotsAndPieceNames(t *testing.T) {
	data, err := os.ReadFile(piecesCases)
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Kind        string `json:"kind"`
		Description string `json:"description"`
		Slots       []struct {
			Slot     string `json:"slot"`
			Stickers string `json:"stickers"`
			Position [3]int `json:"position"`
		} `json:"slots"`
		Names        []string    `json:"names"`
		InvalidNames []string    `json:"invalidNames"`
		Cases        []pieceCase `json:"cases"`
	}
	decodePieceCases(t, data, &file)
	if file.Kind != "pieces" {
		t.Fatalf("%s is of kind %q, want pieces", piecesCases, file.Kind)
	}
	p := cube3x3.Puzzle()
	ps := stage.PiecesOf[int](p)

	t.Run("slots", func(t *testing.T) {
		slots := ps.Slots()
		if len(slots) != len(file.Slots) {
			t.Fatalf("the 3×3 has %d Slots; want %d", len(slots), len(file.Slots))
		}
		for i, want := range file.Slots {
			got := slots[i]
			position := [3]int{int(got.Position[0]), int(got.Position[1]), int(got.Position[2])}
			if got.Name != want.Slot || stickerNames(got.Stickers) != want.Stickers || position != want.Position {
				t.Errorf("Slot %d = %s %q %v; want %s %q %v", i,
					got.Name, stickerNames(got.Stickers), position, want.Slot, want.Stickers, want.Position)
			}
		}
	})
	t.Run("names", func(t *testing.T) {
		if got := pieceNames(p); !slices.Equal(got, file.Names) {
			t.Errorf("the 3×3's Piece names are %q\nwant %q", got, file.Names)
		}
	})
	t.Run("invalid names", func(t *testing.T) {
		for _, name := range file.InvalidNames {
			if stickers, _, err := locate(p, ps, p.Solved(), name); err == nil {
				t.Errorf("locating %q found Stickers %v; want an error", name, stickers)
			}
		}
	})
	if len(file.Cases) == 0 {
		t.Fatal("file has no cases")
	}
	seen := map[string]bool{}
	for _, c := range file.Cases {
		if c.Name == "" || seen[c.Name] {
			t.Fatalf("case name %q is empty or repeated", c.Name)
		}
		seen[c.Name] = true
		t.Run(c.Name, func(t *testing.T) {
			start := p.Solved()
			if c.Start != "" {
				if start, err = p.ParseState(c.Start); err != nil || start.String() != c.Start {
					t.Fatalf("ParseState(%q) = %v, %v", c.Start, start, err)
				}
			}
			st := start.Apply(p.MustParseMoves(c.Moves)...)
			for slot, want := range c.At {
				if got := ps.In(st, ps.MustSlot(slot)); got != want {
					t.Errorf("the Piece at %s is the %s; want the %s", slot, got, want)
				}
			}
			for piece, want := range c.Locate {
				stickers, slot, err := locate(p, ps, st, piece)
				if err != nil {
					t.Errorf("locating %q: %v", piece, err)
					continue
				}
				if got := stickerNames(stickers); got != want {
					t.Errorf("the %s is on %q; want %q", piece, got, want)
				}
				if wantSlot := slotOf(t, ps, want); slot != wantSlot {
					t.Errorf("the %s is in Slot %s; want %s", piece, slot, wantSlot)
				}
			}
		})
	}
}

// decodePieceCases decodes the case file into v, failing on fields it
// doesn't know, and on missing ones: kind, description, slots, names,
// invalidNames and cases at the top, and a name, moves, at and locate in each
// case. So a misspelled or dropped expectation can't be silently ignored.
func decodePieceCases(t *testing.T, data []byte, v any) {
	t.Helper()
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		t.Fatalf("decoding cases: %v", err)
	}
	var file map[string]json.RawMessage
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"kind", "description", "cases", "slots", "names", "invalidNames"} {
		if _, ok := file[field]; !ok {
			t.Errorf("missing top-level field %q", field)
		}
	}
	var cases []map[string]json.RawMessage
	if err := json.Unmarshal(file["cases"], &cases); err != nil {
		t.Fatal(err)
	}
	for i, c := range cases {
		for _, field := range []string{"name", "moves", "at", "locate"} {
			if _, ok := c[field]; !ok {
				t.Errorf("case %d: missing field %q", i, field)
			}
		}
	}
}

// stickerName names Sticker s by its face and its place on the face, as the
// case files do, such as "U8": s is face*9 + row*3 + col.
func stickerName(s int) string { return fmt.Sprintf("%s%d", "URFDLB"[s/9:s/9+1], s%9) }

func stickerNames(stickers []int) string {
	names := make([]string, len(stickers))
	for i, s := range stickers {
		names[i] = stickerName(s)
	}
	return strings.Join(names, " ")
}

// pieceNames lists the 3×3's Piece names, in the definition's order: the
// Piece each Slot holds when it is solved.
func pieceNames(p *engine.Puzzle) []string {
	var names []string
	for _, piece := range p.Definition().Pieces {
		names = append(names, piece.Name)
	}
	return names
}

// locate finds the Piece with this name on st, and returns the Sticker each
// of its colors is on, in the order its name lists them (the definition's
// color order), and the Slot it is in. A name that isn't a Piece's is an
// error.
func locate(p *engine.Puzzle, ps *stage.Pieces[int], st engine.State, name string) ([]int, string, error) {
	def, solved := p.Definition(), p.Solved()
	i := slices.IndexFunc(def.Pieces, func(piece engine.Piece) bool { return piece.Name == name })
	if i < 0 {
		return nil, "", fmt.Errorf("no Piece is named %q", name)
	}
	var colors []int
	for _, s := range def.Pieces[i].Stickers {
		colors = append(colors, solved.Color(s))
	}
	slices.Sort(colors)
	slot := ps.Where(st, colors...)
	stickers := make([]int, len(colors))
	for k, c := range colors {
		at := slices.IndexFunc(slot.Stickers, func(s int) bool { return st.Color(s) == c })
		stickers[k] = slot.Stickers[at]
	}
	return stickers, slot.Name, nil
}

// slotOf names the Slot that holds the given Stickers, such as "UFR" for
// "R0 U8 F2".
func slotOf(t *testing.T, ps *stage.Pieces[int], stickers string) string {
	t.Helper()
	names := strings.Fields(stickers)
	for _, slot := range ps.Slots() {
		if len(slot.Stickers) == len(names) && !slices.ContainsFunc(slot.Stickers, func(s int) bool {
			return !slices.Contains(names, stickerName(s))
		}) {
			return slot.Name
		}
	}
	t.Fatalf("no Slot has Stickers %q", stickers)
	return ""
}
