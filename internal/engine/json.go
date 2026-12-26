package engine

import (
	"bytes"
	"encoding/json"
	"math"
	"strconv"
)

// DefinitionJSON returns the Puzzle's definition as the JSON its web module
// imports, which go generate writes (ADR 0005). It holds the Definition's
// fields, and gives each Move two more: its inverse, by name, and perm, the
// reordering New worked out, where the Sticker at index i moves to perm[i].
// Each list entry is on a line of its own, so a change to a definition shows
// as a readable diff.
func (p *Puzzle) DefinitionJSON() ([]byte, error) {
	type jsonMove struct {
		MoveDef
		Inverse string `json:"inverse"`
		Perm    []int  `json:"perm"`
	}
	moves := make([]jsonMove, len(p.moves))
	for i, m := range p.moves {
		moves[i] = jsonMove{m.def, m.inverse.def.Name, m.perm}
	}
	var b bytes.Buffer
	b.WriteString("{\n")
	id, err := json.Marshal(p.def.ID)
	if err != nil {
		return nil, err
	}
	b.WriteString(`  "id": ` + string(id))
	for _, field := range []struct {
		name  string
		items any
	}{
		{"colors", p.def.Colors},
		{"faces", p.def.Faces},
		{"stickers", p.def.Stickers},
		{"pieces", p.def.Pieces},
		{"layers", p.def.Layers},
		{"rotations", p.def.Rotations},
		{"moves", moves},
	} {
		if err := writeList(&b, field.name, field.items); err != nil {
			return nil, err
		}
	}
	b.WriteString("\n}\n")
	return b.Bytes(), nil
}

// writeList writes a field holding a list, with one entry per line.
func writeList(b *bytes.Buffer, name string, list any) error {
	var items []json.RawMessage
	data, err := json.Marshal(list)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, &items); err != nil {
		return err
	}
	b.WriteString(",\n  \"" + name + "\": [")
	for i, item := range items {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString("\n    ")
		b.Write(item)
	}
	if len(items) > 0 {
		b.WriteString("\n  ")
	}
	b.WriteByte(']')
	return nil
}

// MarshalJSON writes the Vec as an array of three numbers, each rounded to
// 12 decimal places so that trigonometry's rounding errors, and negative
// zeros, don't reach the JSON.
func (v Vec) MarshalJSON() ([]byte, error) {
	b := []byte{'['}
	for i, x := range v {
		if i > 0 {
			b = append(b, ',')
		}
		x = math.Round(x*1e12) / 1e12
		if x == 0 {
			x = 0 // not -0
		}
		b = strconv.AppendFloat(b, x, 'f', -1, 64)
	}
	return append(b, ']'), nil
}
