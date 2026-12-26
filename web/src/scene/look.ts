// How a Puzzle looks, wherever it is drawn: the 3D view (PuzzleView) and the
// still picture (PuzzlePicture) share the camera, the paint and the plastic,
// and each Puzzle's web module supplies a Look, with the shapes of its Pieces
// and Stickers in each (ADR 0005, "Views").
import type * as THREE from 'three'
import type { Puzzle, Vec } from '../engine/index.ts'

/** Where the fixed camera sits, looking at the Puzzle's center, and its vertical field of view in degrees. */
export const CAMERA = { position: [5, 4.6, 7.6] as const, fov: 37 }

/** The paint of each Sticker color, by the color's name in a definition. */
export const PAINT: Readonly<Record<string, string>> = {
  white: '#f4f5f7',
  yellow: '#ffd400',
  green: '#00a650',
  blue: '#0b5fd3',
  red: '#c8102e',
  orange: '#ff6a00',
}

/** The paint of a color, by its name in a definition. Throws for a color with no paint. */
export function paintOf(color: string): string {
  const paint = PAINT[color]
  if (paint === undefined) throw new RangeError(`scene: no paint for the color "${color}"`)
  return paint
}

/** The Pieces' black plastic, between the Stickers. */
export const PLASTIC = '#16181d'

/**
 * How a Puzzle is drawn, from its web module. The scene does the rest from
 * the Puzzle's definition: it turns each Layer about its axis, finds each
 * Piece's Stickers, and paints each Sticker its color.
 */
export interface Look {
  /** The Puzzle drawn, on the shared engine. */
  readonly puzzle: Puzzle
  /**
   * Makes the shapes the 3D view draws the Puzzle with. Each view makes its
   * own and frees them when it goes, so this makes new geometry every call.
   */
  shapes(): Shapes
  /** The shapes the still picture draws, which needs no WebGL. */
  readonly picture: PictureShapes
}

/** The 3D view's shapes for every Piece and Sticker, each in the order the definition lists them. */
export interface Shapes {
  readonly pieces: readonly PieceShape[]
  readonly stickers: readonly StickerShape[]
}

/** How the 3D view draws one Piece, on the solved Puzzle. */
export interface PieceShape {
  /** Its body, around its own center, painted the Pieces' plastic. */
  readonly body: THREE.BufferGeometry
  /** Where its center is drawn. */
  readonly position: Vec
  /** How much it is scaled, with its Stickers and the selection marker on them: 1 draws its shapes as they are. */
  readonly scale: number
  /** Whether it is drawn. A hidden Piece still turns with its Layers, and its Stickers can still be hit. */
  readonly visible: boolean
}

/** How the 3D view draws one Sticker, in its Piece's frame: from the Piece's center, before the Piece's scale. */
export interface StickerShape {
  /** Its surface, flat and facing +z around its own center, painted the Sticker's color. */
  readonly surface: THREE.BufferGeometry
  /** Where its center is drawn. */
  readonly position: Vec
  /** The way it faces: surface's +z turns to face this way. */
  readonly normal: Vec
  /** The mark round it while it is selected, flat and facing +z around its own center, as surface is. */
  readonly marker: THREE.BufferGeometry
  /** Where the marker's center is drawn. It faces the way the Sticker does. */
  readonly markerPosition: Vec
}

/**
 * A flat polygon of the still picture, in the Puzzle's space: its corners in
 * order round it, and the way it faces. The picture draws it only if it faces
 * the camera.
 */
export interface Outline {
  readonly corners: readonly Vec[]
  readonly normal: Vec
}

/** What the still picture draws, in the order it draws them. */
export interface PictureShapes {
  /**
   * The Puzzle's sides: each drawn in plastic behind the Stickers, then
   * shaded over them, from 0 (not at all) to 1 (black), as if lit.
   */
  readonly sides: readonly (Outline & { readonly name: string; readonly shade: number })[]
  /** The Stickers, each painted its color. */
  readonly stickers: readonly (Outline & { readonly sticker: number })[]
}
