// How the 2×2 is drawn (ADR 0005, "Views"): a true 2×2×2, its eight rounded
// black Pieces meeting at the center, each with a rounded square Sticker on
// each of its three colored sides, in the 3D view and in the still picture.
// The shared scene does the rest from the definition.
import * as THREE from 'three'
import { RoundedBoxGeometry } from 'three/addons/geometries/RoundedBoxGeometry.js'
import { scale } from '../../engine/index.ts'
import type { Look, PictureShapes, Shapes } from '../../scene/look.ts'
import { roundedSquare, square } from '../../scene/shapes.ts'
import { PUZZLE } from './index.ts'

const { definition } = PUZZLE

// The definition's 2×2 is two units across, with its faces one unit from the
// center; the 3×3's faces are 1.5 from its center. Drawn half as big again,
// the 2×2 reads as the same size as the 3×3 from the fixed camera.
const SCALE = 1.5

// Everything below is in the definition's units, where Pieces are one unit
// apart, before SCALE.

/** The side of a Piece's body: a little under a unit, so a black gap shows between Pieces. */
const PIECE_SIZE = 0.95

/** How wide a Sticker is. */
const STICKER_SIZE = 0.8

// How far a Sticker and the selection marker sit from their Piece's center:
// just proud of its body, the marker prouder still.
const STICKER_LIFT = PIECE_SIZE / 2 + 0.002
const MARKER_LIFT = PIECE_SIZE / 2 + 0.006

/**
 * The 3D view's shapes: each Piece where the definition has it, scaled up,
 * with its Stickers. Every Piece shares one body, one Sticker surface and one
 * marker.
 */
function shapes(): Shapes {
  const body = new RoundedBoxGeometry(PIECE_SIZE, PIECE_SIZE, PIECE_SIZE, 3, 0.08)
  const surface = new THREE.ShapeGeometry(roundedSquare(STICKER_SIZE, 0.09))
  const ring = roundedSquare(PIECE_SIZE - 0.02, 0.12)
  ring.holes.push(roundedSquare(STICKER_SIZE + 0.04, 0.1))
  const marker = new THREE.ShapeGeometry(ring)
  return {
    pieces: definition.pieces.map(({ position }) => ({
      body,
      position: scale(position, SCALE),
      scale: SCALE,
    })),
    stickers: definition.stickers.map(({ normal }) => ({
      surface,
      position: scale(normal, STICKER_LIFT),
      normal,
      marker,
      markerPosition: scale(normal, MARKER_LIFT),
    })),
  }
}

/** How much the still picture shades each side the camera sees, as if lit from above and in front. */
const SHADE: Readonly<Record<string, number>> = { U: 0, F: 0.12, R: 0.26 }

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
