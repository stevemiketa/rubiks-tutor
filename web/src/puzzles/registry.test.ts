import { describe, expect, it } from 'vitest'
import { formatMoves } from '../engine/index.ts'
import { DEFAULT_PUZZLE, PUZZLE_IDS, isPuzzleId, puzzleOf, puzzleOfType } from './registry.ts'

// mulberry32: a small seeded generator, so a failing Scramble can be replayed.
function seeded(seed: number): () => number {
  let a = seed
  return () => {
    a = (a + 0x6d2b79f5) | 0
    let t = Math.imul(a ^ (a >>> 15), 1 | a)
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296
  }
}

describe('the Puzzle registry', () => {
  it('registers the 3×3, the 2×2 and then the 4×4, by the ids the wire, the routes and saved Sessions use', () => {
    expect(PUZZLE_IDS).toEqual(['3x3', '2x2', '4x4'])
  })

  it('opens the 3×3 by default', () => {
    expect(DEFAULT_PUZZLE).toBe('3x3')
  })

  it('names each Puzzle the way the tutor shows it', () => {
    expect(PUZZLE_IDS.map((id) => puzzleOf(id).name)).toEqual(['3×3', '2×2', '4×4'])
  })

  it('gives the 3×3 the 3×3’s definition', () => {
    expect(puzzleOf('3x3').puzzle.id).toBe('3x3')
  })

  it('gives the 2×2 its own definition: eight Pieces and 24 Stickers', () => {
    const { puzzle } = puzzleOf('2x2')
    expect(puzzle.id).toBe('2x2')
    expect(puzzle.definition.pieces).toHaveLength(8)
    expect(puzzle.definition.stickers).toHaveLength(24)
  })

  it('gives the 4×4 its own definition: 56 Pieces and 96 Stickers', () => {
    const { puzzle } = puzzleOf('4x4')
    expect(puzzle.id).toBe('4x4')
    expect(puzzle.definition.pieces).toHaveLength(56)
    expect(puzzle.definition.stickers).toHaveLength(96)
  })

  it.each(PUZZLE_IDS)('registers the %s under its definition’s id', (id) => {
    expect(puzzleOf(id).puzzle.id).toBe(id)
  })

  it.each(['3x3', '2x2', '4x4'])('knows %s as a Puzzle id', (id) => {
    expect(isPuzzleId(id)).toBe(true)
  })

  // 'cube' and 'pocket' were the web's ids before there was one id per Puzzle.
  it.each(['cube', 'pocket', '', '3X3', 'constructor', '__proto__', undefined, null, 3])(
    'knows %s as no Puzzle id',
    (value) => {
      expect(isPuzzleId(value)).toBe(false)
    },
  )

  it('reads a wire type as the Puzzle it names, and a missing one as the 3×3', () => {
    expect(puzzleOfType('3x3')).toBe('3x3')
    expect(puzzleOfType('2x2')).toBe('2x2')
    expect(puzzleOfType('4x4')).toBe('4x4')
    expect(puzzleOfType(undefined)).toBe('3x3')
  })

  // As in Go, only a missing type means the 3×3: a type the web doesn't
  // know is unreadable, like a Snapshot with notation it can't parse.
  it.each(['no-such-puzzle', 'cube', 'pocket', '', null, 3])('reads the wire type %s, which names no Puzzle, as an error', (type) => {
    expect(() => puzzleOfType(type)).toThrow(TypeError)
  })

  it.each(PUZZLE_IDS)('scrambles the %s with Moves it can make', (id) => {
    const { puzzle, scramble } = puzzleOf(id)
    for (let seed = 1; seed <= 50; seed++) {
      const notation = formatMoves(scramble(seeded(seed)))
      expect(() => puzzle.parseMoves(notation), `seed ${seed}: ${notation}`).not.toThrow()
    }
  })
})
