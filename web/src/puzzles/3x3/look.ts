// How the 3×3 is drawn (ADR 0005, "Views"): rounded black Pieces on a grid of
// unit spacing, each with a rounded square Sticker on each of its colored
// sides, in the 3D view and in the still picture. The shared scene does the
// rest from the definition.
import * as THREE from 'three'
import { RoundedBoxGeometry } from 'three/addons/geometries/RoundedBoxGeometry.js'
import type { Vec } from '../../engine/index.ts'
import type { Look, PictureShapes, Shapes } from '../../scene/look.ts'
import { PUZZLE } from './index.ts'

const { definition } = PUZZLE

/** The side of a Piece's body: a little under the grid's unit, so a black gap shows between Pieces. */
export const PIECE_SIZE = 0.95

/** How wide a Sticker is, as a share of its Piece. */
export const STICKER_SIZE = 0.8

// How far a Sticker and the selection marker sit from their Piece's center:
// just proud of its body, the marker prouder still.
const STICKER_LIFT = PIECE_SIZE / 2 + 0.002
const MARKER_LIFT = PIECE_SIZE / 2 + 0.006

/** Where one Piece is drawn: its center, the side of its body, and whether it is drawn at all. */
export interface Placement {
  readonly position: Vec
  readonly size: number
  readonly visible: boolean
}

/** The 3×3's Pieces on their grid: each where the definition has it, PIECE_SIZE on a side, by Piece index. */
export const GRID: readonly Placement[] = definition.pieces.map((piece) => ({
  position: piece.position,
  size: PIECE_SIZE,
  visible: true,
}))

function roundedSquare(size: number, radius: number): THREE.Shape {
  const h = size / 2
  const shape = new THREE.Shape()
  shape.moveTo(-h + radius, -h)
  shape.lineTo(h - radius, -h)
  shape.quadraticCurveTo(h, -h, h, -h + radius)
  shape.lineTo(h, h - radius)
  shape.quadraticCurveTo(h, h, h - radius, h)
  shape.lineTo(-h + radius, h)
  shape.quadraticCurveTo(-h, h, -h, h - radius)
  shape.lineTo(-h, -h + radius)
  shape.quadraticCurveTo(-h, -h, -h + radius, -h)
  return shape
}

const along = (v: Vec, by: number): Vec => v.map((n) => n * by)

/**
 * The 3D view's shapes for the 3×3's Pieces, placed as placements says (by
 * Piece index), with their Stickers. Every Piece shares one body, one
 * Sticker surface and one marker, scaled with it.
 */
export function shapesPlaced(placements: readonly Placement[]): Shapes {
  const body = new RoundedBoxGeometry(PIECE_SIZE, PIECE_SIZE, PIECE_SIZE, 3, 0.08)
  const surface = new THREE.ShapeGeometry(roundedSquare(STICKER_SIZE, 0.09))
  const ring = roundedSquare(PIECE_SIZE - 0.02, 0.12)
  ring.holes.push(roundedSquare(STICKER_SIZE + 0.04, 0.1))
  const marker = new THREE.ShapeGeometry(ring)
  return {
    pieces: placements.map(({ position, size, visible }) => ({ body, position, scale: size / PIECE_SIZE, visible })),
    stickers: definition.stickers.map(({ normal }) => ({
      surface,
      position: along(normal, STICKER_LIFT),
      normal,
      marker,
      markerPosition: along(normal, MARKER_LIFT),
    })),
  }
}

// Vector arithmetic for the still picture's corners.
const add = (a: Vec, b: Vec): Vec => [(a[0] ?? 0) + (b[0] ?? 0), (a[1] ?? 0) + (b[1] ?? 0), (a[2] ?? 0) + (b[2] ?? 0)]
const scale = (v: Vec, s: number): Vec => [(v[0] ?? 0) * s, (v[1] ?? 0) * s, (v[2] ?? 0) * s]

/** The corners of a square of side size centered on c, facing along normal (one of the axes), in order round it. */
export function square(c: Vec, normal: Vec, size: number): Vec[] {
  const axis = normal.findIndex((n) => n !== 0)
  const e = (i: number): Vec => [i === 0 ? 1 : 0, i === 1 ? 1 : 0, i === 2 ? 1 : 0]
  const a = scale(e((axis + 1) % 3), size / 2)
  const b = scale(e((axis + 2) % 3), size / 2)
  return [add(a, b), add(a, scale(b, -1)), scale(add(a, b), -1), add(scale(a, -1), b)].map((k) => add(c, k))
}

/** How much the still picture shades each side the camera sees, as if lit from above and in front. */
export const SHADE: Readonly<Record<string, number>> = { U: 0, F: 0.12, R: 0.26 }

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
  shapes: () => shapesPlaced(GRID),
  picture: PICTURE,
}
