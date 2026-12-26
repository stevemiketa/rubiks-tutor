// The 2×2's web module (ADR 0005): the 2×2×2 Cube, eight corner Pieces and
// no edges or centers. Its definition is written once, in Go, in
// internal/puzzles/cube2x2, and go generate writes it as definition.json,
// which this module imports; nothing here repeats its Stickers, Pieces,
// Layers or Moves. Don't edit definition.json: change the Go definition and
// run go generate ./internal/puzzles/gendefs.
//
// This file is the module's model half, which web/src/puzzles/registry.ts
// registers, and no rendering code is reachable from it. Its view, look.ts,
// Notation.tsx and describe.ts, is registered in web/src/puzzles/views.ts.
export { PUZZLE } from './puzzle.ts'
export { CONTROL_OVERRIDES } from './controls.ts'
export { generateScramble } from './scramble.ts'
