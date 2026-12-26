// Package snapshot defines Snapshots, the frozen copies of a Session that
// share links point to, and the Store that keeps them (ADR 0003, ADR 0004).
//
// A Snapshot is stored as its body: a canonical, versioned serialization.
// Its ID is the first [IDLength] characters of the URL-safe base64 SHA-256 of
// the body, so the same Snapshot always gets the same ID. When an ID is
// already taken by a different body, the next longer prefix of the hash is
// tried, until one is free or holds the same body: see [IDs].
package snapshot

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"iter"
	"time"

	"github.com/stevemiketa/rubiks-tutor/internal/engine"
	"github.com/stevemiketa/rubiks-tutor/internal/puzzles"
)

// MaxMoves is the most Moves a Snapshot holds, Scramble and Move history
// together.
const MaxMoves = 10_000

// IDLength is the length of an ID when no other Snapshot's ID starts the
// same way.
const IDLength = 10

// The ways a Snapshot can be invalid. [New] and [Parse] return errors that
// wrap one of these.
var (
	ErrInvalidNotation = errors.New("invalid notation")
	ErrInvalidScramble = errors.New("a Scramble may contain only the Turns its Puzzle is scrambled with")
	ErrTooManyMoves    = errors.New("too many Moves")
)

// ErrNotFound is what [Store.Load] returns, wrapped, for an ID that names no
// Snapshot.
var ErrNotFound = errors.New("snapshot not found")

// Snapshot is a Scramble, the Move history made after it, and the Puzzle it is
// for, one of the registered Puzzles (internal/puzzles). Use [New], [NewFor],
// [Parse] or [ParseFor] to make one; the zero Snapshot is valid and empty, and
// for the 3×3.
type Snapshot struct {
	puzzle   string // the Puzzle's id; the empty id is the 3×3
	scramble []engine.Move
	moves    []engine.Move
}

// New returns the Snapshot of a Scramble and a Move history for the Puzzle a
// Snapshot with no type is for, the 3×3, validated as [NewFor] does.
func New(scramble, moves []engine.Move) (Snapshot, error) {
	return NewFor(scramble, moves, the3x3())
}

// NewFor returns the Snapshot of a Scramble and a Move history, which are
// Moves of the Puzzle p. The Scramble may contain only the Moves p's
// InScramble allows, and the two together at most [MaxMoves] Moves.
func NewFor(scramble, moves []engine.Move, p puzzles.Puzzle) (Snapshot, error) {
	for i, m := range scramble {
		if !p.InScramble(m) {
			return Snapshot{}, fmt.Errorf("%w: Move %d of the Scramble is %v", ErrInvalidScramble, i+1, m)
		}
	}
	if n := len(scramble) + len(moves); n > MaxMoves {
		return Snapshot{}, fmt.Errorf("%w: %d Moves, more than the %d a Snapshot can hold", ErrTooManyMoves, n, MaxMoves)
	}
	return Snapshot{puzzle: p.ID(), scramble: scramble, moves: moves}, nil
}

// Parse returns the 3×3 Snapshot of a Scramble and a Move history written in
// its notation, validated as [ParseFor] does.
func Parse(scramble, moves string) (Snapshot, error) {
	return ParseFor(scramble, moves, the3x3())
}

// ParseFor returns the Snapshot of a Scramble and a Move history written in
// the notation of the Puzzle p, validated as [NewFor] does. Invalid notation
// gives an error wrapping both [ErrInvalidNotation] and the
// [*engine.ParseError].
func ParseFor(scramble, moves string, p puzzles.Puzzle) (Snapshot, error) {
	s, err := p.ParseMoves(scramble)
	if err != nil {
		return Snapshot{}, fmt.Errorf("%w: scramble: %w", ErrInvalidNotation, err)
	}
	m, err := p.ParseMoves(moves)
	if err != nil {
		return Snapshot{}, fmt.Errorf("%w: moves: %w", ErrInvalidNotation, err)
	}
	return NewFor(s, m, p)
}

// the3x3 is the Puzzle a Snapshot with no type is for.
func the3x3() puzzles.Puzzle {
	p, _ := puzzles.Lookup("")
	return p
}

// Scramble returns the Turns that start the Snapshot's Session.
func (s Snapshot) Scramble() []engine.Move { return s.scramble }

// Moves returns the Move history: every Move made after the Scramble.
func (s Snapshot) Moves() []engine.Move { return s.moves }

// Puzzle returns the Puzzle the Snapshot is for.
func (s Snapshot) Puzzle() puzzles.Puzzle {
	p, _ := puzzles.Lookup(s.puzzle)
	return p
}

// bodyVersion is the version of the body format. A body never changes once
// stored, so a new format gets a new version and old bodies stay readable.
// Version 2 added the "type" field (ADR 0005); a version-1 body has no type
// and reads as the 3×3, so every share link stored before 2x2 support keeps
// its content-addressed ID.
const bodyVersion = 2

// body is the stored format: JSON with the fields in this order, Moves in
// notation separated by single spaces, and the Puzzle as its id.
type body struct {
	Version  int    `json:"version"`
	Type     string `json:"type"`
	Scramble string `json:"scramble"`
	Moves    string `json:"moves"`
}

// Body returns the Snapshot's canonical serialization: the same Snapshot
// always gives the same bytes, however its notation was spaced.
func (s Snapshot) Body() []byte {
	b, err := json.Marshal(body{
		Version:  bodyVersion,
		Type:     s.Puzzle().ID(),
		Scramble: engine.FormatMoves(s.scramble),
		Moves:    engine.FormatMoves(s.moves),
	})
	if err != nil {
		panic(err) // a struct of strings always marshals
	}
	return b
}

// FromBody reads a Snapshot back from its [Snapshot.Body], including the
// bodies of earlier versions: a version-1 body has no "type" and reads as the
// 3×3. A type that names no registered Puzzle is an error.
func FromBody(b []byte) (Snapshot, error) {
	var stored body
	if err := json.Unmarshal(b, &stored); err != nil {
		return Snapshot{}, fmt.Errorf("reading a Snapshot body: %w", err)
	}
	if stored.Version < 1 || stored.Version > bodyVersion {
		return Snapshot{}, fmt.Errorf("reading a Snapshot body: unknown version %d", stored.Version)
	}
	p, ok := puzzles.Lookup(stored.Type)
	if !ok {
		return Snapshot{}, fmt.Errorf("reading a Snapshot body: unknown type %q", stored.Type)
	}
	return ParseFor(stored.Scramble, stored.Moves, p)
}

// IDs returns the IDs a body may be stored under, shortest first: every
// prefix of the URL-safe base64 SHA-256 of the body, from [IDLength]
// characters to the whole hash. A Store saves a body under the first one that
// is free or already holds the same body.
func IDs(body []byte) iter.Seq[string] {
	sum := sha256.Sum256(body)
	hash := base64.RawURLEncoding.EncodeToString(sum[:])
	return func(yield func(string) bool) {
		for n := IDLength; n <= len(hash); n++ {
			if !yield(hash[:n]) {
				return
			}
		}
	}
}

// Saved is a Snapshot as a Store holds it.
type Saved struct {
	ID        string
	Snapshot  Snapshot
	CreatedAt time.Time
}

// Store keeps Snapshots forever: they are never changed or deleted, so share
// links never break. Every implementation must pass the suite in
// internal/snapshot/storetest.
type Store interface {
	// Save stores a Snapshot and returns its ID. Saving a Snapshot that is
	// already stored stores nothing and returns the same ID.
	Save(ctx context.Context, s Snapshot) (id string, err error)
	// Load returns the Snapshot stored under id, or an error wrapping
	// ErrNotFound if there is none.
	Load(ctx context.Context, id string) (Saved, error)
}
