import { describe, expect, it } from 'vitest'
import { formatMoves, type Move } from '../../engine/index.ts'
import { PUZZLE } from './index.ts'
import { generateScramble } from './scramble.ts'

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

// The Layers a 2x2 Scramble turns: one on each axis.
const LAYERS = new Set(['R', 'U', 'F'])

// Every way a Scramble breaks the 2x2's rules, as readable messages.
function brokenRules(scramble: readonly Move[]): string[] {
  const broken: string[] = []
  if (scramble.length !== 11) broken.push(`has ${scramble.length} Turns, not 11`)
  scramble.forEach((move, i) => {
    if (move.puzzle !== PUZZLE) broken.push(`Turn ${i + 1} (${move.name}) isn't a Move of the 2x2`)
    if (!LAYERS.has(move.layer ?? '')) broken.push(`Turn ${i + 1} (${move.name}) doesn't turn R, U or F`)
    if (scramble[i - 1]?.layer === move.layer) broken.push(`Turns ${i} and ${i + 1} turn the same Layer`)
  })
  return broken
}

describe('the 2x2’s Scramble rules', () => {
  it('make 11 Turns of R, U and F, never the same Layer twice in a row', () => {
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
    expect([...seen].sort()).toEqual(['F', "F'", 'F2', 'R', "R'", 'R2', 'U', "U'", 'U2'].sort())
  })

  it('never leave the 2x2 solved', () => {
    for (let seed = 1; seed <= 2000; seed++) {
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

  it('refuse random numbers outside [0, 1)', () => {
    expect(() => generateScramble(() => 1)).toThrow(RangeError)
  })
})
