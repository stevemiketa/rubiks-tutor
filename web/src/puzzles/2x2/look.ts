// How the 2×2 is drawn (ADR 0005, "Views"): a true 2×2×2 in the Cube visuals
// every Cube shares (web/src/cube/), its eight Pieces meeting at the center,
// in the 3D view and in the still picture. The shared scene does the rest
// from the definition.
import { SHADE, STICKER_SIZE, pieceBody, stickerShapes } from '../../cube/look.ts'
import { scale } from '../../engine/index.ts'
import type { Look, PictureShapes, Shapes } from '../../scene/look.ts'
import { square } from '../../scene/shapes.ts'
import { PUZZLE } from './index.ts'

const { definition } = PUZZLE

// The definition's 2×2 is two units across, with its faces one unit from the
// center; the 3×3's faces are 1.5 from its center. Drawn half as big again,
// the 2×2 reads as the same size as the 3×3 from the fixed camera.
const SCALE = 1.5

/** The 3D view's shapes: each Piece where the definition has it, scaled up, with its Stickers. */
function shapes(): Shapes {
  const body = pieceBody()
  return {
    pieces: definition.pieces.map(({ position }) => ({
      body,
      position: scale(position, SCALE),
      scale: SCALE,
    })),
    stickers: stickerShapes(definition.stickers),
  }
}

// The still picture: each side two Pieces wide, trimmed a little to leave an
// edge, and each Sticker a square where the definition has it, on the Cube's
// surface, all scaled up as the 3D view is.
const PICTURE: PictureShapes = {
  sides: definition.faces.map(({ name, normal }) => ({
    name,
    corners: square(scale(normal, SCALE), normal, 2 * SCALE * 0.987),
    normal,
    shade: SHADE[name] ?? 0,
  })),
  stickers: definition.stickers.map(({ position, normal }, sticker) => ({
    sticker,
    corners: square(scale(position, SCALE), normal, STICKER_SIZE * SCALE),
    normal,
  })),
}

/** How the 2×2 is drawn. */
export const LOOK: Look = {
  puzzle: PUZZLE,
  shapes,
  picture: PICTURE,
}
