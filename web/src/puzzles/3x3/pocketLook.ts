// How the corners-only 2×2, the registry's 2x2 until #62, is drawn, until
// #63 removes it. It is a mode of the 3×3, so it draws the 3×3's Pieces: its
// eight corners enlarged into a true 2×2×2 that meets at the center, and the
// other eighteen hidden. They still turn with their Layers, and their
// Stickers can still be hit, which is why its controls let only the corners
// be selected (pocket.ts).
import type { Vec } from '../../engine/index.ts'
import type { Look, PictureShapes } from '../../scene/look.ts'
import { PUZZLE } from './index.ts'
import { PIECE_SIZE, SHADE, STICKER_SIZE, shapesPlaced, square, type Placement } from './look.ts'

const { definition } = PUZZLE

// The eight Pieces are the corners, enlarged to meet at the center: two along
// an axis span the whole Cube. Each is twice a 3x3 Piece, so the 2x2 reads as
// the same size as the 3x3 from the fixed camera.
const POCKET_PIECE_SIZE = 2 * PIECE_SIZE

// Half a Piece's size plus half the gap between two Pieces, so two enlarged
// corners along an axis leave the same black gap between them as 3x3 Pieces do.
const POCKET_GAP = 1 - PIECE_SIZE
const POCKET_OFFSET = POCKET_PIECE_SIZE / 2 + POCKET_GAP / 2

const sign = (n: number): number => (n > 0 ? 1 : n < 0 ? -1 : 0)
const isCorner = (position: Vec): boolean => position.every((n) => n !== 0)

/**
 * Where the corners-only 2×2 draws each of the 3×3's Pieces, by Piece index:
 * every one enlarged and pulled to its octant, and only the corners shown.
 */
export const POCKET_PLACEMENTS: readonly Placement[] = definition.pieces.map(({ position }) => ({
  size: POCKET_PIECE_SIZE,
  position: position.map((n) => sign(n) * POCKET_OFFSET),
  visible: isCorner(position),
}))

const add = (a: Vec, b: Vec): Vec => a.map((n, i) => n + (b[i] ?? 0))
const scale = (v: Vec, s: number): Vec => v.map((n) => n * s)

// The still picture draws only the eight enlarged corners, each at its
// placement, so it shows the same true 2x2x2 as the 3D view. The outer
// surface of a corner is its half-size proud of its center, which sets where
// each 2-wide side sits and how big it is.
function picture(): PictureShapes {
  const shown = definition.pieces.flatMap((piece, p) => {
    const placement = POCKET_PLACEMENTS[p]
    return placement?.visible ? [{ piece, placement }] : []
  })
  // A corner's outer surface, along the axis it faces: its center plus half
  // its size. Every corner is the same size, so one reaches for all.
  const first = shown[0]?.placement
  const surface = first === undefined ? 1.5 : Math.abs(first.position[0] ?? 0) + first.size / 2
  return {
    sides: definition.faces.map(({ name, normal }) => ({
      name,
      // The 2x2 side is 2 corners wide; trim it as the 3x3's 2.96/3 does.
      corners: square(scale(normal, surface), normal, (2 * surface * 2.96) / 3),
      normal,
      shade: SHADE[name] ?? 0,
    })),
    stickers: shown.flatMap(({ piece, placement }) => {
      const factor = placement.size / PIECE_SIZE
      return piece.stickers.map((sticker) => {
        const { normal } = definition.stickers[sticker] ?? { normal: [0, 0, 1] }
        const center = add(placement.position, scale(normal, placement.size / 2))
        return { sticker, corners: square(center, normal, STICKER_SIZE * factor), normal }
      })
    }),
  }
}

/** How the corners-only 2×2 is drawn. Its Puzzle is the 3×3, whose States it shows. */
export const POCKET_LOOK: Look = {
  puzzle: PUZZLE,
  shapes: () => shapesPlaced(POCKET_PLACEMENTS),
  picture: picture(),
}
