import { describe, expect, it } from 'vitest'
import { formatMoves, invert, type Move, type State } from '../engine/index.ts'
import { PUZZLE } from '../puzzles/3x3/index.ts'
import { SPLASH_SCRAMBLE, SPLASH_SOLUTION } from './recording.ts'

// The 3×3's Sticker at a row and column of a face: face*9 + row*3 + col, as
// laid out in internal/puzzles/cube3x3/doc.go.
const stickerAt = (face: string, row: number, col: number): number => 'URFDLB'.indexOf(face) * 9 + row * 3 + col

// The name of the color of Sticker s in a 3×3 State, such as 'white'.
const colorAt = (state: State, s: number): string | undefined => PUZZLE.definition.colors[state.colors[s] ?? -1]?.name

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
    expect(colorAt(end, stickerAt('U', 1, 1))).toBe('yellow')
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
