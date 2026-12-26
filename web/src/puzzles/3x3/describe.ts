// How the tutor names the 3×3's Stickers for people (ADR 0005, "Views"),
// such as "front face, top-left" or "top face, center".
import { PUZZLE } from './puzzle.ts'

const { stickers } = PUZZLE.definition

const FACE_NAMES: Readonly<Record<string, string>> = { U: 'top', R: 'right', F: 'front' }

// Positions on a face as laid out in internal/puzzles/cube3x3/doc.go, where
// Sticker s is face*9 + row*3 + col. The top face is laid out with the back
// at its top edge.
const ROWS: Readonly<Record<string, readonly string[]>> = {
  U: ['back', '', 'front'],
  R: ['top', '', 'bottom'],
  F: ['top', '', 'bottom'],
}
const COLUMNS = ['left', '', 'right']

/** Names a Sticker's position for people, such as "front face, top-right". */
export function describeSticker(sticker: number): string {
  const face = stickers[sticker]?.face ?? ''
  const row = ROWS[face]?.[Math.floor((sticker % 9) / 3)] ?? ''
  const col = COLUMNS[sticker % 3] ?? ''
  const where = [row, col].filter(Boolean).join('-') || 'center'
  return `${FACE_NAMES[face] ?? face} face, ${where}`
}
