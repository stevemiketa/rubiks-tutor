import { describe, expect, it } from 'vitest'
import { Cube, stickerAt } from '../cube/index.ts'
import { formatMoves, invert, type Move } from '../engine/index.ts'
import { PUZZLE } from '../puzzles/3x3/index.ts'
import { SPLASH_SCRAMBLE, SPLASH_SOLUTION } from './recording.ts'

// The 3x3's Moves, in its notation.
const isRotation = (move: Move): boolean => move.isRotation

const OUTER = new Set(['R', 'L', 'U', 'D', 'F', 'B'])
const AXIS: Readonly<Record<string, string>> = { R: 'x', L: 'x', U: 'y', D: 'y', F: 'z', B: 'z' }
const axisOf = (m: Move): string => AXIS[m.layer ?? ''] ?? m.name

describe('the splash page recording', () => {
  it('scrambles with outer-layer Turns only, as a Scramble does', () => {
    expect(SPLASH_SCRAMBLE.length).toBeGreaterThanOrEqual(20)
    expect(SPLASH_SCRAMBLE.filter((m) => !OUTER.has(m.layer ?? ''))).toEqual([])
  })

  it('never turns the same face twice in a row, or one axis three times in a row', () => {
    SPLASH_SCRAMBLE.forEach((move, i) => {
      const before = SPLASH_SCRAMBLE[i - 1]
      const twoBefore = SPLASH_SCRAMBLE[i - 2]
      expect(before?.layer, `Turn ${i + 1}`).not.toBe(move.layer)
      if (before && twoBefore) expect([axisOf(twoBefore), axisOf(before)], `Turn ${i + 1}`).not.toEqual([axisOf(move), axisOf(move)])
    })
  })

  it('leaves a solved Cube scrambled', () => {
    expect(PUZZLE.solved.apply(SPLASH_SCRAMBLE).isSolved()).toBe(false)
  })

  it('leaves the scrambled Cube solved, with yellow on top', () => {
    const end = PUZZLE.solved.apply([...SPLASH_SCRAMBLE, ...SPLASH_SOLUTION])
    expect(end.isSolved()).toBe(true)
    expect(Cube.parse(end.toString()).at(stickerAt('U', 1, 1))).toBe('yellow')
  })

  it('ends the moment the Cube is solved', () => {
    const beforeLast = PUZZLE.solved.apply([...SPLASH_SCRAMBLE, ...SPLASH_SOLUTION.slice(0, -1)])
    expect(beforeLast.isSolved()).toBe(false)
  })

  it('solves the Cube rather than playing the scramble backwards', () => {
    const turns = (ms: readonly Move[]) => formatMoves(ms.filter((m) => !isRotation(m)))
    expect(turns(SPLASH_SOLUTION)).not.toBe(formatMoves(invert(SPLASH_SCRAMBLE)))
  })
})
