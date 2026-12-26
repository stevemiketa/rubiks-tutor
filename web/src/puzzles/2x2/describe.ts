// How the tutor names the 2×2's Stickers for people (ADR 0005, "Views"),
// such as "front face, top-left", the way the 3×3 names its corners.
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

// Sticker s is face*4 + row*2 + col, each face read as laid out in
// internal/puzzles/cube2x2/doc.go: the sides seen from outside with the top
// at their top edge, the top face from above with the back at its top edge,
// and the bottom face from below with the front at its top edge.
const ROWS: Readonly<Record<string, readonly string[]>> = { U: ['back', 'front'], D: ['front', 'back'] }
const SIDE_ROWS = ['top', 'bottom']
const COLUMNS = ['left', 'right']

/** Names a Sticker's position for people, such as "front face, top-right". */
export function describeSticker(sticker: number): string {
  const face = stickers[sticker]?.face ?? ''
  const row = (ROWS[face] ?? SIDE_ROWS)[Math.floor((sticker % 4) / 2)] ?? ''
  const col = COLUMNS[sticker % 2] ?? ''
  return `${FACE_NAMES[face] ?? face} face, ${row}-${col}`
}
