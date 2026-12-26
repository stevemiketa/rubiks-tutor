// The 2×2's Scramble rules (ADR 0005): the random Turns that start a Session
// of it, generated in the browser.
import type { Move } from '../../engine/index.ts'
import { PUZZLE } from './puzzle.ts'

/**
 * How many Turns a Scramble has: 11, the most any position of the 2×2 needs,
 * counting a half Turn as one.
 */
const SCRAMBLE_LENGTH = 11

// The Layers a Scramble turns, one on each axis. A 2×2 has no middle Layer,
// so turning a Layer and the one opposite it differ only by a Puzzle
// rotation, and these three reach every position, as the 2×2 Scrambles of
// competitions do.
const LAYERS: readonly string[] = ['R', 'U', 'F']

// Every Turn of each of those Layers: a quarter clockwise, a half, or a quarter counterclockwise.
const TURNS: ReadonlyMap<string, readonly Move[]> = new Map(
  LAYERS.map((layer) => [layer, [90, 180, -90].map((angle) => turn(layer, angle))]),
)

function turn(layer: string, angle: number): Move {
  const move = PUZZLE.moves.find((m) => m.layer === layer && m.angle === angle)
  if (move === undefined) throw new Error(`2x2: no Move turns ${layer} by ${angle}°`)
  return move
}

/**
 * A new Scramble: 11 random Turns of the right, top and front Layers. The
 * same Layer never turns twice in a row, so no Turn cancels or merges with
 * the one before it. random returns numbers in [0, 1), like Math.random;
 * tests pass a seeded one.
 */
export function generateScramble(random: () => number = Math.random): Move[] {
  const scramble: Move[] = []
  while (scramble.length < SCRAMBLE_LENGTH) {
    const last = scramble.at(-1)?.layer
    const layer = pick(
      LAYERS.filter((l) => l !== last),
      random,
    )
    scramble.push(pick(TURNS.get(layer) ?? [], random))
  }
  return scramble
}

function pick<T>(items: readonly T[], random: () => number): T {
  const item = items[Math.floor(random() * items.length)]
  if (item === undefined) throw new RangeError('random() must return a number in [0, 1)')
  return item
}
