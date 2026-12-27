// The default controls, worked out from a Puzzle's definition and the camera
// (ADR 0005), and how a Puzzle's module overrides them.
import { add, cross, length, scale, sub, vec, type Move, type Puzzle, type Sticker, type Vec3 } from '../engine/index.ts'
import { nearest, squareOn, type Orientation } from './orientation.ts'
import { View, along, likeness, type Camera, type ScreenDirection } from './view.ts'

/** An arrow, as seen on screen. */
export type Direction = 'left' | 'right' | 'up' | 'down'

export const DIRECTIONS: readonly Direction[] = ['up', 'left', 'right', 'down']

const ON_SCREEN: Readonly<Record<Direction, ScreenDirection>> = {
  right: [1, 0],
  left: [-1, 0],
  up: [0, 1],
  down: [0, -1],
}

/**
 * Which way a Puzzle rotation turns the whole Puzzle, as the viewer sees its
 * front, the side facing the camera, move: left, right, up or down, or
 * rolled clockwise or counterclockwise around the axis pointing at the
 * viewer.
 */
export type RotationDirection = Direction | 'clockwise' | 'counterclockwise'

export const ROTATION_DIRECTIONS: readonly RotationDirection[] = [
  'left',
  'right',
  'up',
  'down',
  'clockwise',
  'counterclockwise',
]

// The spin that turns the whole Puzzle each way, as the axis it turns
// counterclockwise about, seen from the axis's tip, in the camera's terms
// (right, up, toward the camera). A spin about up carries the front to the
// right, one about right carries it down, and one about the axis toward the
// camera rolls the Puzzle counterclockwise as the viewer sees it.
const SPIN: Readonly<Record<RotationDirection, Vec3>> = {
  left: [0, -1, 0],
  right: [0, 1, 0],
  up: [-1, 0, 0],
  down: [1, 0, 0],
  clockwise: [0, 0, -1],
  counterclockwise: [0, 0, 1],
}

/**
 * The Stickers the arrows turn the Layers through: the Sticker selected
 * first, and then any more a Puzzle that grows selections has added to it
 * (see Controls.growSelection). Most Puzzles' selections are one Sticker.
 */
export type Selection = readonly number[]

/** The selection of one selected Sticker, or a selection as it is. */
export function selectionOf(selected: number | Selection): Selection {
  return typeof selected === 'number' ? [selected] : selected
}

/**
 * What the tutor's controls do for one Puzzle seen from one camera. A
 * Sticker is its index in the Puzzle's definition.
 */
export interface Controls {
  /** Whether the learner can select a Sticker: by default, whether it faces the camera. */
  isSelectable(sticker: number): boolean
  /**
   * The Turn an arrow makes for the selected Sticker, or for a selection of
   * several: by default, the Turn of a Layer through every selected Sticker
   * that moves the first most nearly the way the arrow points on screen.
   * Throws a RangeError for an empty selection, or a Sticker that isn't
   * selectable.
   */
  turnFor(selected: number | Selection, direction: Direction): Move
  /**
   * The Sticker a selection key moves the selection to. By default it is
   * the nearest selectable Sticker that way on screen, judged as if looking
   * square on at the selected Sticker's face, or the selected one again if
   * there is none. With nothing selected, it is the selectable Sticker
   * nearest the middle of the face the camera sees most squarely. Throws a
   * RangeError for a selected Sticker that isn't selectable.
   */
  stepSelection(selected: number | undefined, direction: Direction): number
  /**
   * The Puzzle rotation a rotation control makes, Shift + an arrow for the
   * first four: by default, the one that turns the whole Puzzle most nearly
   * that way as the camera sees it. Throws a RangeError if no Puzzle
   * rotation turns it that way at all.
   */
  rotationFor(direction: RotationDirection): Move
  /**
   * The Puzzle rotations to record when a drag of the whole Puzzle ends: by
   * default, the fewest that turn it from where the drag started to the
   * orientation nearest where it ended of those its own rotations reach, or
   * none if that is where it started.
   */
  snapRotations(orientation: Orientation): Move[]
  /**
   * The selection Alt + a selection key grows to, for a Puzzle whose arrows
   * can turn several slabs at once: by a row or column of Stickers that way.
   * It is the selection unchanged where it can't grow that way. By default
   * there is none, and then Alt does nothing.
   */
  readonly growSelection?: (selection: Selection, direction: Direction) => Selection
  /**
   * The selection Alt + a click on a selectable Sticker extends it to, for a
   * Puzzle that grows selections (see growSelection). By default there is
   * none, and then Alt + a click selects the Sticker as a click does.
   */
  readonly extendSelection?: (selection: Selection, sticker: number) => Selection
}

/**
 * How a Puzzle's module changes its default controls where they feel wrong
 * (ADR 0005). It is given the defaults and the Puzzle, and returns only the
 * controls it changes, which can fall back on the defaults. The defaults
 * step and turn only for the Stickers the final controls let the learner
 * select, so overriding isSelectable alone narrows them too. It must not
 * call the defaults until it is itself called.
 */
export type ControlOverrides = (defaults: Controls, puzzle: Puzzle) => Partial<Controls>

// Below this, a length or a likeness counts as nothing.
const EPSILON = 1e-9

// A Sticker is that way if the way to it is within 45° of the arrow: nearer
// the arrow than either arrow beside it.
const WITHIN = Math.cos(Math.PI / 4)

/**
 * Overrides that never step the selection between two faces, named as the
 * definition names them, though the camera sees them meet: a step that would
 * cross from one to the other leaves the selection where it is. Everything
 * else is the default.
 */
export function keepFacesApart(a: string, b: string): ControlOverrides {
  const apart: ReadonlySet<string> = new Set([a, b])
  return (defaults, puzzle) => {
    const faceOf = (s: number): string | undefined => puzzle.definition.stickers[s]?.face
    return {
      stepSelection(selected, direction) {
        const next = defaults.stepSelection(selected, direction)
        if (selected === undefined) return next
        const from = faceOf(selected)
        const to = faceOf(next)
        return from !== to && apart.has(from ?? '') && apart.has(to ?? '') ? selected : next
      },
    }
  }
}

/** Works out the controls for a Puzzle seen from a camera, with the Puzzle's overrides, if it has any. */
export function controlsFor(puzzle: Puzzle, camera: Camera, overrides?: ControlOverrides): Controls {
  const view = new View(camera)
  const { faces, stickers, pieces, layers, rotations } = puzzle.definition
  const pieceOf = new Map(pieces.flatMap((piece, p) => piece.stickers.map((s) => [s, p])))
  const onFace = new Map<string, number[]>()
  stickers.forEach((sticker, s) => onFace.set(sticker.face, [...(onFace.get(sticker.face) ?? []), s]))
  // The Move of a Layer or Puzzle rotation, by name, that turns it the
  // smallest angle clockwise (sense 1) or counterclockwise (-1).
  const bySmallestAngle = [...puzzle.moves].sort((a, b) => Math.abs(a.angle) - Math.abs(b.angle))
  const smallest = (name: string, sense: number): Move | undefined =>
    bySmallestAngle.find((m) => (m.layer ?? m.rotation) === name && Math.sign(m.angle) === sense)

  const orientations = squareOn(puzzle)

  const stickerAt = (s: number): Sticker => {
    const sticker = stickers[s]
    if (sticker === undefined) throw new RangeError(`no Sticker ${s}`)
    return sticker
  }
  const selectable = (s: number): Sticker => {
    if (!controls.isSelectable(s)) throw new RangeError(`Sticker ${s} can't be selected`)
    return stickerAt(s)
  }

  const defaults: Controls = {
    isSelectable(s) {
      const { position, normal } = stickerAt(s)
      return view.faces(vec(position), vec(normal))
    },

    turnFor(selected, direction) {
      const all = selectionOf(selected)
      const s = all[0]
      const [sticker] = all.map(selectable)
      if (s === undefined || sticker === undefined) throw new RangeError('no Sticker is selected')
      const through = all.map((other) => pieceOf.get(other) ?? -1)
      const position = vec(sticker.position)
      const normal = vec(sticker.normal)
      // The arrow, carried onto the first Sticker's face.
      const way = view.onSurface(position, normal, ON_SCREEN[direction])
      let best: { move: Move; likeness: number } | undefined
      for (const layer of layers) {
        if (!through.every((p) => layer.pieces.includes(p))) continue
        const axis = vec(layer.axis)
        // A Turn about the axis the Sticker faces along only spins it round
        // on its own face, so it never counts.
        if (Math.abs(likeness(axis, normal)) > 1 - EPSILON) continue
        // How a clockwise Turn starts to move the Sticker along its face.
        const motion = along(cross(position, axis), normal)
        if (length(motion) < EPSILON) continue
        const clockwise = likeness(motion, way)
        for (const [sense, alike] of [[1, clockwise], [-1, -clockwise]] as const) {
          const move = smallest(layer.name, sense)
          if (move !== undefined && (best === undefined || alike > best.likeness)) best = { move, likeness: alike }
        }
      }
      if (best === undefined) throw new RangeError(`no Layer moves Sticker ${s}`)
      return best.move
    },

    stepSelection(selected, direction) {
      if (selected === undefined) return first()
      const from = selectable(selected)
      const position = vec(from.position)
      const normal = vec(from.normal)
      const way = view.onSurface(position, normal, ON_SCREEN[direction])
      let closest = selected
      let distance = Infinity
      stickers.forEach((sticker, s) => {
        if (s === selected || !controls.isSelectable(s)) return
        const offset = sub(vec(sticker.position), position)
        // Which way the Sticker lies, seen square on to the selected
        // Sticker's face.
        const seen = along(offset, normal)
        if (length(seen) < EPSILON || likeness(seen, way) < WITHIN) return
        if (length(offset) < distance - EPSILON) {
          closest = s
          distance = length(offset)
        }
      })
      return closest
    },

    rotationFor(direction) {
      let best: { move: Move; likeness: number } | undefined
      for (const rotation of rotations) {
        // Rotating clockwise about an axis spins counterclockwise about its
        // opposite.
        const clockwise = likeness(view.inView(scale(vec(rotation.axis), -1)), SPIN[direction])
        for (const [sense, alike] of [[1, clockwise], [-1, -clockwise]] as const) {
          const move = smallest(rotation.name, sense)
          if (move !== undefined && alike > EPSILON && (best === undefined || alike > best.likeness)) {
            best = { move, likeness: alike }
          }
        }
      }
      if (best === undefined) throw new RangeError(`no Puzzle rotation turns the Puzzle ${direction}`)
      return best.move
    },

    snapRotations(orientation) {
      return [...nearest(orientations, orientation).rotations]
    },
  }
  const controls: Controls = Object.freeze({ ...defaults, ...overrides?.(defaults, puzzle) })

  // Where the selection starts.
  function first(): number {
    let start: { stickers: number[]; middle: Vec3; squareness: number } | undefined
    for (const face of faces) {
      const on = onFace.get(face.name) ?? []
      const choosable = on.filter((s) => controls.isSelectable(s))
      if (choosable.length === 0) continue
      const middle = scale(on.map((s) => vec(stickerAt(s).position)).reduce(add), 1 / on.length)
      const squareness = view.squareness(middle, vec(face.normal))
      if (start === undefined || squareness > start.squareness + EPSILON) start = { stickers: choosable, middle, squareness }
    }
    if (start === undefined) throw new RangeError('no Sticker can be selected')
    const { middle } = start
    const away = (s: number): number => length(sub(vec(stickerAt(s).position), middle))
    // Of Stickers as near as each other, the first the definition lists.
    return start.stickers.reduce((best, s) => (away(s) < away(best) - EPSILON ? s : best))
  }

  return controls
}
