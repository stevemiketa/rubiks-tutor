// The 3×3's Scramble rules (ADR 0005): the random Turns that start a Session
// of it, generated in the browser.
import type { Move } from '../../engine/index.ts'
import { PUZZLE } from './puzzle.ts'

/** How many Turns a Scramble has. */
const SCRAMBLE_LENGTH = 25

// The outer Layers, by the axis they turn about. Opposite faces share an axis.
const AXES: readonly (readonly string[])[] = [
  ['R', 'L'],
  ['U', 'D'],
  ['F', 'B'],
]
// How far a Turn goes: a quarter clockwise, a half, or a quarter counterclockwise.
const ANGLES: readonly number[] = [90, 180, -90]

const axisOf = (layer: string | undefined): number => AXES.findIndex((faces) => faces.includes(layer ?? ''))

// The Move that turns an outer Layer by an angle.
function turn(layer: string, angle: number): Move {
  const move = PUZZLE.moves.find((m) => m.layer === layer && m.angle === angle)
  if (move === undefined) throw new Error(`3x3: no Move turns ${layer} by ${angle}°`)
  return move
}

/**
 * A new Scramble: 25 random outer-Layer Turns. The same face never turns
 * twice in a row, and no three Turns in a row share an axis (no `R L R`), so
 * no Turn cancels or merges with another. random returns numbers in [0, 1),
 * like Math.random; tests pass a seeded one.
 */
export function generateScramble(random: () => number = Math.random): Move[] {
  const scramble: Move[] = []
  while (scramble.length < SCRAMBLE_LENGTH) {
    const last = scramble.at(-1)?.layer
    const beforeLast = scramble.at(-2)?.layer
    // After two Turns on one axis, the third must turn about another.
    const blockedAxis = last && beforeLast && axisOf(last) === axisOf(beforeLast) ? axisOf(last) : -1
    const faces = AXES.flatMap((faces, axis) => (axis === blockedAxis ? [] : faces)).filter((f) => f !== last)
    scramble.push(turn(pick(faces, random), pick(ANGLES, random)))
  }
  return scramble
}

function pick<T>(items: readonly T[], random: () => number): T {
  const item = items[Math.floor(random() * items.length)]
  if (item === undefined) throw new RangeError('random() must return a number in [0, 1)')
  return item
}
