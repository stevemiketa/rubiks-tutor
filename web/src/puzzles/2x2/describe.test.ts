import { describe, expect, it } from 'vitest'
import { describeSticker } from './describe.ts'
import { PUZZLE } from './index.ts'

// The Sticker of the 2x2 on a face at a position, by where it is drawn: x
// right, y up and z toward the front.
function stickerAt(face: string, position: readonly number[]): number {
  const s = PUZZLE.definition.stickers.findIndex(
    (sticker) => sticker.face === face && sticker.position.every((n, i) => n === position[i]),
  )
  if (s < 0) throw new Error(`no Sticker on ${face} at ${position}`)
  return s
}

describe('the 2x2’s Sticker names', () => {
  // The front face as you look at it, the right face as you look at it from
  // the right, so the front is on its left, and the top face from above,
  // with the back at its top edge, as the 3x3's are named.
  it.each([
    ['F', [-0.5, 0.5, 1], 'front face, top-left'],
    ['F', [0.5, 0.5, 1], 'front face, top-right'],
    ['F', [-0.5, -0.5, 1], 'front face, bottom-left'],
    ['F', [0.5, -0.5, 1], 'front face, bottom-right'],
    ['R', [1, 0.5, 0.5], 'right face, top-left'],
    ['R', [1, 0.5, -0.5], 'right face, top-right'],
    ['R', [1, -0.5, 0.5], 'right face, bottom-left'],
    ['R', [1, -0.5, -0.5], 'right face, bottom-right'],
    ['U', [-0.5, 1, -0.5], 'top face, back-left'],
    ['U', [0.5, 1, -0.5], 'top face, back-right'],
    ['U', [-0.5, 1, 0.5], 'top face, front-left'],
    ['U', [0.5, 1, 0.5], 'top face, front-right'],
  ] as const)('names the Sticker on %s at %j "%s"', (face, position, name) => {
    expect(describeSticker(stickerAt(face, position))).toBe(name)
  })
})
