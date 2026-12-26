// Scrambles: the random Turns that start a Session, generated in the browser.
// Each Puzzle's web module holds its own Scramble rules (ADR 0005), such as
// web/src/puzzles/3x3/scramble.ts; the Tutor plays whichever it is given.
import type { Move } from '../engine/index.ts'

/**
 * A Puzzle's Scramble rules: a new Scramble of the Puzzle's own Moves, from
 * random numbers in [0, 1) like Math.random's, which is the default. Tests
 * pass seeded ones.
 */
export type ScrambleRules = (random?: () => number) => Move[]

/**
 * How long a Scramble takes to play, in ms, however many Turns its Puzzle's
 * rules give it: each Turn takes an equal share.
 */
export const SCRAMBLE_MS = 2000

/**
 * One of items, chosen with random, a number in [0, 1) like Math.random's,
 * for Scramble rules to pick Layers and angles with. Throws a RangeError for
 * no items, or for a random number out of range.
 */
export function pick<T>(items: readonly T[], random: () => number): T {
  const item = items[Math.floor(random() * items.length)]
  if (item === undefined) throw new RangeError('random() must return a number in [0, 1)')
  return item
}
