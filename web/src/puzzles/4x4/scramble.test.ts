import { describe, expect, it } from 'vitest'
import { formatMoves, type Move } from '../../engine/index.ts'
import { PUZZLE } from './puzzle.ts'
import { generateScramble } from './scramble.ts'

// The axis each Layer a 4x4 Scramble turns is on.
const AXIS: Readonly<Record<string, string>> = { R: 'x', L: 'x', Rw: 'x', U: 'y', D: 'y', Uw: 'y', F: 'z', B: 'z', Fw: 'z' }

// A seeded source of random numbers in [0, 1) (mulberry32), so a failing
// Scramble can be reproduced from its seed.
function seeded(seed: number): () => number {
  let a = seed >>> 0
  return () => {
    a = (a + 0x6d2b79f5) >>> 0
    let t = a
    t = Math.imul(t ^ (t >>> 15), t | 1)
    t ^= t + Math.imul(t ^ (t >>> 7), t | 61)
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296
  }
}

// Every way a Scramble breaks the 4x4's rules (#67), as readable messages.
function brokenRules(scramble: readonly Move[]): string[] {
  const broken: string[] = []
  if (scramble.length !== 40) broken.push(`has ${scramble.length} Turns, not 40`)
  scramble.forEach((move, i) => {
    if (move.puzzle !== PUZZLE) broken.push(`Turn ${i + 1} (${move.name}) isn't a Move of the 4x4`)
    const axis = AXIS[move.layer ?? '']
    if (axis === undefined) broken.push(`Turn ${i + 1} (${move.name}) doesn't turn R, L, U, D, F, B, Rw, Uw or Fw`)
    const previous = scramble[i - 1]
    if (previous?.layer === move.layer) broken.push(`Turns ${i} and ${i + 1} turn the same Layer`)
    const before = scramble[i - 2]
    if (previous && before && AXIS[before.layer ?? ''] === axis && AXIS[previous.layer ?? ''] === axis)
      broken.push(`Turns ${i - 1} to ${i + 1} share an axis`)
  })
  return broken
}

describe('the 4x4’s Scramble rules', () => {
  it('make 40 Turns of R L U D F B Rw Uw Fw, never the same Layer twice in a row or three on one axis', () => {
    for (let seed = 1; seed <= 2000; seed++) {
      const scramble = generateScramble(seeded(seed))
      expect(brokenRules(scramble), `seed ${seed}: ${formatMoves(scramble)}`).toEqual([])
    }
  })

  it('keep to the rules with the browser’s own random numbers', () => {
    for (let i = 0; i < 500; i++) {
      const scramble = generateScramble()
      expect(brokenRules(scramble), formatMoves(scramble)).toEqual([])
    }
  })

  it('use every one of those Layers and every amount of Turn', () => {
    const seen = new Set<string>()
    for (let seed = 1; seed <= 50; seed++) for (const move of generateScramble(seeded(seed))) seen.add(move.name)
    const layers = ['R', 'L', 'U', 'D', 'F', 'B', 'Rw', 'Uw', 'Fw']
    expect([...seen].sort()).toEqual(layers.flatMap((l) => [l, `${l}'`, `${l}2`]).sort())
  })

  it('never leave the 4x4 solved', () => {
    for (let seed = 1; seed <= 500; seed++) {
      const scramble = generateScramble(seeded(seed))
      expect(PUZZLE.solved.apply(scramble).isSolved(), `seed ${seed}: ${formatMoves(scramble)}`).toBe(false)
    }
  })

  it('make a different Scramble each time they are asked', () => {
    const scrambles = new Set(Array.from({ length: 20 }, () => formatMoves(generateScramble())))
    expect(scrambles.size).toBe(20)
  })

  it('make the same Scramble from the same random numbers', () => {
    expect(formatMoves(generateScramble(seeded(42)))).toBe(formatMoves(generateScramble(seeded(42))))
  })
})
