// The 2×2's controls: the default worked out from its definition and the
// tutor's camera, and where it overrides that default.
import { describe, expect, it } from 'vitest'
import { DIRECTIONS, ROTATION_DIRECTIONS, controlsFor, type Direction } from '../../controls/index.ts'
import { CAMERA } from '../../scene/look.ts'
import { CONTROL_OVERRIDES, PUZZLE } from './index.ts'

const { stickers } = PUZZLE.definition
const controls = controlsFor(PUZZLE, CAMERA, CONTROL_OVERRIDES)

/** A Sticker by face and position on it, such as "U3": 0 to 3 row by row (internal/puzzles/cube2x2/doc.go). */
function named(name: string): number {
  const sticker = stickers.flatMap((st, s) => (st.face === name[0] ? [s] : []))[Number(name.slice(1))]
  if (sticker === undefined) throw new Error(`no Sticker ${name}`)
  return sticker
}

/** A Sticker's name, such as "U3". */
function nameOf(sticker: number): string {
  const face = stickers[sticker]?.face
  return `${face}${stickers.flatMap((st, s) => (st.face === face ? [s] : [])).indexOf(sticker)}`
}

const OPPOSITE: Readonly<Record<Direction, Direction>> = { up: 'down', down: 'up', left: 'right', right: 'left' }

// The Turns the 3×3's control table (spec #3) gives its corner Stickers, which
// turn the same Layers as the 2×2's: → for each row of a face, top row first,
// and ↑ for each column, left column first. ← and ↓ turn the other way.
const TABLE: Readonly<Record<'F' | 'R' | 'U', { right: readonly string[]; up: readonly string[] }>> = {
  F: { right: ["U'", 'D'], up: ["L'", 'R'] },
  R: { right: ["U'", 'D'], up: ["F'", 'B'] },
  U: { right: ["B'", 'F'], up: ["L'", 'R'] },
}
const inverse = (move: string): string => (move.endsWith("'") ? move.slice(0, -1) : `${move}'`)
const cases = Object.entries(TABLE).flatMap(([face, { right, up }]) =>
  [0, 1, 2, 3].flatMap((position) => {
    const row = Math.floor(position / 2)
    const col = position % 2
    const turns: Record<Direction, string> = {
      right: right[row] ?? '',
      left: inverse(right[row] ?? ''),
      up: up[col] ?? '',
      down: inverse(up[col] ?? ''),
    }
    return DIRECTIONS.map((direction) => ({ sticker: `${face}${position}`, direction, move: turns[direction] }))
  }),
)

describe('the 2×2’s Turns', () => {
  it('cover every Sticker the camera sees, and every arrow', () => {
    expect(cases).toHaveLength(3 * 4 * 4)
    const selectable = stickers.flatMap((_, s) => (controls.isSelectable(s) ? [nameOf(s)] : []))
    expect(selectable.sort()).toEqual(cases.filter((c) => c.direction === 'up').map((c) => c.sticker).sort())
  })

  it.each(cases)('$sticker, $direction: $move', ({ sticker, direction, move }) => {
    expect(controls.turnFor(named(sticker), direction).name).toBe(move)
  })
})

describe('the 2×2’s selection', () => {
  it.each(DIRECTIONS)('starts on the front face’s top-left Sticker, whichever way is pressed (%s)', (direction) => {
    expect(nameOf(controls.stepSelection(undefined, direction))).toBe('F0')
  })

  it.each([
    // Within a face.
    ['F0', 'right', 'F1'],
    ['F1', 'down', 'F3'],
    ['U2', 'up', 'U0'],
    ['R0', 'right', 'R1'],
    // Across the edges the front face shares with the top and right faces.
    ['F0', 'up', 'U2'],
    ['U3', 'down', 'F1'],
    ['F1', 'right', 'R0'],
    ['R2', 'left', 'F3'],
    // Stopping at the outside edges.
    ['F0', 'left', 'F0'],
    ['F2', 'down', 'F2'],
    ['U0', 'up', 'U0'],
    ['R1', 'right', 'R1'],
  ] as const)('%s, %s: %s', (from, direction, to) => {
    expect(nameOf(controls.stepSelection(named(from), direction))).toBe(to)
  })

  // The camera sees the top face's right edge meet the right face's top edge,
  // and the default steps across it: → from the top face to the right face.
  // But ← from there goes on to the front face, not back, so the step can't
  // be undone the way it was made. The 2×2 keeps those faces apart, as the
  // 3×3 does.
  it('by default would step between the top and right faces, one way and not back', () => {
    const defaults = controlsFor(PUZZLE, CAMERA)
    expect(nameOf(defaults.stepSelection(named('U3'), 'right'))).toBe('R0')
    expect(nameOf(defaults.stepSelection(named('R0'), 'left'))).toBe('F1')
  })

  it.each(['U1', 'U3'])('stays put stepping right from the top face’s right edge: %s', (from) => {
    expect(nameOf(controls.stepSelection(named(from), 'right'))).toBe(from)
  })

  it.each(['R0', 'R1'])('stays put stepping up from the right face’s top edge: %s', (from) => {
    expect(nameOf(controls.stepSelection(named(from), 'up'))).toBe(from)
  })

  it('takes every step back with the opposite key', () => {
    for (const from of stickers.keys()) {
      if (!controls.isSelectable(from)) continue
      for (const direction of DIRECTIONS) {
        const to = controls.stepSelection(from, direction)
        if (to === from) continue
        expect(nameOf(controls.stepSelection(to, OPPOSITE[direction])), `${nameOf(from)} ${direction} ${nameOf(to)}`).toBe(
          nameOf(from),
        )
      }
    }
  })
})

describe('the 2×2’s rotations', () => {
  it.each([
    ['left', 'y'],
    ['right', "y'"],
    ['up', 'x'],
    ['down', "x'"],
    ['clockwise', 'z'],
    ['counterclockwise', "z'"],
  ] as const)('rotate %s with %s', (direction, move) => {
    expect(controls.rotationFor(direction).name).toBe(move)
  })

  it('offer all six Puzzle rotations', () => {
    expect(ROTATION_DIRECTIONS.map((d) => controls.rotationFor(d).name).sort()).toEqual(['x', "x'", 'y', "y'", 'z', "z'"])
  })
})

// A drag ends on whichever of the 2×2's square-on orientations is nearest.
describe('the 2×2’s drag snapping', () => {
  const DEG = Math.PI / 180
  const about = (axis: readonly number[], degrees: number) => {
    const s = Math.sin((degrees * DEG) / 2) / Math.hypot(...axis)
    return { x: (axis[0] ?? 0) * s, y: (axis[1] ?? 0) * s, z: (axis[2] ?? 0) * s, w: Math.cos((degrees * DEG) / 2) }
  }
  const then = (a: ReturnType<typeof about>, b: ReturnType<typeof about>) => ({
    w: b.w * a.w - b.x * a.x - b.y * a.y - b.z * a.z,
    x: b.w * a.x + b.x * a.w + b.y * a.z - b.z * a.y,
    y: b.w * a.y - b.x * a.z + b.y * a.w + b.z * a.x,
    z: b.w * a.z + b.x * a.y - b.y * a.x + b.z * a.w,
  })

  it('records the 2×2’s own Puzzle rotations', () => {
    const rotations = controls.snapRotations(about([0, 1, 0], -80))
    expect(rotations.map((m) => m.name)).toEqual(['y'])
    expect(rotations.every((m) => m.puzzle === PUZZLE)).toBe(true)
  })

  it('snaps to each of its 24 rotations, with at most two Puzzle rotations', () => {
    const seen = new Set<string>()
    const turns = [0, 90, 180, 270]
    for (const a of turns) for (const b of turns) for (const c of turns) {
      const rotations = controls.snapRotations(then(then(about([0, 1, 0], a), about([1, 0, 0], b)), about([0, 0, 1], c)))
      expect(rotations.length).toBeLessThanOrEqual(2)
      seen.add(PUZZLE.solved.apply(rotations).toString())
    }
    expect(seen.size).toBe(24)
  })
})
