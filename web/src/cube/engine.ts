// The 3×3's Stickers, Pieces, Layers and Moves come from its definition, on
// the shared engine (ADR 0005). This file translates between this model's
// types and the engine's, as internal/cube/engine.go does in Go: a Cube's
// colors and Stickers are the definition's color and Sticker indexes, and
// each Move is the engine Move that turns its Letter's Layer or Puzzle
// rotation by its Amount.
import type { Move as EngineMove } from '../engine/index.ts'
import { PUZZLE } from '../puzzles/3x3/index.ts'
import type { Amount, Letter, Move } from './notation.ts'

export { PUZZLE }

// The Amount for each angle the 3×3 turns by: a quarter Turn clockwise is
// 90°, counterclockwise -90°, and a half Turn 180°.
const AMOUNT_OF_ANGLE: ReadonlyMap<number, Amount> = new Map([
  [90, 1],
  [-90, -1],
  [180, 2],
])

const key = (letter: string, amount: number): string => `${letter} ${amount}`

const fromEngineMoves = new Map<EngineMove, Move>()
const toEngineMoves = new Map<string, EngineMove>()
for (const em of PUZZLE.moves) {
  const amount = AMOUNT_OF_ANGLE.get(em.angle)
  if (amount === undefined) throw new Error(`cube: the 3×3's Move ${em.name} turns by ${em.angle}°, which is no Amount`)
  // The Letter is checked in notation.ts, which holds the Letters.
  const move: Move = Object.freeze({ letter: (em.layer ?? em.rotation) as Letter, amount })
  fromEngineMoves.set(em, move)
  toEngineMoves.set(key(move.letter, amount), em)
}

/** The engine Move a Move is. Throws a RangeError for an invalid Move. */
export function toEngine(move: Move): EngineMove {
  const em = toEngineMoves.get(key(move.letter, move.amount))
  if (em === undefined) throw new RangeError(`invalid Move ${JSON.stringify(move)}`)
  return em
}

/** The Move an engine Move of the 3×3 is. */
export function fromEngine(em: EngineMove): Move {
  const move = fromEngineMoves.get(em)
  if (move === undefined) throw new RangeError(`cube: ${em.name} is not a Move of the 3×3`)
  return move
}
