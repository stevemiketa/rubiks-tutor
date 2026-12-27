// The Puzzles the web knows, by id (ADR 0005, "Registries"), as
// internal/puzzles does in Go. One id names a Puzzle everywhere: in code, in
// the type of a solve request and a Snapshot, in the route /app/<id> and in a
// saved Session. Code outside a Puzzle's own module reaches the Puzzle
// through here and never checks which one it is handling.
//
// This is the model's half of each Puzzle's module: what the session needs,
// with no rendering code. Its view, the Look and the notation sheet, is in
// views.ts, so the session never loads three.js or React.
import type { ControlOverrides } from '../controls/index.ts'
import type { Puzzle } from '../engine/index.ts'
import type { ScrambleRules } from '../session/scramble.ts'
import {
  CONTROL_OVERRIDES as CONTROLS_2X2,
  PUZZLE as CUBE_2X2,
  generateScramble as scramble2x2,
} from './2x2/index.ts'
import {
  CONTROL_OVERRIDES as CONTROLS_3X3,
  PUZZLE as CUBE_3X3,
  generateScramble as scramble3x3,
} from './3x3/index.ts'
import {
  CONTROL_OVERRIDES as CONTROLS_4X4,
  PUZZLE as CUBE_4X4,
  generateScramble as scramble4x4,
} from './4x4/index.ts'

/** What a Puzzle's module registers for the session. */
export interface PuzzleModule {
  /** The Puzzle's name as the tutor shows it, such as '3×3'. */
  readonly name: string
  /** The Puzzle on the shared engine, from its definition. Its controls are worked out from it. */
  readonly puzzle: Puzzle
  /** How a new Session of it is scrambled, with Moves of puzzle. */
  readonly scramble: ScrambleRules
  /** Where its controls differ from the default worked out from its definition and the camera, if anywhere. */
  readonly controlOverrides?: ControlOverrides
}

// The registered Puzzles, in the order the tutor lists them. A Puzzle's id is
// its key here, which is its definition's id.
const MODULES = {
  '3x3': {
    name: '3×3',
    puzzle: CUBE_3X3,
    scramble: scramble3x3,
    controlOverrides: CONTROLS_3X3,
  },
  '2x2': {
    name: '2×2',
    puzzle: CUBE_2X2,
    scramble: scramble2x2,
    controlOverrides: CONTROLS_2X2,
  },
  '4x4': {
    name: '4×4',
    puzzle: CUBE_4X4,
    scramble: scramble4x4,
    controlOverrides: CONTROLS_4X4,
  },
} as const satisfies Readonly<Record<string, PuzzleModule>>

/** A registered Puzzle's id, such as '3x3'. */
export type PuzzleId = keyof typeof MODULES

/** Every registered Puzzle's id, in the order the tutor lists them. */
export const PUZZLE_IDS: readonly PuzzleId[] = Object.freeze(Object.keys(MODULES) as PuzzleId[])

/** The Puzzle /app opens, and the one a solve request or Snapshot with no type means: the 3×3. */
export const DEFAULT_PUZZLE: PuzzleId = '3x3'

/** Whether a value is a registered Puzzle's id, for reading one back from a route or saved data. */
export function isPuzzleId(value: unknown): value is PuzzleId {
  return typeof value === 'string' && Object.hasOwn(MODULES, value)
}

/** The module a registered Puzzle registers. */
export function puzzleOf(id: PuzzleId): PuzzleModule {
  return MODULES[id]
}

/**
 * The Puzzle a solve request's or Snapshot's type names. A missing one is the
 * 3×3, so every share link saved before there was a type still opens. Throws
 * a TypeError for a type that names no registered Puzzle, as the server
 * rejects one, so a caller treats it like a Snapshot it can't read.
 */
export function puzzleOfType(type: unknown): PuzzleId {
  if (type === undefined) return DEFAULT_PUZZLE
  if (!isPuzzleId(type)) throw new TypeError(`the type ${JSON.stringify(type)} names no Puzzle`)
  return type
}
