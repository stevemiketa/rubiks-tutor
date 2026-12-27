// The 4×4's control overrides (ADR 0005): where its controls differ from the
// default worked out from its definition and the camera. With four rows and
// columns to a face, an arrow can turn one slab or several, so the 4×4 turns
// the thinnest Layer through the selection, and Alt grows the selection to
// turn more slabs at once: a Wide Turn, or M, E or S. Everything else comes
// from the default.
import {
  keepFacesApart,
  type ControlOverrides,
  type Controls,
  type Direction,
  type Selection,
} from '../../controls/index.ts'
import { cross, dot, scale, sub, type Vec3 } from '../../engine/index.ts'

// Sticker s is face*16 + row*4 + col, each face read as laid out in
// internal/puzzles/cube4x4/doc.go. The camera sees the top, front and right
// faces that way round: rows from the top of the screen down, and columns
// from left to right.
const faceOf = (s: number): number => Math.floor(s / 16)
const rowOf = (s: number): number => Math.floor((s % 16) / 4)
const colOf = (s: number): number => s % 4
const stickerAt = (face: number, row: number, col: number): number => face * 16 + row * 4 + col

/** How many rows, and how many columns, a selection can cover: as many as a Wide Turn turns slabs. */
const MOST = 3

// A selection covers a rectangle of rows and columns on one face, starting
// from the Sticker selected first. It lists that Sticker first, then the
// rest of the rectangle in order.
function selectionCovering(first: number, top: number, bottom: number, left: number, right: number): Selection {
  const face = faceOf(first)
  const rest: number[] = []
  for (let row = top; row <= bottom; row++) {
    for (let col = left; col <= right; col++) {
      const s = stickerAt(face, row, col)
      if (s !== first) rest.push(s)
    }
  }
  return [first, ...rest]
}

// The rows and columns a selection covers.
function bounds(selection: Selection): { top: number; bottom: number; left: number; right: number } {
  const rows = selection.map(rowOf)
  const cols = selection.map(colOf)
  return { top: Math.min(...rows), bottom: Math.max(...rows), left: Math.min(...cols), right: Math.max(...cols) }
}

/**
 * The 4×4's overrides:
 * - An arrow turns the thinnest Layer through every selected Sticker that
 *   moves them the arrow's way: ↑ and ↓ turn the columns the selection
 *   covers, and ← and → its rows. For one Sticker that is a face Turn on an
 *   outer row or column, and an Inner slab on an inner one; for a grown
 *   selection, every slab it covers on that axis, as one Move, such as Rw,
 *   3Rw' or M.
 * - Alt + W, A, S or D grows the selection by a row or column that way, and
 *   Alt + a click extends it to the clicked Sticker on its face, to three
 *   rows and three columns at most.
 * - W, A, S and D step the selection along a face's rows and columns, and
 *   off an edge to the nearest Sticker on the face beyond, except that it
 *   never steps between the top and right faces, as on the 3×3 and 2×2: from
 *   the top face's right edge, → stays put, as ↑ does from the right face's
 *   top edge.
 *
 * The arrows and the selection keys go by the rows and columns of a face
 * rather than by where the camera sees each Sticker. The default works that
 * out from the definition, whose 4×4 is a third bigger than the tutor draws
 * it, so near its corners it sees the rows and columns askew.
 */
export const CONTROL_OVERRIDES: ControlOverrides = (defaults, puzzle) => {
  const { stickers, pieces, layers } = puzzle.definition
  const pieceOf = new Map(pieces.flatMap((piece, p) => piece.stickers.map((s) => [s, p])))
  const positionOf = (s: number): Vec3 => {
    const sticker = stickers[s]
    if (sticker === undefined) throw new RangeError(`no Sticker ${s}`)
    return [sticker.position[0] ?? 0, sticker.position[1] ?? 0, sticker.position[2] ?? 0]
  }

  // Which way each arrow points on a face, in the Puzzle's space: ↑ toward
  // its first row, → toward its last column.
  function wayOn(face: number, direction: Direction): Vec3 {
    const corner = positionOf(stickerAt(face, 0, 0))
    const right = sub(positionOf(stickerAt(face, 0, 1)), corner)
    const down = sub(positionOf(stickerAt(face, 1, 0)), corner)
    return { up: scale(down, -1), down, left: scale(right, -1), right }[direction]
  }

  const turnFor: Controls['turnFor'] = (selected, direction) => {
    const selection = typeof selected === 'number' ? [selected] : selected
    const first = selection[0]
    if (first === undefined) throw new RangeError('no Sticker is selected')
    for (const s of selection) if (!defaults.isSelectable(s)) throw new RangeError(`Sticker ${s} can't be selected`)
    const position = positionOf(first)
    const way = wayOn(faceOf(first), direction)
    const normal = stickers[first]?.normal ?? []
    const through = selection.map((s) => pieceOf.get(s) ?? -1)
    let thinnest: { layer: string; angle: number; pieces: number } | undefined
    for (const layer of layers) {
      if (!through.every((p) => layer.pieces.includes(p))) continue
      // Only a Layer about the axis across the arrow's way, on the face,
      // moves the selection that way.
      if (Math.abs(dot(layer.axis, normal)) > 1e-9 || Math.abs(dot(layer.axis, way)) > 1e-9) continue
      // A clockwise Turn starts to move the first Sticker this way, so it
      // turns clockwise for the arrow, or else counterclockwise.
      const angle = dot(cross(position, layer.axis), way) > 0 ? 90 : -90
      if (thinnest === undefined || layer.pieces.length < thinnest.pieces) {
        thinnest = { layer: layer.name, angle, pieces: layer.pieces.length }
      }
    }
    if (thinnest === undefined) throw new RangeError(`no Layer turns Sticker ${first} ${direction}`)
    return puzzle.turn(thinnest.layer, thinnest.angle)
  }

  const growSelection = (selection: Selection, direction: Direction): Selection => {
    const first = selection[0]
    if (first === undefined) return selection
    let { top, bottom, left, right } = bounds(selection)
    if (direction === 'up') top--
    if (direction === 'down') bottom++
    if (direction === 'left') left--
    if (direction === 'right') right++
    const fits = top >= 0 && bottom < 4 && left >= 0 && right < 4 && bottom - top < MOST && right - left < MOST
    return fits ? selectionCovering(first, top, bottom, left, right) : selection
  }

  const extendSelection = (selection: Selection, sticker: number): Selection => {
    const first = selection[0]
    if (first === undefined || faceOf(sticker) !== faceOf(first)) return [sticker]
    // As far toward the clicked Sticker as a selection reaches.
    const toward = (to: number, from: number): number => Math.min(Math.max(to, from - (MOST - 1)), from + (MOST - 1))
    const [row, fromRow] = [toward(rowOf(sticker), rowOf(first)), rowOf(first)]
    const [col, fromCol] = [toward(colOf(sticker), colOf(first)), colOf(first)]
    return selectionCovering(
      first,
      Math.min(row, fromRow),
      Math.max(row, fromRow),
      Math.min(col, fromCol),
      Math.max(col, fromCol),
    )
  }

  // A step along the face's rows and columns, and off an edge to the
  // nearest Sticker the learner can select on the face beyond it, if any.
  const alongRowsAndColumns: Controls['stepSelection'] = (selected, direction) => {
    if (selected === undefined) return defaults.stepSelection(selected, direction)
    if (!defaults.isSelectable(selected)) throw new RangeError(`Sticker ${selected} can't be selected`)
    const row = rowOf(selected) + (direction === 'down' ? 1 : direction === 'up' ? -1 : 0)
    const col = colOf(selected) + (direction === 'right' ? 1 : direction === 'left' ? -1 : 0)
    if (row >= 0 && row < 4 && col >= 0 && col < 4) return stickerAt(faceOf(selected), row, col)
    const way = wayOn(faceOf(selected), direction)
    const beyond = puzzle.definition.faces.find((f) => dot(f.normal, way) > 0)?.name
    const from = positionOf(selected)
    const away = (s: number): number => {
      const [x, y, z] = sub(positionOf(s), from)
      return x * x + y * y + z * z
    }
    let nearest = selected
    stickers.forEach((st, s) => {
      if (st.face !== beyond || !defaults.isSelectable(s)) return
      if (nearest === selected || away(s) < away(nearest)) nearest = s
    })
    return nearest
  }

  return {
    ...keepFacesApart('U', 'R')({ ...defaults, stepSelection: alongRowsAndColumns }, puzzle),
    turnFor,
    growSelection,
    extendSelection,
  }
}
