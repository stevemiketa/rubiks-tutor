# Methods are configuration over a library of Stage components

Each Puzzle's Method is an ordered list of Stage components from a library that knows no particular Puzzle, each one configured by the Puzzle. The library works out a Puzzle's places (its Slots grouped by the faces they touch), its layers and its Moves from the definition, so no component reads coordinates or Slot names. A component owns its steps, its Algorithms and its notes, because its steps work only if its Algorithms do exactly what they do. A Puzzle configures only what really differs between Puzzles: its Puzzle on the engine, where each side's color comes from (the centers on the 3×3, the Center blocks on the 4×4, the frame round a white corner on the 2×2), what it calls the Pieces a place holds, each Stage's name and goal, and its list of Stages. We decided this while adding the 4×4, whose Reduction ends with the same Stages as the 3×3, and whose places can hold several Pieces: an Edge pair, or a Center block.

This sharpens ADR 0005's module boundary: Puzzles share components, never each other's modules. Code that more than one Puzzle uses lives outside `internal/puzzles/` and `web/src/puzzles/`, in the engine, `internal/cube`, the Stage library, `web/src/cube/` and the scene. A test in each language fails if a Puzzle's module imports another Puzzle's. Where no component fits, each Puzzle keeps its own copy of the logic.

## Considered Options

- **Running the 3×3's Stages on a 3×3 copy of a reduced 4×4.** Once its Center blocks and Edge pairs are built, a 4×4 reads as a 3×3, so this would have reused the 3×3's Method unchanged. Rejected because it makes one Puzzle depend on another's module, the coupling ADR 0005 was written to stop.
- **Copying the Stages into each Puzzle's module**, as the 2×2 first copied the 3×3's. Rejected because the copies drift, and the 3×3, 2×2 and 4×4 would each have had their own.

## Consequences

- Moving the 3×3 and 2×2 onto the library must change none of their Solutions. Golden Solutions recorded before the move check that every Move, note, Algorithm and Piece stays the same.
- A component only one Puzzle uses so far, such as the 4×4's Center blocks, still lives in the library, so that every Method has the same shape.
