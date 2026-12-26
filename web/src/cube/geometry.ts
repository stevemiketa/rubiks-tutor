// Faces, Stickers and where they sit in space; what each Move turns. All of
// it comes from the 3×3's definition, on the shared engine (ADR 0005). Matches
// internal/cube/cube.go and engine.go.
import { PUZZLE, fromEngine, toEngine } from './engine.ts'
import { formatMove, isRotation, type Move } from './notation.ts'

const { definition } = PUZZLE

/** A Sticker color. */
export type Color = 'white' | 'yellow' | 'green' | 'blue' | 'red' | 'orange'

/** The six colors, in the order Piece names list them. */
export const COLORS: readonly Color[] = ['white', 'yellow', 'green', 'blue', 'red', 'orange']

/** A side of the Cube by position, not color: U is whichever face is on top. */
export type Face = 'U' | 'R' | 'F' | 'D' | 'L' | 'B'

/** The six faces, in Sticker index order. */
export const FACES: readonly Face[] = ['U', 'R', 'F', 'D', 'L', 'B']

// The 3×3's colors and faces are COLORS and FACES, in the same order, with
// nine Stickers on each face in face order.
{
  const colors = definition.colors.map((c) => c.name)
  const faces = definition.faces.map((f) => f.name)
  if (colors.join() !== COLORS.join() || faces.join() !== FACES.join()) {
    throw new Error(`cube: the 3×3's colors are ${colors} and its faces ${faces}`)
  }
  definition.stickers.forEach((st, s) => {
    if (st.face !== FACES[Math.floor(s / 9)]) throw new Error(`cube: the 3×3's Sticker ${s} is on face ${st.face}`)
  })
  if (definition.stickers.length !== FACES.length * 9) throw new Error('cube: the 3×3 has the wrong number of Stickers')
}

/** The color of each face of a solved Cube in the standard orientation. */
export const SOLVED_COLORS: Readonly<Record<Face, Color>> = Object.freeze(
  Object.fromEntries(definition.faces.map((f) => [f.name, f.color])) as Record<Face, Color>,
)

/** One of the 54 Stickers, 0 to 53: face * 9 + row * 3 + col. */
export type Sticker = number

/** The Sticker at a row and column (each 0 to 2) of a face. */
export function stickerAt(face: Face, row: number, col: number): Sticker {
  return FACES.indexOf(face) * 9 + row * 3 + col
}

/** The face a Sticker is on. */
export function stickerFace(sticker: Sticker): Face {
  const face = definition.stickers[sticker]?.face
  if (face === undefined) throw new RangeError(`no Sticker ${sticker}`)
  return face as Face
}

/** A Sticker's row on its face, 0 to 2. */
export function stickerRow(sticker: Sticker): number {
  return Math.floor((sticker % 9) / 3)
}

/** A Sticker's column on its face, 0 to 2. */
export function stickerCol(sticker: Sticker): number {
  return sticker % 3
}

/** Names a Sticker by face and position on it, such as "U7". */
export function stickerName(sticker: Sticker): string {
  return `${stickerFace(sticker)}${sticker % 9}`
}

/** A point or direction: x toward R, y toward U, z toward F. */
export type Vec = readonly [number, number, number]

/** A definition's point or direction as a Vec. The engine has checked it is three numbers. */
export const toVec = (v: readonly number[]): Vec => [v[0] ?? 0, v[1] ?? 0, v[2] ?? 0]

const NORMALS: ReadonlyMap<string, Vec> = new Map(definition.faces.map((f) => [f.name, toVec(f.normal)]))

/** A face's outward normal. */
export function faceNormal(face: Face): Vec {
  const normal = NORMALS.get(face)
  if (normal === undefined) throw new RangeError(`no face ${face}`)
  return normal
}

const dot = (a: readonly number[], b: readonly number[]): number =>
  (a[0] ?? 0) * (b[0] ?? 0) + (a[1] ?? 0) * (b[1] ?? 0) + (a[2] ?? 0) * (b[2] ?? 0)

/** What a Move turns, for drawing it: see moveAxis. */
export interface MoveAxis {
  readonly axis: Vec
  readonly depth: 1 | 0 | 'all'
}

// The axis and depth of each of the 3×3's Layers and Puzzle rotations, by
// name. A Layer's depth is where its Pieces sit along its axis, which is the
// same for all of them.
const AXES: ReadonlyMap<string, MoveAxis> = new Map([
  ...definition.layers.map((l): [string, MoveAxis] => {
    const depths = new Set(l.pieces.map((p) => Math.round(dot(definition.pieces[p]?.position ?? [], l.axis))))
    const [depth] = depths
    if (depths.size !== 1 || (depth !== 0 && depth !== 1)) throw new Error(`cube: the 3×3's Layer ${l.name} is no slab`)
    return [l.name, { axis: toVec(l.axis), depth }]
  }),
  ...definition.rotations.map((r): [string, MoveAxis] => [r.name, { axis: toVec(r.axis), depth: 'all' }]),
])

/**
 * What a Move turns, for drawing it (TypeScript only): the axis it turns
 * clockwise around, as seen looking at the origin from the axis's tip, and
 * which Pieces along that axis move. depth is the position along the axis of
 * the Layer that turns (1 for an outer Layer, 0 for a middle one), or 'all'
 * for a Cube rotation.
 */
export function moveAxis(move: Move): MoveAxis {
  const em = toEngine(move)
  return AXES.get(em.layer ?? em.rotation ?? '') as MoveAxis
}

/**
 * The Move that does physically what a Move did, once the Cube has been
 * rotated by a Cube rotation: applying move then rotation gives the same
 * Cube as applying rotation then relabel(move, rotation). For example, F
 * relabeled through y is L, because y brings the front Layer to the left.
 * Throws if rotation is not a Cube rotation.
 */
export function relabel(move: Move, rotation: Move): Move {
  if (!isRotation(rotation)) throw new RangeError(`relabeling through ${formatMove(rotation)}, which is not a Puzzle rotation`)
  return fromEngine(toEngine(move).relabel(toEngine(rotation)))
}
