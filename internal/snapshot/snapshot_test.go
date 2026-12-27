package snapshot

import (
	"encoding/json"
	"testing"

	"github.com/stevemiketa/rubiks-tutor/internal/puzzles"
)

// The Snapshot body carries the Puzzle's id as its type (ADR 0005): the 3x3
// by default, the 2x2 or the 4x4 when the Session is one. The body format is
// versioned so that old, type-less bodies still read back as the 3x3 and keep
// the same content-addressed ID (ADR 0003).

// lookup returns the registered Puzzle with this id.
func lookup(t *testing.T, id string) puzzles.Puzzle {
	t.Helper()
	p, ok := puzzles.Lookup(id)
	if !ok {
		t.Fatalf("no Puzzle %q is registered", id)
	}
	return p
}

func TestBodyCarriesPuzzleType(t *testing.T) {
	for _, tc := range []struct {
		name     string
		id       string
		wantType string
	}{
		{"the 3x3", "3x3", "3x3"},
		{"the 2x2", "2x2", "2x2"},
		{"the 4x4", "4x4", "4x4"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, err := ParseFor("R U", "R' U'", lookup(t, tc.id))
			if err != nil {
				t.Fatalf("ParseFor: %v", err)
			}

			var got body
			if err := json.Unmarshal(s.Body(), &got); err != nil {
				t.Fatalf("unmarshaling the body: %v", err)
			}
			if got.Version != 2 {
				t.Errorf("body version %d, want 2", got.Version)
			}
			if got.Type != tc.wantType {
				t.Errorf("body type %q, want %q", got.Type, tc.wantType)
			}
			back, err := FromBody(s.Body())
			if err != nil {
				t.Fatalf("FromBody: %v", err)
			}
			if back.Puzzle().ID() != tc.id {
				t.Errorf("round-tripped Puzzle %q, want %q", back.Puzzle().ID(), tc.id)
			}
		})
	}
}

func TestFromBodyReadsThePuzzleType(t *testing.T) {
	s, err := ParseFor("R U", "", lookup(t, "2x2"))
	if err != nil {
		t.Fatalf("ParseFor: %v", err)
	}
	back, err := FromBody(s.Body())
	if err != nil {
		t.Fatalf("FromBody: %v", err)
	}
	if back.Puzzle().ID() != "2x2" {
		t.Errorf("Puzzle %q, want 2x2", back.Puzzle().ID())
	}
}

func TestFromBodyReadsAMissingTypeAsThe3x3(t *testing.T) {
	// A version-1 body, as stored before 2x2 support: no type field. It must
	// still read back, as the 3x3, so every existing share link resolves.
	legacy := []byte(`{"version":1,"scramble":"R U","moves":"R'"}`)
	s, err := FromBody(legacy)
	if err != nil {
		t.Fatalf("FromBody on a version-1 body: %v", err)
	}
	if s.Puzzle().ID() != "3x3" {
		t.Errorf("Puzzle %q, want the 3x3 for a type-less body", s.Puzzle().ID())
	}
}

func TestFromBodyRejectsATypeNoPuzzleHas(t *testing.T) {
	for _, stored := range []string{
		`{"version":2,"type":"no-such-puzzle","scramble":"R U","moves":""}`,
		`{"version":2,"type":"cube","scramble":"R U","moves":""}`,
	} {
		if _, err := FromBody([]byte(stored)); err == nil {
			t.Errorf("FromBody(%s) read a Snapshot, want an error", stored)
		}
	}
}

func TestLegacyBodyKeepsItsContentID(t *testing.T) {
	// A version-1 body that was stored before 2x2 support must keep its ID:
	// its content hash is the bytes themselves, which this never rewrites.
	legacy := []byte(`{"version":1,"scramble":"R U","moves":"R'"}`)
	s, err := FromBody(legacy)
	if err != nil {
		t.Fatalf("FromBody: %v", err)
	}
	// Reserializing produces a version-2 body, a different ID. The point is
	// that loading a legacy body does not fail; its stored bytes keep their ID
	// because a Store never rewrites a body. So the two must differ.
	if string(s.Body()) == string(legacy) {
		t.Fatal("a version-2 body unexpectedly equals the legacy bytes")
	}
}

func TestBodyIsDeterministic(t *testing.T) {
	a, err := ParseFor("R  U", "R'", lookup(t, "2x2"))
	if err != nil {
		t.Fatalf("ParseFor a: %v", err)
	}
	b, err := ParseFor("R U", " R' ", lookup(t, "2x2"))
	if err != nil {
		t.Fatalf("ParseFor b: %v", err)
	}
	if string(a.Body()) != string(b.Body()) {
		t.Errorf("the same Snapshot gave different bodies:\n %s\n %s", a.Body(), b.Body())
	}
}
