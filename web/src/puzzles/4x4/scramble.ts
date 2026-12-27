// The 4×4's Scramble rules (ADR 0005): the random Turns that start a Session
// of it, generated in the browser.
import type { Move } from '../../engine/index.ts'
import { pick } from '../../session/scramble.ts'
import { PUZZLE } from './puzzle.ts'

/** How many Turns a Scramble has. */
const SCRAMBLE_LENGTH = 40

// The Layers a Scramble turns, by the axis they turn about: the face Turns,
// and a Wide Turn two slabs deep on each axis, which moves the Center blocks
// and splits the Edge pairs as no face Turn does. These are the Moves
// internal/puzzles/cube4x4 lets a shared Snapshot's Scramble hold.
const AXES: readonly (readonly string[])[] = [
  ['R', 'L', 'Rw'],
  ['U', 'D', 'Uw'],
  ['F', 'B', 'Fw'],
]
// How far a Turn goes: a quarter clockwise, a half, or a quarter counterclockwise.
const ANGLES: readonly number[] = [90, 180, -90]

const axisOf = (layer: string | undefined): number => AXES.findIndex((layers) => layers.includes(layer ?? ''))

/**
 * A new Scramble: 40 random Turns of R L U D F B Rw Uw and Fw. The same
 * Layer never turns twice in a row, and no three Turns in a row share an
 * axis, so no Turn cancels or merges with another. random returns numbers in
 * [0, 1), like Math.random; tests pass a seeded one.
 */
export function generateScramble(random: () => number = Math.random): Move[] {
  const scramble: Move[] = []
  while (scramble.length < SCRAMBLE_LENGTH) {
    const last = scramble.at(-1)?.layer
    const beforeLast = scramble.at(-2)?.layer
    // After two Turns on one axis, the third must turn about another.
    const blockedAxis = last && beforeLast && axisOf(last) === axisOf(beforeLast) ? axisOf(last) : -1
    const layers = AXES.flatMap((layers, axis) => (axis === blockedAxis ? [] : layers)).filter((l) => l !== last)
    scramble.push(PUZZLE.turn(pick(layers, random), pick(ANGLES, random)))
  }
  return scramble
}
