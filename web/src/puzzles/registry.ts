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
import type { Cube, Move } from '../cube/index.ts'
import type { Puzzle } from '../engine/index.ts'
import type { ScrambleRules } from '../session/scramble.ts'
import { CONTROL_OVERRIDES, PUZZLE as CUBE_3X3, generateScramble } from './3x3/index.ts'
import { POCKET_CONTROL_OVERRIDES, applyCornersOnly, generatePocketScramble } from './3x3/pocket.ts'

/** What a Puzzle's module registers for the session. */
export interface PuzzleModule {
  /** The Puzzle's name as the tutor shows it, such as '3×3'. */
  readonly name: string
  /** The Puzzle on the shared engine, from its definition. Its controls are worked out from it. */
  readonly puzzle: Puzzle
  /** How a new Session of it is scrambled. */
  readonly scramble: ScrambleRules
  /** Where its controls differ from the default worked out from its definition and the camera, if anywhere. */
  readonly controlOverrides?: ControlOverrides
  /**
   * How its Moves change the Cube the session holds, if not as Cube.apply
   * makes them. Only the corners-only 2×2 has one, and #63 removes it.
   */
  readonly apply?: (cube: Cube, moves: readonly Move[]) => Cube
}

// The registered Puzzles, in the order the tutor lists them. A Puzzle's id is
// its key here, which for a module of its own is its definition's id.
// Until #62, the 2x2 is the corners-only 2×2, a mode of the 3×3, so its
// definition is the 3×3's.
const MODULES = {
  '3x3': {
    name: '3×3',
    puzzle: CUBE_3X3,
    scramble: generateScramble,
    controlOverrides: CONTROL_OVERRIDES,
  },
  '2x2': {
    name: '2×2',
    puzzle: CUBE_3X3,
    scramble: generatePocketScramble,
    controlOverrides: POCKET_CONTROL_OVERRIDES,
    apply: applyCornersOnly,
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
 * 3×3, so every share link saved before there was a type still opens, and so
 * is one the web doesn't know.
 */
export function puzzleOfType(type: unknown): PuzzleId {
  return isPuzzleId(type) ? type : DEFAULT_PUZZLE
}
