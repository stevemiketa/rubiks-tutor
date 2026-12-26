package engine

// Definition describes a Puzzle to the engine: its colors, faces, Stickers,
// Pieces, Layers, Puzzle rotations and Move names. A Puzzle's module writes
// it once, in Go, and New checks it and works out how each Move reorders the
// Stickers. Lists refer to Stickers and Pieces by their index, and to
// everything else by name. The JSON field names are the ones
// Puzzle.DefinitionJSON writes for the Puzzle's web module.
type Definition struct {
	ID        string     `json:"id"`        // the Puzzle's id, the same in code, a solve request's type, routes and saved Sessions
	Colors    []Color    `json:"colors"`    // the Sticker colors
	Faces     []Face     `json:"faces"`     // the faces, in the order a printed state lists them
	Stickers  []Sticker  `json:"stickers"`  // every Sticker, grouped by face in Faces order
	Pieces    []Piece    `json:"pieces"`    // every Piece, each in its place on the solved Puzzle
	Layers    []Layer    `json:"layers"`    // what a Turn can turn
	Rotations []Rotation `json:"rotations"` // the axes the whole Puzzle can be rotated about
	Moves     []MoveDef  `json:"moves"`     // the Moves, in the order Puzzle.Moves lists them
}

// Color is a Sticker color.
type Color struct {
	Name   string `json:"name"`   // such as "white"
	Letter string `json:"letter"` // the one character that stands for it in a printed state, such as "W"
}

// Face is a side of the Puzzle by position, not color: it is whichever side
// is there now.
type Face struct {
	Name   string `json:"name"`   // such as "U"
	Normal Vec    `json:"normal"` // the unit vector pointing out of it
	Color  string `json:"color"`  // the name of its color on the solved Puzzle
}

// Sticker is one colored surface of a Piece, in its place on the solved
// Puzzle.
type Sticker struct {
	Face     string `json:"face"`     // the name of the face it is on
	Position Vec    `json:"position"` // its center
	Normal   Vec    `json:"normal"`   // the unit vector it faces along
}

// Piece is one of the parts the Puzzle is made of, in its place on the solved
// Puzzle.
type Piece struct {
	Name     string `json:"name"`     // such as "white-green-red corner"
	Position Vec    `json:"position"` // its center
	Stickers []int  `json:"stickers"` // the index of each of its Stickers
}

// Layer is a set of Pieces that turn together about an axis, relative to the
// rest of the Puzzle.
type Layer struct {
	Name   string `json:"name"`   // such as "R"
	Axis   Vec    `json:"axis"`   // the unit vector it turns about
	Angles []int  `json:"angles"` // the angles a Turn of it may take, in degrees clockwise as seen from the tip of Axis
	Pieces []int  `json:"pieces"` // the index of each Piece in it
}

// Rotation is an axis the whole Puzzle can be rotated about.
type Rotation struct {
	Name   string `json:"name"`   // such as "x"
	Axis   Vec    `json:"axis"`   // the unit vector it rotates about
	Angles []int  `json:"angles"` // the angles it may take, in degrees clockwise as seen from the tip of Axis
}

// MoveDef names one Move: a Turn of a Layer, or a Puzzle rotation, by one of
// its angles. Exactly one of Layer and Rotation is set.
type MoveDef struct {
	Name     string `json:"name"`               // the Move in notation, such as "R'"
	Layer    string `json:"layer,omitempty"`    // the name of the Layer it turns
	Rotation string `json:"rotation,omitempty"` // the name of the Puzzle rotation it makes
	Angle    int    `json:"angle"`              // one of the Layer's or rotation's Angles
}
