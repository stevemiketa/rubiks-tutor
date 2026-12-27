import { describe, expect, it } from 'vitest'
import { describeSticker } from './describe.ts'
import { PUZZLE } from './puzzle.ts'

const { stickers } = PUZZLE.definition

// The Sticker of the 4x4 on a face at a position, by where it is drawn: x
// right, y up and z toward the front.
function stickerAt(face: string, position: readonly number[]): number {
  const s = stickers.findIndex((sticker) => sticker.face === face && sticker.position.every((n, i) => n === position[i]))
  if (s < 0) throw new Error(`no Sticker on ${face} at ${position}`)
  return s
}

// Each face as you look at it, as the 2x2's are read: the sides from outside
// with the top at their top edge, the top face from above with the back at
// its top edge, and the bottom face from below with the front at its top
// edge. Each gives its name, and which way its rows run down and its columns
// run right, in the Puzzle's space.
const SEEN: Readonly<Record<string, { name: string; right: readonly number[]; down: readonly number[] }>> = {
  U: { name: 'top', right: [1, 0, 0], down: [0, 0, 1] },
  R: { name: 'right', right: [0, 0, -1], down: [0, -1, 0] },
  F: { name: 'front', right: [1, 0, 0], down: [0, -1, 0] },
  D: { name: 'bottom', right: [1, 0, 0], down: [0, 0, -1] },
  L: { name: 'left', right: [0, 0, 1], down: [0, -1, 0] },
  B: { name: 'back', right: [-1, 0, 0], down: [0, -1, 0] },
}

const dot = (a: readonly number[], b: readonly number[]): number => a.reduce((sum, n, i) => sum + n * (b[i] ?? 0), 0)

describe('the 4x4’s Sticker names', () => {
  it.each([
    ['F', [0.5, 0.5, 2], 'front face, row 2, column 3'],
    ['F', [-1.5, 1.5, 2], 'front face, row 1, column 1'],
    ['F', [1.5, -1.5, 2], 'front face, row 4, column 4'],
    ['R', [2, 1.5, 1.5], 'right face, row 1, column 1'],
    ['R', [2, -0.5, -1.5], 'right face, row 3, column 4'],
    ['U', [-1.5, 2, -1.5], 'top face, row 1, column 1'],
    ['U', [0.5, 2, 1.5], 'top face, row 4, column 3'],
    ['D', [-1.5, -2, 1.5], 'bottom face, row 1, column 1'],
    ['L', [-2, 1.5, -1.5], 'left face, row 1, column 1'],
    ['B', [1.5, 1.5, -2], 'back face, row 1, column 1'],
  ] as const)('names the Sticker on %s at %j "%s"', (face, position, name) => {
    expect(describeSticker(stickerAt(face, position))).toBe(name)
  })

  it('names all 96 Stickers by where they are on their face, each name once', () => {
    const names = stickers.map((sticker, s) => {
      const seen = SEEN[sticker.face]!
      const row = dot(sticker.position, seen.down) + 2.5
      const col = dot(sticker.position, seen.right) + 2.5
      expect(describeSticker(s), `Sticker ${s} at ${sticker.position}`).toBe(`${seen.name} face, row ${row}, column ${col}`)
      return describeSticker(s)
    })
    expect(new Set(names).size).toBe(96)
  })
})
