// The default controls, worked out from a Puzzle's definition and the
// camera. The 3×3 is the example Puzzle, seen from cameras other than the
// tutor's, so these check that the controls follow the camera; the tutor's
// own camera is checked by web/src/session/controls.test.ts and drag.test.ts.
import { describe, expect, it } from 'vitest'
import { Puzzle } from '../engine/index.ts'
import { PUZZLE } from '../puzzles/3x3/index.ts'
import { DIRECTIONS, controlsFor, type Camera, type Direction, type Orientation } from './index.ts'

const { definition } = PUZZLE

// The tutor's camera sees the front, top and right faces. These see the
// front and top with the left face instead, and the right face square on.
const FRONT_TOP_RIGHT: Camera = { position: [5, 4.6, 7.6] }
const FRONT_TOP_LEFT: Camera = { position: [-5, 4.6, 7.6] }
const RIGHT_SQUARE_ON: Camera = { position: [9, 3, 3] }

/** The faces with a Sticker the learner can select, in face order. */
function selectableFaces(camera: Camera): string[] {
  const controls = controlsFor(PUZZLE, camera)
  const faces = definition.stickers.filter((_, s) => controls.isSelectable(s)).map((st) => st.face)
  return [...new Set(faces)]
}

/** A Sticker by face and position on it, such as "L7": 0 to 8 row by row (internal/puzzles/cube3x3/doc.go). */
function named(name: string): number {
  const onFace = definition.stickers.flatMap((st, s) => (st.face === name[0] ? [s] : []))
  const sticker = onFace[Number(name.slice(1))]
  if (sticker === undefined) throw new Error(`no Sticker ${name}`)
  return sticker
}

/** A Sticker's name, such as "L7". */
function nameOf(sticker: number): string {
  const { face } = definition.stickers[sticker] ?? { face: '?' }
  const onFace = definition.stickers.flatMap((st, s) => (st.face === face ? [s] : []))
  return `${face}${onFace.indexOf(sticker)}`
}

describe('isSelectable', () => {
  it('accepts the Stickers that face the camera', () => {
    expect(selectableFaces(FRONT_TOP_RIGHT)).toEqual(['U', 'R', 'F'])
    expect(selectableFaces(FRONT_TOP_LEFT)).toEqual(['U', 'F', 'L'])
  })
})

describe('turnFor', () => {
  // Seen from the front and left, the left face is laid out with the back at
  // its left edge. Its rows turn as the front's do: U' carries the top row
  // round to the right, toward the front, and E and D follow D. Its columns
  // turn with the Layers they're in: F and S lift the left face as they turn
  // clockwise, and B lifts it turning counterclockwise.
  const LEFT_FACE = {
    right: ["U' U' U'", 'E E E', 'D D D'],
    left: ['U U U', "E' E' E'", "D' D' D'"],
    up: ["B' S F", "B' S F", "B' S F"],
    down: ["B S' F'", "B S' F'", "B S' F'"],
  }
  const cases = Object.entries(LEFT_FACE).flatMap(([direction, rows]) =>
    rows.flatMap((row, r) =>
      row.split(' ').map((move, c) => ({ sticker: `L${r * 3 + c}`, direction: direction as Direction, move })),
    ),
  )

  it.each(cases)('turns the left face’s Layers the way the arrows point: $sticker, $direction: $move', ({ sticker, direction, move }) => {
    expect(controlsFor(PUZZLE, FRONT_TOP_LEFT).turnFor(named(sticker), direction).name).toBe(move)
  })

  it('rejects a Sticker the camera can’t see', () => {
    expect(() => controlsFor(PUZZLE, FRONT_TOP_LEFT).turnFor(named('R4'), 'up')).toThrow(RangeError)
  })

  // A Puzzle that grows selections (see growSelection) hands turnFor several
  // Stickers. The Layer it turns holds them all.
  it.each([
    [['L0', 'L3', 'L6'], 'up', "B'"],
    [['L6', 'L3'], 'down', 'B'],
    [['L4', 'L5'], 'right', 'E'],
    [['L4'], 'left', "E'"],
  ] as const)('turns a Layer through every selected Sticker: %j, %s: %s', (selection, direction, move) => {
    expect(controlsFor(PUZZLE, FRONT_TOP_LEFT).turnFor(selection.map(named), direction).name).toBe(move)
  })

  it('rejects a selection with a Sticker the camera can’t see, or with none', () => {
    const controls = controlsFor(PUZZLE, FRONT_TOP_LEFT)
    expect(() => controls.turnFor([named('L4'), named('R4')], 'up')).toThrow(RangeError)
    expect(() => controls.turnFor([], 'up')).toThrow(RangeError)
  })

  it('makes the Turn an override gives, and the default everywhere else', () => {
    const controls = controlsFor(PUZZLE, FRONT_TOP_LEFT, (defaults, puzzle) => ({
      turnFor: (s, direction) => (s === named('F4') ? puzzle.parseMove('S') : defaults.turnFor(s, direction)),
    }))
    expect(controls.turnFor(named('F4'), 'up').name).toBe('S')
    expect(controls.turnFor(named('F1'), 'up').name).toBe("M'")
  })
})

describe('growSelection and extendSelection', () => {
  // Only a Puzzle whose arrows turn several slabs at once grows selections,
  // with Alt, through its overrides.
  it('are no control by default, so Alt does nothing', () => {
    const controls = controlsFor(PUZZLE, FRONT_TOP_LEFT)
    expect(controls.growSelection).toBeUndefined()
    expect(controls.extendSelection).toBeUndefined()
  })

  it('are an override’s', () => {
    const controls = controlsFor(PUZZLE, FRONT_TOP_LEFT, () => ({
      growSelection: (selection) => [...selection, named('F5')],
      extendSelection: (selection, sticker) => [...selection, sticker],
    }))
    expect(controls.growSelection?.([named('F4')], 'right').map(nameOf)).toEqual(['F4', 'F5'])
    expect(controls.extendSelection?.([named('F4')], named('F3')).map(nameOf)).toEqual(['F4', 'F3'])
  })
})

describe('stepSelection', () => {
  it.each([
    ['front and left', FRONT_TOP_LEFT, 'F4'],
    ['right', RIGHT_SQUARE_ON, 'R4'],
  ] as const)('starts in the middle of the face the camera sees most squarely: %s', (_, camera, first) => {
    for (const direction of DIRECTIONS) expect(nameOf(controlsFor(PUZZLE, camera).stepSelection(undefined, direction))).toBe(first)
  })

  // Seen from the front and left, the left face is to the left of the front
  // face, with its back edge at the far left.
  it.each([
    // Within a face.
    ['F4', 'left', 'F3'],
    ['L4', 'up', 'L1'],
    // Across the edges the faces share on screen, every one of them.
    ['F3', 'left', 'L5'],
    ['L5', 'right', 'F3'],
    ['F1', 'up', 'U7'],
    ['L1', 'up', 'U3'],
    ['U3', 'left', 'L1'],
    // Stopping at the outside edges.
    ['L3', 'left', 'L3'],
    ['L7', 'down', 'L7'],
    ['F5', 'right', 'F5'],
  ] as const)('moves to the nearest Sticker that way: %s, %s: %s', (from, direction, to) => {
    expect(nameOf(controlsFor(PUZZLE, FRONT_TOP_LEFT).stepSelection(named(from), direction))).toBe(to)
  })

  it('steps only between the Stickers an override lets the learner select', () => {
    // Only the corners: positions 0, 2, 6 and 8 on each face.
    const corners = new Set(['0', '2', '6', '8'])
    const controls = controlsFor(PUZZLE, FRONT_TOP_LEFT, (defaults) => ({
      isSelectable: (s) => defaults.isSelectable(s) && corners.has(nameOf(s).slice(1)),
    }))
    expect(nameOf(controls.stepSelection(undefined, 'up'))).toBe('F0')
    expect(nameOf(controls.stepSelection(named('F0'), 'right'))).toBe('F2')
    expect(nameOf(controls.stepSelection(named('F0'), 'left'))).toBe('L2')
    expect(nameOf(controls.stepSelection(named('L2'), 'down'))).toBe('L8')
  })

  it('steps only between Stickers the learner can select', () => {
    const controls = controlsFor(PUZZLE, FRONT_TOP_LEFT)
    for (const [s] of definition.stickers.entries()) {
      if (!controls.isSelectable(s)) continue
      for (const direction of DIRECTIONS) expect(controls.isSelectable(controls.stepSelection(s, direction))).toBe(true)
    }
  })
})

describe('rotationFor', () => {
  // Seen from the right, the right face is the one facing the viewer: y still
  // turns it to the left, as U does, but z' lifts it, and x turns it
  // clockwise.
  it.each([
    ['left', 'y'],
    ['right', "y'"],
    ['up', "z'"],
    ['down', 'z'],
    ['clockwise', 'x'],
    ['counterclockwise', "x'"],
  ] as const)('turns the whole Puzzle the way the camera sees it: %s is %s seen from the right', (direction, move) => {
    expect(controlsFor(PUZZLE, RIGHT_SQUARE_ON).rotationFor(direction).name).toBe(move)
  })

  it('makes only the Puzzle’s own rotations', () => {
    const controls = controlsFor(Y_ONLY, FRONT_TOP_RIGHT)
    expect(controls.rotationFor('left').name).toBe('y')
    expect(() => controls.rotationFor('up')).toThrow(RangeError)
  })
})

// The 3×3's definition with y as its only Puzzle rotation.
const Y_ONLY = new Puzzle({
  ...definition,
  rotations: definition.rotations.filter((r) => r.name === 'y'),
  moves: definition.moves.filter((m) => m.rotation === undefined || m.rotation === 'y'),
})

// A drag that turns the whole Puzzle by an angle about an axis, counterclockwise
// as seen from the axis's tip.
function about(axis: readonly [number, number, number], degrees: number): Orientation {
  const s = Math.sin((degrees * Math.PI) / 360) / Math.hypot(...axis)
  return { x: axis[0] * s, y: axis[1] * s, z: axis[2] * s, w: Math.cos((degrees * Math.PI) / 360) }
}

describe('snapRotations', () => {
  it('snaps to the orientations the Puzzle’s own rotations reach', () => {
    const controls = controlsFor(Y_ONLY, FRONT_TOP_RIGHT)
    expect(controls.snapRotations(about([0, 1, 0], -80)).map(String)).toEqual(['y'])
    expect(controls.snapRotations(about([0, 1, 0], 170)).map(String)).toEqual(['y2'])
    // It can't turn the front up, so a drag up leaves it where it was.
    expect(controls.snapRotations(about([1, 0, 0], -90))).toEqual([])
  })

  it('reaches every orientation with the fewest rotations', () => {
    const seen = new Set<string>()
    for (const degrees of [0, 90, 180, 270]) {
      const rotations = controlsFor(Y_ONLY, FRONT_TOP_RIGHT).snapRotations(about([0, 1, 0], degrees))
      expect(rotations.length).toBeLessThanOrEqual(1)
      seen.add(Y_ONLY.solved.apply(rotations).toString())
    }
    expect(seen.size).toBe(4)
  })
})
