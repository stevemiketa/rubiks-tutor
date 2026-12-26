package engine

import (
	"fmt"
	"math"
)

// check reports the first way def is not a Puzzle the engine can work with,
// short of how its Moves reorder the Stickers, which New checks as it works
// them out.
func check(def Definition) error {
	if def.ID == "" {
		return fmt.Errorf("engine: the Definition has no id")
	}
	if err := checkColors(def.Colors); err != nil {
		return err
	}
	if err := checkFaces(def); err != nil {
		return err
	}
	if err := checkStickers(def); err != nil {
		return err
	}
	if err := checkPieces(def); err != nil {
		return err
	}
	if err := checkLayers(def); err != nil {
		return err
	}
	return checkMoves(def)
}

func checkColors(colors []Color) error {
	if len(colors) == 0 || len(colors) > 256 {
		return fmt.Errorf("engine: the Definition has %d colors; want 1 to 256", len(colors))
	}
	names, letters := map[string]bool{}, map[string]bool{}
	for _, c := range colors {
		if c.Name == "" || names[c.Name] {
			return fmt.Errorf("engine: color name %q is empty or repeated", c.Name)
		}
		if len(c.Letter) != 1 || !isToken(c.Letter) || letters[c.Letter] {
			return fmt.Errorf("engine: color letter %q is not one character, or is repeated", c.Letter)
		}
		names[c.Name], letters[c.Letter] = true, true
	}
	return nil
}

func checkFaces(def Definition) error {
	if len(def.Faces) == 0 {
		return fmt.Errorf("engine: the Definition has no faces")
	}
	names := map[string]bool{}
	for _, f := range def.Faces {
		if f.Name == "" || names[f.Name] {
			return fmt.Errorf("engine: face name %q is empty or repeated", f.Name)
		}
		names[f.Name] = true
		if !isUnit(f.Normal) {
			return fmt.Errorf("engine: face %q's normal %v is not a unit vector", f.Name, f.Normal)
		}
		if indexOfColor(def.Colors, f.Color) < 0 {
			return fmt.Errorf("engine: face %q is unknown color %q", f.Name, f.Color)
		}
	}
	return nil
}

// checkStickers checks every Sticker is on a known face, in face order, so a
// printed state can list the faces one after another, and that no two are in
// the same place.
func checkStickers(def Definition) error {
	count := make([]int, len(def.Faces))
	last := 0
	for s, st := range def.Stickers {
		f := indexOfFace(def.Faces, st.Face)
		if f < 0 {
			return fmt.Errorf("engine: Sticker %d is on unknown face %q", s, st.Face)
		}
		if f < last {
			return fmt.Errorf("engine: Sticker %d on face %q is out of face order", s, st.Face)
		}
		last = f
		count[f]++
		if !isUnit(st.Normal) {
			return fmt.Errorf("engine: Sticker %d's normal %v is not a unit vector", s, st.Normal)
		}
		for t := range s {
			if sameStickerPlace(def.Stickers[t], st) {
				return fmt.Errorf("engine: Sticker %d is in the same place as Sticker %d", s, t)
			}
		}
	}
	for f, n := range count {
		if n == 0 {
			return fmt.Errorf("engine: face %q has no Stickers", def.Faces[f].Name)
		}
	}
	return nil
}

// checkPieces checks every Sticker is on exactly one Piece.
func checkPieces(def Definition) error {
	names := map[string]bool{}
	pieceOf := make([]int, len(def.Stickers))
	for s := range pieceOf {
		pieceOf[s] = -1
	}
	for i, piece := range def.Pieces {
		if piece.Name == "" || names[piece.Name] {
			return fmt.Errorf("engine: Piece name %q is empty or repeated", piece.Name)
		}
		names[piece.Name] = true
		if len(piece.Stickers) == 0 {
			return fmt.Errorf("engine: Piece %q has no Stickers", piece.Name)
		}
		for _, s := range piece.Stickers {
			if s < 0 || s >= len(def.Stickers) {
				return fmt.Errorf("engine: Piece %q has unknown Sticker %d", piece.Name, s)
			}
			if pieceOf[s] >= 0 {
				return fmt.Errorf("engine: Sticker %d is in Pieces %q and %q", s, def.Pieces[pieceOf[s]].Name, piece.Name)
			}
			pieceOf[s] = i
		}
	}
	for s, i := range pieceOf {
		if i < 0 {
			return fmt.Errorf("engine: Sticker %d is in no Piece", s)
		}
	}
	return nil
}

// checkLayers checks the Layers and Puzzle rotations, short of how they
// move the Stickers.
func checkLayers(def Definition) error {
	names := map[string]bool{}
	for _, l := range def.Layers {
		if l.Name == "" || names[l.Name] {
			return fmt.Errorf("engine: Layer name %q is empty or repeated", l.Name)
		}
		names[l.Name] = true
		if err := checkTurning("Layer", l.Name, l.Axis, l.Angles); err != nil {
			return err
		}
		if len(l.Pieces) == 0 {
			return fmt.Errorf("engine: Layer %q has no Pieces", l.Name)
		}
		in := map[int]bool{}
		for _, i := range l.Pieces {
			if i < 0 || i >= len(def.Pieces) || in[i] {
				return fmt.Errorf("engine: Layer %q has unknown or repeated Piece %d", l.Name, i)
			}
			in[i] = true
		}
	}
	names = map[string]bool{}
	for _, r := range def.Rotations {
		if r.Name == "" || names[r.Name] {
			return fmt.Errorf("engine: Puzzle rotation name %q is empty or repeated", r.Name)
		}
		names[r.Name] = true
		if err := checkTurning("Puzzle rotation", r.Name, r.Axis, r.Angles); err != nil {
			return err
		}
	}
	return nil
}

// checkTurning checks the axis and angles of a Layer or Puzzle rotation.
func checkTurning(kind, name string, axis Vec, angles []int) error {
	if !isUnit(axis) {
		return fmt.Errorf("engine: %s %q's axis %v is not a unit vector", kind, name, axis)
	}
	if len(angles) == 0 {
		return fmt.Errorf("engine: %s %q has no angles", kind, name)
	}
	for i, a := range angles {
		if sameAngle(a, 0) {
			return fmt.Errorf("engine: %s %q turns by %d°, which is no turn at all", kind, name, a)
		}
		for _, b := range angles[:i] {
			if sameAngle(a, b) {
				return fmt.Errorf("engine: %s %q has angles %d° and %d°, which are the same", kind, name, b, a)
			}
		}
	}
	return nil
}

// checkMoves checks every Move has a name that can be parsed and turns a
// known Layer or Puzzle rotation by an angle it allows, and that each such
// angle has exactly one Move.
func checkMoves(def Definition) error {
	names := map[string]bool{}
	type turn struct {
		layer, rotation string
		angle           int
	}
	named := map[turn]string{} // the name of the Move for each angle of each Layer and rotation
	for _, m := range def.Moves {
		if !isToken(m.Name) || names[m.Name] {
			return fmt.Errorf("engine: Move name %q is not printable ASCII without spaces, or is repeated", m.Name)
		}
		names[m.Name] = true
		var angles []int
		switch {
		case m.Layer != "" && m.Rotation != "":
			return fmt.Errorf("engine: Move %q names both Layer %q and Puzzle rotation %q", m.Name, m.Layer, m.Rotation)
		case m.Layer != "":
			l := indexOfLayer(def.Layers, m.Layer)
			if l < 0 {
				return fmt.Errorf("engine: Move %q turns unknown Layer %q", m.Name, m.Layer)
			}
			angles = def.Layers[l].Angles
		case m.Rotation != "":
			r := indexOfRotation(def.Rotations, m.Rotation)
			if r < 0 {
				return fmt.Errorf("engine: Move %q makes unknown Puzzle rotation %q", m.Name, m.Rotation)
			}
			angles = def.Rotations[r].Angles
		default:
			return fmt.Errorf("engine: Move %q turns no Layer and makes no Puzzle rotation", m.Name)
		}
		target := m.Layer + m.Rotation
		if !containsInt(angles, m.Angle) {
			return fmt.Errorf("engine: Move %q turns %q by %d°, which it does not allow", m.Name, target, m.Angle)
		}
		key := turn{m.Layer, m.Rotation, m.Angle}
		if other, ok := named[key]; ok {
			return fmt.Errorf("engine: Moves %q and %q both turn %q by %d°", other, m.Name, target, m.Angle)
		}
		named[key] = m.Name
	}
	for _, l := range def.Layers {
		for _, a := range l.Angles {
			if _, ok := named[turn{layer: l.Name, angle: a}]; !ok {
				return fmt.Errorf("engine: no Move turns Layer %q by %d°", l.Name, a)
			}
		}
	}
	for _, r := range def.Rotations {
		for _, a := range r.Angles {
			if _, ok := named[turn{rotation: r.Name, angle: a}]; !ok {
				return fmt.Errorf("engine: no Move makes Puzzle rotation %q by %d°", r.Name, a)
			}
		}
	}
	return nil
}

// isToken reports whether s can be a Move name or color letter: printable
// ASCII and no spaces, so notation splits around it and every character
// offset is a byte offset.
func isToken(s string) bool {
	if s == "" {
		return false
	}
	for i := range len(s) {
		if s[i] <= ' ' || s[i] > '~' {
			return false
		}
	}
	return true
}

func isUnit(v Vec) bool { return math.Abs(v.dot(v)-1) < tolerance }

// sameAngle reports whether two angles in degrees turn to the same place.
func sameAngle(a, b int) bool { return (a-b)%360 == 0 }

func sameStickerPlace(a, b Sticker) bool {
	return a.Position.near(b.Position) && a.Normal.near(b.Normal)
}

func containsInt(list []int, x int) bool {
	for _, y := range list {
		if y == x {
			return true
		}
	}
	return false
}

func indexOfColor(colors []Color, name string) int {
	for i, c := range colors {
		if c.Name == name {
			return i
		}
	}
	return -1
}

func indexOfFace(faces []Face, name string) int {
	for i, f := range faces {
		if f.Name == name {
			return i
		}
	}
	return -1
}

func indexOfLayer(layers []Layer, name string) int {
	for i, l := range layers {
		if l.Name == name {
			return i
		}
	}
	return -1
}

func indexOfRotation(rotations []Rotation, name string) int {
	for i, r := range rotations {
		if r.Name == name {
			return i
		}
	}
	return -1
}
