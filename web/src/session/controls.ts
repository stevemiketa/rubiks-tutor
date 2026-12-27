// The tutor's controls: which Layer an arrow turns through the selected
// Sticker, which Puzzle rotation each rotation control makes, how keys move
// the selection, and which Puzzle rotations a drag of the whole Puzzle
// records. Each Puzzle's are worked out from its definition and the tutor's
// camera, with its module's overrides (web/src/controls, ADR 0005), and
// controlsOf gives them for a Puzzle by its id. A Sticker is its index in the
// Puzzle's definition, and each Move is one of the Puzzle's own. The
// selection is a position on screen, not a Piece, so the mapping depends only
// on where the Sticker is and never on the Puzzle's colors, and it still
// holds after a Puzzle rotation.
import { controlsFor, type Controls, type Direction, type RotationDirection } from '../controls/index.ts'
import { puzzleOf, type PuzzleId } from '../puzzles/registry.ts'
import { CAMERA } from '../scene/look.ts'

export {
  DIRECTIONS,
  ROTATION_DIRECTIONS,
  type Controls,
  type Direction,
  type Orientation,
  type RotationDirection,
  type Selection,
} from '../controls/index.ts'

// Each registered Puzzle's controls, built the first time they are needed.
const CONTROLS = new Map<PuzzleId, Controls>()

/**
 * The tutor's controls for a registered Puzzle, seen from the tutor's camera:
 * whether a Sticker can be selected, the Turn an arrow makes, where the
 * selection keys step, the Puzzle rotation each rotation control makes, and
 * what a drag of the whole Puzzle records (see Controls). The Puzzle is the
 * Session's, so a Move they give is one of its own.
 */
export function controlsOf(puzzle: PuzzleId): Controls {
  let controls = CONTROLS.get(puzzle)
  if (controls === undefined) {
    const entry = puzzleOf(puzzle)
    controls = controlsFor(entry.puzzle, CAMERA, entry.controlOverrides)
    CONTROLS.set(puzzle, controls)
  }
  return controls
}

/** The parts of a keyboard event the controls read. A KeyboardEvent is one. */
export interface KeyPress {
  readonly key: string
  /** Where the key is on the keyboard, such as 'KeyW', whatever it types. */
  readonly code?: string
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
  | { readonly kind: 'grow-selection'; readonly direction: Direction }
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

// The same keys with Alt, which grow the selection, by where they are on the
// keyboard (KeyboardEvent.code): on a Mac, Option + W types "∑", not "w".
const GROW_KEYS: Readonly<Record<string, Direction>> = { KeyW: 'up', KeyA: 'left', KeyS: 'down', KeyD: 'right' }

/**
 * The Command a key asks for, if any:
 * - an arrow turns a Layer through the selected Sticker, and Shift + an
 *   arrow rotates the whole Cube
 * - W, A, S and D move the selection, and Esc clears it
 * - Alt + W, A, S or D grows the selection, on a Puzzle that grows
 *   selections (Tutor.commandFor leaves it to the browser on the others)
 * - Ctrl/Cmd+Z undoes and Shift+Ctrl/Cmd+Z redoes
 * - Space plays or pauses Playback
 *
 * Other keys held with Ctrl, Cmd or Alt are left to the browser, which uses
 * them for its own shortcuts. Alt + an arrow is one of them: Alt + ← is Back
 * on Windows and Linux.
 */
export function commandForKey(press: KeyPress): Command | undefined {
  if (press.altKey) {
    const grow = GROW_KEYS[press.code ?? '']
    if (grow === undefined || press.shiftKey || press.ctrlKey || press.metaKey) return undefined
    return { kind: 'grow-selection', direction: grow }
  }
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
