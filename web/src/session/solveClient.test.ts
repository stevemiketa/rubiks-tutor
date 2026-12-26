import { afterEach, describe, expect, it, vi } from 'vitest'
import { type Move } from '../engine/index.ts'
import { PUZZLE as CUBE_2X2 } from '../puzzles/2x2/index.ts'
import { PUZZLE } from '../puzzles/3x3/index.ts'
import { requestSolve } from './solveClient.ts'

// The 3x3's Moves, in its notation.
const parseMoves = (notation: string): Move[] => PUZZLE.parseMoves(notation)

// A fetch that records the request and answers with a solved Solution.
function recordingFetch() {
  const calls: { url: string; body: Record<string, unknown> }[] = []
  const fetch = (url: string, init?: RequestInit) => {
    calls.push({ url, body: JSON.parse(String(init?.body)) })
    return Promise.resolve(Response.json({ solved: true, stages: [] }))
  }
  return { fetch, calls }
}

describe('requestSolve', () => {
  afterEach(() => vi.unstubAllGlobals())

  it('sends the Scramble, the Move history, and the puzzle type to POST /api/solve', async () => {
    const { fetch, calls } = recordingFetch()
    vi.stubGlobal('fetch', fetch)

    await requestSolve(parseMoves('R U'), parseMoves("F'"), '3x3')

    expect(calls).toHaveLength(1)
    expect(calls[0]?.url).toBe('/api/solve')
    expect(calls[0]?.body).toEqual({ scramble: 'R U', moves: "F'", type: '3x3' })
  })

  it('sends type "2x2" for the 2x2', async () => {
    const { fetch, calls } = recordingFetch()
    vi.stubGlobal('fetch', fetch)

    await requestSolve(CUBE_2X2.parseMoves('R U'), [], '2x2')

    expect(calls[0]?.body).toMatchObject({ type: '2x2' })
  })

  it('reads the Solution for the 2x2 in the 2x2’s Moves', async () => {
    const stage = { id: 'yellow-face', name: 'Yellow face', goal: 'Make the top yellow.', notes: [], pieces: [] }
    const sune = { name: 'Sune', notation: "R U R' U R U2 R'", start: 1, length: 7 }
    const answer = { solved: false, stages: [{ ...stage, moves: "x2 R U R' U R U2 R'", algorithms: [sune] }] }
    vi.stubGlobal('fetch', () => Promise.resolve(Response.json(answer)))

    const result = await requestSolve(CUBE_2X2.parseMoves('R U'), [], '2x2')

    expect(result.solved).toBe(false)
    const moves = result.solved ? [] : result.solution.moves
    expect(moves.map((m) => m.name)).toEqual(['x2', 'R', 'U', "R'", 'U', 'R', 'U2', "R'"])
    expect(moves.every((m) => m.puzzle === CUBE_2X2)).toBe(true)
  })

  it('sends type "3x3" when no puzzle is given, so the default is the 3x3', async () => {
    const { fetch, calls } = recordingFetch()
    vi.stubGlobal('fetch', fetch)

    await requestSolve(parseMoves('R'), [])

    expect(calls[0]?.body).toMatchObject({ type: '3x3' })
  })
})
