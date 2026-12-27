// How the 3×3 is drawn (ADR 0005, "Views"): the Cube visuals every Cube
// shares (web/src/cube/), with its Pieces on a grid of unit spacing, in the
// 3D view and in the still picture. The shared scene does the rest from the
// definition.
import { SHADE, STICKER_SIZE, pieceBody, stickerShapes } from '../../cube/look.ts'
import { add, scale } from '../../engine/index.ts'
import type { Look, PictureShapes, Shapes } from '../../scene/look.ts'
import { square } from '../../scene/shapes.ts'
import { PUZZLE } from './index.ts'

const { definition } = PUZZLE

/** The 3D view's shapes: each Piece where the definition has it, on the grid, with its Stickers. */
function shapes(): Shapes {
  const body = pieceBody()
  return {
    pieces: definition.pieces.map(({ position }) => ({ body, position, scale: 1 })),
    stickers: stickerShapes(definition.stickers),
  }
}

// The still picture: each side 3 Pieces wide, trimmed a little to leave an
// edge, and each Sticker a square on the Cube's surface, half a cell proud of
// its Piece's center.
const PICTURE: PictureShapes = {
  sides: definition.faces.map(({ name, normal }) => ({
    name,
    corners: square(scale(normal, 1.5), normal, 2.96),
    normal,
    shade: SHADE[name] ?? 0,
  })),
  stickers: definition.pieces.flatMap((piece) =>
    piece.stickers.map((sticker) => {
      const { normal } = definition.stickers[sticker] ?? { normal: [0, 0, 1] }
      return { sticker, corners: square(add(piece.position, scale(normal, 0.5)), normal, STICKER_SIZE), normal }
    }),
  ),
}

/** How the 3×3 is drawn. */
export const LOOK: Look = {
  puzzle: PUZZLE,
  shapes,
  picture: PICTURE,
}
