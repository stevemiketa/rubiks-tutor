// The 4×4's web module (ADR 0005): the 4×4×4 Cube, taught by Reduction. Its
// definition is written once, in Go, in internal/puzzles/cube4x4, and go
// generate writes it as definition.json, which this module imports; nothing
// here repeats its Stickers, Pieces, Layers or Moves. Don't edit
// definition.json: change the Go definition and run go generate
// ./internal/puzzles/gendefs.
//
// This file is the module's model half, which web/src/puzzles/registry.ts
// registers, and no rendering code is reachable from it. Its view, look.ts,
// Notation.tsx and describe.ts, is registered in web/src/puzzles/views.ts.
export { PUZZLE } from './puzzle.ts'
export { CONTROL_OVERRIDES } from './controls.ts'
export { generateScramble } from './scramble.ts'
