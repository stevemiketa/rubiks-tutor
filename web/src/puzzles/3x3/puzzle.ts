// The 3×3 on the shared engine, from its definition (ADR 0005). It has its
// own file so the rest of the module can build on it without a cycle through
// index.ts.
import { Puzzle } from '../../engine/index.ts'
import definition from './definition.json'

/** The 3×3 on the shared engine. */
export const PUZZLE: Puzzle = new Puzzle(definition)
