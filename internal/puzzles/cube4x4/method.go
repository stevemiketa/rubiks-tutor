package cube4x4

import (
	"slices"

	"github.com/stevemiketa/rubiks-tutor/internal/stage"
)

// stageCube is the 4×4 as the Stage library's components see it. Its Stages
// tell where a Piece belongs by the Center blocks, once Reduction has built
// them, and its notes call what a place holds by the 4×4's words: a Center
// block, an Edge pair, a corner.
var stageCube = stage.NewCube(puzzle, stage.ByCenters, stage.Names{Center: "Center block", Edge: "Edge pair", Corner: "corner"})

// method is the 4×4's Reduction Method, in order.
var method = stage.Method{
	stageCube.WhiteCenterBlock("White center block", "Build the white Center block on top."),
	stageCube.YellowCenterBlock("Yellow center block", "Build the yellow Center block on the bottom, opposite white."),
	stageCube.SideCenterBlocks("Side center blocks",
		"Build the other four Center blocks in color-scheme order: with white on top and green in front, red goes on the right."),
	stageCube.EdgePairs("Edge pairs", "Pair up the edges, two of the same colors side by side, until two Edge pairs are left."),
	stageCube.LastTwoEdgePairs("Last two edge pairs", "Pair up the last two Edge pairs together."),
	stageCube.WhiteCross("White cross", "Make a white cross on top, with each Edge pair matching the Center block beside it."),
	stageCube.WhiteCorners("White corners", "Fill in the white corners to finish the first layer."),
	stageCube.MiddleEdges("Middle layer", "Rotate the Cube so white is on the bottom, then place the four middle-layer Edge pairs."),
	stageCube.EdgeFlipParity("Edge-flip parity",
		"If an odd number of the top Edge pairs have yellow facing up, which a 3×3 never has, flip one so the yellow cross can be made."),
	stageCube.YellowCross("Yellow cross", "Make a yellow cross on top."),
	stageCube.YellowFace("Yellow face", "Twist the top corners until the whole top is yellow."),
	stageCube.YellowCorners("Yellow corners", "Move the top corners to their correct spots."),
	stageCube.EdgeSwapParity("Edge-swap parity",
		"If the top Edge pairs need an odd number of swaps to reach their spots, which a 3×3 never does, swap two so the yellow edges can be finished."),
	stageCube.YellowEdges("Yellow edges", "Move the top Edge pairs to their correct spots to finish the Cube."),
}

// Method returns the 4×4's Method (ADR 0001): Reduction, configured from the
// Stage library in internal/stage (ADR 0006). Its Solve takes a State of
// Puzzle().
func Method() stage.Method { return slices.Clone(method) }
