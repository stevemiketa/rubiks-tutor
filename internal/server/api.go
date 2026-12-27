package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/stevemiketa/rubiks-tutor/internal/engine"
	"github.com/stevemiketa/rubiks-tutor/internal/puzzles"
	"github.com/stevemiketa/rubiks-tutor/internal/snapshot"
)

const (
	// maxMoves caps the Moves in one request, Scramble and Move history
	// together, at what a Snapshot holds: any Session that can be solved
	// can be shared, and the other way round.
	maxMoves = snapshot.MaxMoves
	// maxBodyBytes caps a request body. A Move's name runs up to 4 bytes,
	// such as the 4×4's "3Rw'", so maxMoves Moves in notation take at most 5
	// bytes each with the space after them, 50,000 in all, and this leaves
	// room for JSON and whitespace.
	maxBodyBytes = 64 << 10
)

// apiError is an API error response body: a machine-readable code and a
// readable message, plus where the error is for bad notation.
type apiError struct {
	status  int
	Code    string `json:"code"`
	Message string `json:"message"`
	// For "invalid-notation": the field holding the bad notation, the bad
	// token, and the 0-based character offset where it starts.
	Field  string `json:"field,omitempty"`
	Token  string `json:"token,omitempty"`
	Offset *int   `json:"offset,omitempty"`
}

func writeError(w http.ResponseWriter, e *apiError) {
	writeJSON(w, e.status, e)
}

// movesRequest is a request body that carries a Session's Moves: the Puzzle
// the Session is for, and a Scramble and a Move history in that Puzzle's
// notation.
type movesRequest struct {
	Puzzle   puzzles.Puzzle
	Scramble []engine.Move
	Moves    []engine.Move
}

// State returns the State the request describes: the solved Puzzle, then the
// Scramble, then the Move history.
func (r movesRequest) State() engine.State {
	return r.Puzzle.Solved().Apply(r.Scramble...).Apply(r.Moves...)
}

// decodeMovesRequest reads and checks a movesRequest body: one JSON object
// with the scramble and moves fields, an optional "type" that names a
// registered Puzzle (a missing type is the 3×3), notation in that Puzzle's
// own Move names, and no more than maxMoves Moves in a body of at most
// maxBodyBytes.
func decodeMovesRequest(w http.ResponseWriter, r *http.Request) (movesRequest, *apiError) {
	var body struct {
		Scramble *string `json:"scramble"`
		Moves    *string `json:"moves"`
		Type     *string `json:"type"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	err := dec.Decode(&body)
	if err == nil {
		// Anything after the object, even another object, makes it invalid.
		if extra := dec.Decode(&json.RawMessage{}); extra != io.EOF {
			err = errors.Join(errors.New("more than one JSON value"), extra)
		}
	}
	if errors.As(err, new(*http.MaxBytesError)) {
		return movesRequest{}, &apiError{
			status:  http.StatusRequestEntityTooLarge,
			Code:    "body-too-large",
			Message: fmt.Sprintf("the request body is larger than %d bytes", maxBodyBytes),
		}
	}
	if err != nil || body.Scramble == nil || body.Moves == nil {
		return movesRequest{}, &apiError{
			status:  http.StatusBadRequest,
			Code:    "invalid-request",
			Message: `the request body must be a JSON object with "scramble" and "moves" strings`,
		}
	}

	var id string // a missing type is the empty id, which is the 3×3
	if body.Type != nil {
		id = *body.Type
	}
	puzzle, ok := puzzles.Lookup(id)
	if !ok {
		return movesRequest{}, &apiError{
			status:  http.StatusBadRequest,
			Code:    "invalid-type",
			Message: fmt.Sprintf("%q is not a Puzzle type; want %s", id, oneOf(puzzles.IDs())),
			Field:   "type",
		}
	}
	req := movesRequest{Puzzle: puzzle}
	for _, f := range []struct {
		name     string
		notation string
		moves    *[]engine.Move
	}{{"scramble", *body.Scramble, &req.Scramble}, {"moves", *body.Moves, &req.Moves}} {
		moves, err := req.Puzzle.ParseMoves(f.notation)
		if perr := (*engine.ParseError)(nil); errors.As(err, &perr) {
			return movesRequest{}, &apiError{
				status:  http.StatusBadRequest,
				Code:    "invalid-notation",
				Message: fmt.Sprintf("%s: %v", f.name, perr),
				Field:   f.name,
				Token:   perr.Token,
				Offset:  &perr.Offset,
			}
		}
		*f.moves = moves
	}
	if n := len(req.Scramble) + len(req.Moves); n > maxMoves {
		return movesRequest{}, &apiError{
			status:  http.StatusRequestEntityTooLarge,
			Code:    "too-many-moves",
			Message: fmt.Sprintf("the request has %d Moves; the limit is %d", n, maxMoves),
		}
	}
	return req, nil
}

// oneOf lists ids for a person, each quoted, as in `"3x3" or "2x2"`.
func oneOf(ids []string) string {
	quoted := make([]string, len(ids))
	for i, id := range ids {
		quoted[i] = strconv.Quote(id)
	}
	if len(quoted) < 2 {
		return strings.Join(quoted, "")
	}
	return strings.Join(quoted[:len(quoted)-1], ", ") + " or " + quoted[len(quoted)-1]
}
