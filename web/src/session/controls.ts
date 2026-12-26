// The tutor's controls: which Layer an arrow turns through the selected
// Sticker, which Cube rotation each rotation control makes, how keys move
// the selection, and which Cube rotations a drag of the whole Cube records.
// They are the 3×3's controls, worked out from its definition
// and the tutor's camera, with the 3×3's overrides (web/src/controls, ADR
// 0005), in the cube model's terms. The selection is a position on screen,
// not a Piece, so the mapping depends only on where the Sticker is and never
// on the Cube's colors, and it still holds after a Cube rotation.
import { DEFAULT_PUZZLE, isLiveSticker, parseMove, type Move, type Puzzle, type Sticker } from '../cube/index.ts'
import {
  controlsFor,
  type Controls,
  type Direction,
  type Orientation,
  type RotationDirection,
} from '../controls/index.ts'
import { CONTROL_OVERRIDES, PUZZLE } from '../puzzles/3x3/index.ts'
import { CAMERA } from '../scene/look.ts'

export {
  DIRECTIONS,
  ROTATION_DIRECTIONS,
  type Direction,
  type Orientation,
  type RotationDirection,
} from '../controls/index.ts'

// Each Puzzle's controls: the 3×3's, letting the learner select only the
// Puzzle's Live Stickers, which on the Pocket Cube are only its corners
// (2x2 workaround).
const CONTROLS = new Map<Puzzle, Controls>()

function controlsOf(puzzle: Puzzle): Controls {
  let controls = CONTROLS.get(puzzle)
  if (controls === undefined) {
    controls = controlsFor(PUZZLE, CAMERA, (defaults, cube3x3) => {
      const overrides = CONTROL_OVERRIDES(defaults, cube3x3)
      const selectable = overrides.isSelectable ?? defaults.isSelectable
      return { ...overrides, isSelectable: (s) => selectable(s) && isLiveSticker(puzzle, s) }
    })
    CONTROLS.set(puzzle, controls)
  }
  return controls
}

/**
 * The Cube rotation that turns the whole Cube one way, the one that turns it
 * most nearly that way as the camera sees it: y turns as U does, so the
 * front goes left; x turns as R does, so the front goes up; z turns as F
 * does. Shift + an arrow makes the first four.
 */
export function rotationFor(direction: RotationDirection): Move {
  return parseMove(controlsOf(DEFAULT_PUZZLE).rotationFor(direction).name)
}

/**
 * The Cube rotations to record when a drag of the empty space around the
 * Cube ends. The drag turns the whole Cube freely, and when it ends the Cube
 * snaps to the nearest square-on orientation; these are the fewest Cube
 * rotations, at most two, that turn it there from where the drag started, or
 * none if that is where it started. The 3D scene owns the dragging; this
 * works out what to record.
 */
export function snapRotations(orientation: Orientation): Move[] {
  return controlsOf(DEFAULT_PUZZLE)
    .snapRotations(orientation)
    .map((m) => parseMove(m.name))
}

/** The parts of a keyboard event the controls read. A KeyboardEvent is one. */
export interface KeyPress {
  readonly key: string
  readonly shiftKey?: boolean
  readonly ctrlKey?: boolean
  readonly metaKey?: boolean
  readonly altKey?: boolean
}

/** Something the learner asks the tutor to do, from a key or a button. Tutor.run does it. */
export type Command =
  | { readonly kind: 'turn'; readonly direction: Direction }
  | { readonly kind: 'rotate'; readonly direction: RotationDirection }
  | { readonly kind: 'step-selection'; readonly direction: Direction }
  | { readonly kind: 'clear-selection' }
  | { readonly kind: 'undo' }
  | { readonly kind: 'redo' }
  | { readonly kind: 'play-pause' }

const ARROWS: Readonly<Record<string, Direction>> = {
  ArrowUp: 'up',
  ArrowDown: 'down',
  ArrowLeft: 'left',
  ArrowRight: 'right',
}

// The keys that move the selection, for choosing a Sticker without a mouse.
// The arrows are taken by Turns, so these sit where the left hand rests.
const SELECTION_KEYS: Readonly<Record<string, Direction>> = { w: 'up', a: 'left', s: 'down', d: 'right' }

/**
 * The Command a key asks for, if any:
 * - an arrow turns a Layer through the selected Sticker, and Shift + an
 *   arrow rotates the whole Cube
 * - W, A, S and D move the selection, and Esc clears it
 * - Ctrl/Cmd+Z undoes and Shift+Ctrl/Cmd+Z redoes
 * - Space plays or pauses Playback
 *
 * Other keys held with Ctrl, Cmd or Alt are left to the browser, which uses
 * them for its own shortcuts.
 */
export function commandForKey(press: KeyPress): Command | undefined {
  if (press.altKey) return undefined
  // Letters arrive in upper case with Shift or Caps Lock.
  const key = press.key.length === 1 ? press.key.toLowerCase() : press.key
  if (press.ctrlKey || press.metaKey) {
    if (key !== 'z') return undefined
    return { kind: press.shiftKey ? 'redo' : 'undo' }
  }
  const arrow = ARROWS[key]
  if (arrow !== undefined) {
    return press.shiftKey ? { kind: 'rotate', direction: arrow } : { kind: 'turn', direction: arrow }
  }
  if (key === 'Escape') return { kind: 'clear-selection' }
  if (key === ' ' && !press.shiftKey) return { kind: 'play-pause' }
  const step = SELECTION_KEYS[key]
  if (step !== undefined && !press.shiftKey) return { kind: 'step-selection', direction: step }
  return undefined
}

/**
 * Whether a Sticker can be selected on a Puzzle: it faces the camera, which
 * on the 3x3 means it is on the front, right or top face, and it is a Live
 * Sticker — every Sticker on the 3x3, but only the corner Stickers on the
 * Pocket Cube, never a Phantom Sticker.
 */
export function isSelectable(sticker: Sticker, puzzle: Puzzle = DEFAULT_PUZZLE): boolean {
  return controlsOf(puzzle).isSelectable(sticker)
}

/**
 * The Turn an arrow makes for the selected Sticker: the Turn of a Layer
 * through it that moves it most nearly the way the arrow points on screen,
 * which gives the control table in spec #3. Throws a RangeError for a
 * Sticker that isn't selectable.
 */
export function turnFor(sticker: Sticker, direction: Direction): Move {
  return parseMove(controlsOf(DEFAULT_PUZZLE).turnFor(sticker, direction).name)
}

/**
 * The Sticker next to the selected one in a direction, for choosing a
 * Sticker from the keyboard: the nearest selectable Sticker that way on
 * screen, crossing between faces where they meet (top and front, front and
 * right, but not top and right, which the 3×3 keeps apart) and staying put
 * at the outside edges. On the Pocket Cube it skips the Phantom Stickers, so
 * it steps corner to corner. With nothing selected it starts at the front
 * face's center, or its top-left corner on the Pocket Cube, which has no
 * center. Throws a RangeError for a selected Sticker that isn't selectable.
 */
export function stepSelection(
  selected: Sticker | undefined,
  direction: Direction,
  puzzle: Puzzle = DEFAULT_PUZZLE,
): Sticker {
  return controlsOf(puzzle).stepSelection(selected, direction)
}
