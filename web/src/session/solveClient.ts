// Asking the server for a Solution: POST /api/solve.
import { formatMoves, type Move } from '../engine/index.ts'
import { DEFAULT_PUZZLE, type PuzzleId } from '../puzzles/registry.ts'
import { parseSolveResponse, type SolveResult } from './solution.ts'

/**
 * Finds the Solution for the Cube a Scramble and a Move history produce on a
 * Puzzle, defaulting to the 3x3. The Puzzle's id is the request's type, so
 * the server solves it with that Puzzle's Method. Rejects if it can't: with a
 * SolveRefused when asking again with the same Moves can't help, and with any
 * other error when it might.
 */
export type Solver = (scramble: readonly Move[], moves: readonly Move[], puzzle?: PuzzleId) => Promise<SolveResult>

/**
 * The server refused a Solve, with an HTTP status that asking again with the
 * same Moves won't change, such as 413 for a Session with more Moves than
 * Solve takes.
 */
export class SolveRefused extends Error {
  /** The HTTP status the server answered with. */
  readonly status: number

  constructor(status: number) {
    super(`POST /api/solve answered ${status}`)
    this.name = 'SolveRefused'
    this.status = status
  }
}

// Client errors that can pass if the request is sent again later.
const RETRYABLE = new Set([408, 429])

/** The Solver the tutor uses: the Go solver, through POST /api/solve. */
export const requestSolve: Solver = async (scramble, moves, puzzle = DEFAULT_PUZZLE) => {
  const response = await fetch('/api/solve', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
      scramble: formatMoves(scramble),
      moves: formatMoves(moves),
      type: puzzle,
    }),
  })
  if (response.status >= 400 && response.status < 500 && !RETRYABLE.has(response.status)) {
    throw new SolveRefused(response.status)
  }
  if (!response.ok) throw new Error(`POST /api/solve answered ${response.status}`)
  return parseSolveResponse(await response.json(), puzzle)
}
