// The 3×3's web module (ADR 0005). Its definition is written once, in Go, in
// internal/puzzles/cube3x3, and go generate writes it as definition.json,
// which this module imports; nothing here repeats its Stickers, Pieces,
// Layers or Moves. Don't edit definition.json: change the Go definition and
// run go generate ./internal/puzzles/gendefs.
//
// This file is the module's model half, which web/src/puzzles/registry.ts
// registers, and no rendering code is reachable from it. Its view, look.ts
// and Notation.tsx, is registered in web/src/puzzles/views.ts.
import { Puzzle } from '../../engine/index.ts'
import definition from './definition.json'

/** The 3×3 on the shared engine. */
export const PUZZLE: Puzzle = new Puzzle(definition)

export { CONTROL_OVERRIDES } from './controls.ts'
export { generateScramble } from './scramble.ts'
