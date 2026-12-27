package cube3x3

import (
	"slices"

	"github.com/stevemiketa/rubiks-tutor/internal/stage"
)

// stageCube is the 3×3 as the Stage library's components see it. Its Stages
// tell where a Piece belongs by the centers, so their notes hold whichever
// way the Cube faces, and its notes call each Piece by its kind, as its
// Piece names do.
var stageCube = stage.NewCube(puzzle, stage.ByCenters, stage.Names{Center: "center", Edge: "edge", Corner: "corner"})

// method is the 3×3's beginner's layer-by-layer Method, in order.
var method = stage.Method{
	stageCube.WhiteCross("White cross", "Make a white cross on top, with each edge matching the center beside it."),
	stageCube.WhiteCorners("White corners", "Fill in the white corners to finish the first layer."),
	stageCube.MiddleEdges("Middle layer", "Rotate the Cube so white is on the bottom, then place the four middle-layer edges."),
	stageCube.YellowCross("Yellow cross", "Make a yellow cross on top."),
	stageCube.YellowFace("Yellow face", "Twist the top corners until the whole top is yellow."),
	stageCube.YellowCorners("Yellow corners", "Move the top corners to their correct spots."),
	stageCube.YellowEdges("Yellow edges", "Move the top edges to their correct spots to finish the Cube."),
}

// Method returns the 3×3's Method (ADR 0001): the beginner's layer-by-layer
// Method in seven Stages, configured from the Stage library in
// internal/stage (ADR 0006). Its Solve takes a State of Puzzle().
func Method() stage.Method { return slices.Clone(method) }
