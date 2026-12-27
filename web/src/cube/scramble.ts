// The Scramble rules every Cube shares (ADR 0006): random Turns of a few of
// its Layers, none of which cancels or merges with another. Each Cube's web
// module says which Layers and how many Turns, and keeps its own Scramble
// rules (ADR 0005) as configuration of these. Shared components live
// outside puzzles/, so this names no Puzzle.
import type { Move, Puzzle } from '../engine/index.ts'
import { pick, type ScrambleRules } from '../session/scramble.ts'

// How far a Turn goes: a quarter clockwise, a half, or a quarter counterclockwise.
const ANGLES: readonly number[] = [90, 180, -90]

/** What a Cube's Scrambles turn, and how many times. */
export interface CubeScramble {
  /** The Cube whose Moves the Turns are. */
  readonly puzzle: Puzzle
  /** The Layers a Scramble turns, by name, grouped by the axis they turn about. */
  readonly axes: readonly (readonly string[])[]
  /** How many Turns a Scramble has. */
  readonly length: number
}

/**
 * Scramble rules for a Cube: each Scramble is length random Turns of the
 * Layers in axes, each by any of the three amounts. The same Layer never
 * turns twice in a row, and no three Turns in a row share an axis (no
 * `R L R`), so no Turn cancels or merges with another.
 */
export function cubeScrambleRules({ puzzle, axes, length }: CubeScramble): ScrambleRules {
  const axisOf = (layer: string | undefined): number => axes.findIndex((layers) => layers.includes(layer ?? ''))
  return (random = Math.random) => {
    const scramble: Move[] = []
    while (scramble.length < length) {
      const last = scramble.at(-1)?.layer
      const beforeLast = scramble.at(-2)?.layer
      // After two Turns on one axis, the third must turn about another.
      const blockedAxis = last && beforeLast && axisOf(last) === axisOf(beforeLast) ? axisOf(last) : -1
      const layers = axes.flatMap((layers, axis) => (axis === blockedAxis ? [] : layers)).filter((l) => l !== last)
      scramble.push(puzzle.turn(pick(layers, random), pick(ANGLES, random)))
    }
    return scramble
  }
}
