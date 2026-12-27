// How the tutor names the 4×4's Stickers for people (ADR 0005, "Views"),
// such as "front face, row 2, column 3". With four Stickers to a row, a row
// and column number say where one is more plainly than words would.
import { PUZZLE } from './puzzle.ts'

const { stickers } = PUZZLE.definition

const FACE_NAMES: Readonly<Record<string, string>> = {
  U: 'top',
  R: 'right',
  F: 'front',
  D: 'bottom',
  L: 'left',
  B: 'back',
}

/**
 * Names a Sticker's position for people, such as "front face, row 2, column
 * 3". Sticker s is face*16 + row*4 + col, each face read as laid out in
 * internal/puzzles/cube4x4/doc.go, as the 2×2's are: the sides seen from
 * outside with the top at their top edge, the top face from above with the
 * back at its top edge, and the bottom face from below with the front at its
 * top edge. Rows count down from that top edge and columns from the left,
 * from 1.
 */
export function describeSticker(sticker: number): string {
  const face = stickers[sticker]?.face ?? ''
  const row = Math.floor((sticker % 16) / 4) + 1
  const col = (sticker % 4) + 1
  return `${FACE_NAMES[face] ?? face} face, row ${row}, column ${col}`
}
