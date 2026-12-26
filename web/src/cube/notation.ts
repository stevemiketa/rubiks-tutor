// Move notation: outer Layers R L U D F B, middle Layers M E S, Cube
// rotations x y z, each with an optional suffix: ' for counterclockwise or 2
// for a half Turn. The names come from the 3×3's definition, and parsing and
// printing go through the shared engine, as in internal/cube/move.go.
import { ParseError, formatMoves as formatEngineMoves } from '../engine/index.ts'
import { PUZZLE, fromEngine, toEngine } from './engine.ts'

export { ParseError }

/** What a Move turns: an outer Layer, a middle Layer, or the whole Cube. */
export type Letter = 'R' | 'L' | 'U' | 'D' | 'F' | 'B' | 'M' | 'E' | 'S' | 'x' | 'y' | 'z'

/** Every Letter, in notation order. */
export const LETTERS: readonly Letter[] = ['R', 'L', 'U', 'D', 'F', 'B', 'M', 'E', 'S', 'x', 'y', 'z']

/**
 * How far a Move turns, in quarter turns clockwise as seen looking at the
 * Layer's face (for M, E and S: the face of L, D and F; for x, y and z: the
 * face of R, U and F). 1 is no suffix, 2 is suffix 2, -1 is suffix '.
 */
export type Amount = 1 | 2 | -1

/** A single Turn or Cube rotation. */
export interface Move {
  readonly letter: Letter
  readonly amount: Amount
}

// The Letters are the 3×3's Layers, then its Puzzle rotations, and each turns
// by every Amount.
{
  const { layers, rotations } = PUZZLE.definition
  const names = [...layers, ...rotations].map((l) => l.name)
  if (names.join(' ') !== LETTERS.join(' ')) throw new Error(`cube: the 3×3's Layers and rotations are ${names}`)
  for (const letter of LETTERS) for (const amount of [1, -1, 2] as const) toEngine({ letter, amount })
}

/** Parses one Move token, such as R, M' or x2. Throws a ParseError. */
export function parseMove(token: string): Move {
  return fromEngine(PUZZLE.parseMove(token))
}

/**
 * Parses a whitespace-separated Move sequence, such as "R U R' U'". An empty
 * or all-whitespace string is an empty sequence. Wide Turns (r, Rw) and
 * anything else outside the notation throw a ParseError for the first
 * invalid token.
 */
export function parseMoves(notation: string): Move[] {
  return PUZZLE.parseMoves(notation).map(fromEngine)
}

/** The Move that undoes a Move: R' for R, R for R', and R2 for R2. */
export function inverse(move: Move): Move {
  return fromEngine(toEngine(move).inverse)
}

/** The sequence that undoes a sequence: each Move inverted, in reverse order. */
export function invert(moves: readonly Move[]): Move[] {
  return moves.map(inverse).reverse()
}

/** Whether a Move is a Cube rotation (x, y or z) rather than a Turn. */
export function isRotation(move: Move): boolean {
  return toEngine(move).isRotation
}

/** Prints a Move in standard notation, such as R, R' or R2. */
export function formatMove(move: Move): string {
  return toEngine(move).name
}

/** Prints a Move sequence in standard notation, separated by single spaces. */
export function formatMoves(moves: readonly Move[]): string {
  return formatEngineMoves(moves.map(toEngine))
}
