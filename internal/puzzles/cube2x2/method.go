package cube2x2

import (
	"slices"

	"github.com/stevemiketa/rubiks-tutor/internal/stage"
)

// stageCube is the 2×2 as the Stage library's components see it. A 2×2 has
// no centers to say where a Piece belongs, so its Stages say it with the
// frame round a white corner: the white corners Stage builds the white layer
// round the corner that takes the fewest Moves, and the later Stages read
// where each Piece belongs off the white layer it leaves.
var stageCube = stage.NewCube(puzzle, stage.ByAnchorCorner("white"), stage.Names{Corner: "corner"})

// method is the 2×2's beginner's layer-by-layer Method, in order.
var method = stage.Method{
	stageCube.WhiteCorners("White corners", "Fill in the white corners to finish the first layer."),
	stageCube.YellowFace("Yellow face", "Twist the top corners until the whole top is yellow."),
	stageCube.YellowCorners("Yellow corners", "Move the top corners to their correct spots."),
}

// Method returns the 2×2's Method (ADR 0001): the beginner's layer-by-layer
// Method in three Stages, configured from the Stage library in
// internal/stage (ADR 0006). Its Solve takes a State of Puzzle().
func Method() stage.Method { return slices.Clone(method) }
