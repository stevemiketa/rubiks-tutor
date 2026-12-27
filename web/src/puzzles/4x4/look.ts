// How the 4×4 is drawn (ADR 0005, "Views"): the Cube visuals every Cube
// shares (web/src/cube/), with its 56 Pieces on a grid four across, in the 3D
// view and in the still picture. The shared scene does the rest from the
// definition.
import { SHADE, STICKER_SIZE, pieceBody, stickerShapes } from '../../cube/look.ts'
import { scale } from '../../engine/index.ts'
import type { Look, PictureShapes, Shapes } from '../../scene/look.ts'
import { square } from '../../scene/shapes.ts'
import { PUZZLE } from './puzzle.ts'

const { definition } = PUZZLE

// The definition's 4×4 is four units across, with its faces two units from
// the center; the 3×3's faces are 1.5 from its center. Drawn three quarters
// as big, the 4×4 reads as the same size as the 3×3 from the fixed camera.
const SCALE = 0.75

/** The 3D view's shapes: each Piece where the definition has it, scaled down, with its Stickers. */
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

// The still picture: each side four Pieces wide, trimmed a little to leave
// an edge, and each Sticker a square where the definition has it, on the
// Cube's surface, all scaled down as the 3D view is.
const PICTURE: PictureShapes = {
  sides: definition.faces.map(({ name, normal }) => ({
    name,
    corners: square(scale(normal, 2 * SCALE), normal, 4 * SCALE * 0.987),
    normal,
    shade: SHADE[name] ?? 0,
  })),
  stickers: definition.stickers.map(({ position, normal }, sticker) => ({
    sticker,
    corners: square(scale(position, SCALE), normal, STICKER_SIZE * SCALE),
    normal,
  })),
}

/** How the 4×4 is drawn. */
export const LOOK: Look = {
  puzzle: PUZZLE,
  shapes,
  picture: PICTURE,
}
