// How every Cube is drawn, whatever its size (ADR 0006): rounded black
// Pieces, each with a rounded square Sticker on each of its colored sides.
// Each Cube's Look builds on these, and keeps for itself only where its
// Pieces go, how much it scales them and its still picture. Shared
// components live outside puzzles/, so this names no Puzzle. It loads
// three.js, so only the Looks import it, never the session.
import * as THREE from 'three'
import { RoundedBoxGeometry } from 'three/addons/geometries/RoundedBoxGeometry.js'
import { scale, type Vec } from '../engine/index.ts'
import type { StickerShape } from '../scene/look.ts'
import { roundedSquare } from '../scene/shapes.ts'

// Everything below is in a Cube's own units, where Pieces are one unit apart,
// before its Look scales it.

/** The side of a Piece's body: a little under a unit, so a black gap shows between Pieces. */
const PIECE_SIZE = 0.95

/** How wide a Sticker is. */
export const STICKER_SIZE = 0.8

// How far a Sticker and the selection marker sit from their Piece's center:
// just proud of its body, the marker prouder still.
const STICKER_LIFT = PIECE_SIZE / 2 + 0.002
const MARKER_LIFT = PIECE_SIZE / 2 + 0.006

/** A Piece's body, around its own center, new on every call: every Piece of a Cube can share one. */
export function pieceBody(): THREE.BufferGeometry {
  return new RoundedBoxGeometry(PIECE_SIZE, PIECE_SIZE, PIECE_SIZE, 3, 0.08)
}

/**
 * The 3D view's shape for each Sticker, in its Piece's frame: just proud of
 * the side of the Piece's body it faces. Every Sticker shares one surface
 * and one marker, new on every call.
 */
export function stickerShapes(stickers: readonly { readonly normal: Vec }[]): StickerShape[] {
  const surface = new THREE.ShapeGeometry(roundedSquare(STICKER_SIZE, 0.09))
  const ring = roundedSquare(PIECE_SIZE - 0.02, 0.12)
  ring.holes.push(roundedSquare(STICKER_SIZE + 0.04, 0.1))
  const marker = new THREE.ShapeGeometry(ring)
  return stickers.map(({ normal }) => ({
    surface,
    position: scale(normal, STICKER_LIFT),
    normal,
    marker,
    markerPosition: scale(normal, MARKER_LIFT),
  }))
}

/** How much the still picture shades each side the camera sees, as if lit from above and in front. */
export const SHADE: Readonly<Record<string, number>> = { U: 0, F: 0.12, R: 0.26 }
