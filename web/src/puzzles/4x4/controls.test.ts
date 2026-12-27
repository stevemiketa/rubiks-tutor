// The 4×4's controls: the default worked out from its definition and the
// tutor's camera, and where it overrides that default: the thinnest Layer
// through the selection, and selections that Alt grows to turn several slabs
// at once.
import { describe, expect, it } from 'vitest'
import { DIRECTIONS, ROTATION_DIRECTIONS, controlsFor, type Direction, type Selection } from '../../controls/index.ts'
import { CAMERA } from '../../scene/look.ts'
import { CONTROL_OVERRIDES } from './controls.ts'
import { PUZZLE } from './puzzle.ts'

const { stickers } = PUZZLE.definition
const controls = controlsFor(PUZZLE, CAMERA, CONTROL_OVERRIDES)
const { growSelection, extendSelection } = controls

/** A Sticker by face and position on it, such as "F5": 0 to 15 row by row (internal/puzzles/cube4x4/doc.go). */
function named(name: string): number {
  const sticker = stickers.flatMap((st, s) => (st.face === name[0] ? [s] : []))[Number(name.slice(1))]
  if (sticker === undefined) throw new Error(`no Sticker ${name}`)
  return sticker
}

/** A Sticker's name, such as "F5". */
function nameOf(sticker: number): string {
  const face = stickers[sticker]?.face
  return `${face}${stickers.flatMap((st, s) => (st.face === face ? [s] : [])).indexOf(sticker)}`
}

const names = (selection: readonly number[]): string[] => selection.map(nameOf)
const OPPOSITE: Readonly<Record<Direction, Direction>> = { up: 'down', down: 'up', left: 'right', right: 'left' }
const inverse = (move: string): string => (move.endsWith("'") ? move.slice(0, -1) : `${move}'`)

// The Turn → makes for each row of a face, top row first, and ↑ for each
// column, left column first, as the 3×3's control table (spec #3) has them,
// with an Inner slab for each inner row and column. ← and ↓ turn the other way.
const TABLE: Readonly<Record<'F' | 'R' | 'U', { right: readonly string[]; up: readonly string[] }>> = {
  F: { right: ["U'", "2U'", '2D', 'D'], up: ["L'", "2L'", '2R', 'R'] },
  R: { right: ["U'", "2U'", '2D', 'D'], up: ["F'", "2F'", '2B', 'B'] },
  U: { right: ["B'", "2B'", '2F', 'F'], up: ["L'", "2L'", '2R', 'R'] },
}
const cases = Object.entries(TABLE).flatMap(([face, { right, up }]) =>
  [...Array(16).keys()].flatMap((position) => {
    const row = Math.floor(position / 4)
    const col = position % 4
    const turns: Record<Direction, string> = {
      right: right[row] ?? '',
      left: inverse(right[row] ?? ''),
      up: up[col] ?? '',
      down: inverse(up[col] ?? ''),
    }
    return DIRECTIONS.map((direction) => ({ sticker: `${face}${position}`, direction, move: turns[direction] }))
  }),
)

describe('the 4×4’s Turns for one selected Sticker', () => {
  it('cover every Sticker the camera sees, and every arrow', () => {
    expect(cases).toHaveLength(3 * 16 * 4)
    const selectable = stickers.flatMap((_, s) => (controls.isSelectable(s) ? [nameOf(s)] : []))
    expect(selectable.sort()).toEqual(cases.filter((c) => c.direction === 'up').map((c) => c.sticker).sort())
  })

  // Every Wide Turn through a Sticker, and M E or S through an inner one,
  // moves it just as its own slab does; the thinnest Layer wins: a face Turn
  // on the outer rows and columns, an Inner slab on the inner ones.
  it.each(cases)('$sticker, $direction: $move', ({ sticker, direction, move }) => {
    expect(controls.turnFor(named(sticker), direction).name).toBe(move)
    expect(controls.turnFor([named(sticker)], direction).name).toBe(move)
  })
})

// A grown selection covers rows and columns of a face, and an arrow turns
// every slab it covers on the arrow's axis, as one Move: → turns the rows,
// ↑ the columns. Each case is the selection's corner Stickers, top-left and
// bottom-right.
describe('the 4×4’s Turns for a grown selection', () => {
  it.each([
    // The front face's columns, with ↑.
    ['F0', 'F1', 'up', "Lw'"],
    ['F1', 'F2', 'up', "M'"],
    ['F2', 'F3', 'up', 'Rw'],
    ['F0', 'F2', 'up', "3Lw'"],
    ['F1', 'F3', 'up', '3Rw'],
    ['F5', 'F11', 'down', '3Rw\''],
    // Its rows, with →.
    ['F0', 'F4', 'right', "Uw'"],
    ['F4', 'F8', 'right', 'E'],
    ['F8', 'F12', 'right', 'Dw'],
    ['F0', 'F8', 'right', "3Uw'"],
    ['F4', 'F12', 'right', '3Dw'],
    ['F4', 'F8', 'left', "E'"],
    // A block turns its rows one way and its columns the other.
    ['F2', 'F7', 'up', 'Rw'],
    ['F2', 'F7', 'right', "Uw'"],
    ['F2', 'F7', 'down', "Rw'"],
    ['F2', 'F7', 'left', 'Uw'],
    // The right face's columns run from the front to the back.
    ['R0', 'R1', 'up', "Fw'"],
    ['R1', 'R2', 'up', "S'"],
    ['R2', 'R3', 'up', 'Bw'],
    ['R0', 'R2', 'up', "3Fw'"],
    ['R1', 'R3', 'up', '3Bw'],
    ['R4', 'R8', 'right', 'E'],
    // The top face's rows run from the back to the front.
    ['U0', 'U4', 'right', "Bw'"],
    ['U4', 'U8', 'right', 'S'],
    ['U8', 'U12', 'right', 'Fw'],
    ['U0', 'U8', 'right', "3Bw'"],
    ['U4', 'U12', 'right', '3Fw'],
    ['U1', 'U2', 'up', "M'"],
  ] as const)('%s to %s, %s: %s', (from, to, direction, move) => {
    expect(controls.turnFor(extendSelection!([named(from)], named(to)), direction).name).toBe(move)
    expect(controls.turnFor(extendSelection!([named(to)], named(from)), direction).name).toBe(move)
  })
})

describe('the 4×4’s selection', () => {
  it.each(DIRECTIONS)('starts on the top-left Sticker of the front face’s Center block, whichever way is pressed (%s)', (direction) => {
    expect(nameOf(controls.stepSelection(undefined, direction))).toBe('F5')
  })

  it.each([
    // Within a face.
    ['F5', 'right', 'F6'],
    ['F5', 'down', 'F9'],
    ['U6', 'up', 'U2'],
    ['R5', 'left', 'R4'],
    // Across the edges the front face shares with the top and right faces.
    ['F1', 'up', 'U13'],
    ['U13', 'down', 'F1'],
    ['F7', 'right', 'R4'],
    ['R4', 'left', 'F7'],
    // And at their corners.
    ['F0', 'up', 'U12'],
    ['U12', 'down', 'F0'],
    ['U15', 'down', 'F3'],
    ['F3', 'right', 'R0'],
    ['F15', 'right', 'R12'],
    ['R12', 'left', 'F15'],
    // Stopping at the outside edges.
    ['F4', 'left', 'F4'],
    ['F12', 'left', 'F12'],
    ['F12', 'down', 'F12'],
    ['F13', 'down', 'F13'],
    ['U1', 'up', 'U1'],
    ['R11', 'right', 'R11'],
  ] as const)('%s, %s: %s', (from, direction, to) => {
    expect(nameOf(controls.stepSelection(named(from), direction))).toBe(to)
  })

  // As on the 3×3 and 2×2, the top face sits above the front face and the
  // right face to the front's right, so the top and right faces never meet.
  it.each(['U3', 'U7', 'U11', 'U15'])('stays put stepping right from the top face’s right edge: %s', (from) => {
    expect(nameOf(controls.stepSelection(named(from), 'right'))).toBe(from)
  })

  it.each(['R0', 'R1', 'R2', 'R3'])('stays put stepping up from the right face’s top edge: %s', (from) => {
    expect(nameOf(controls.stepSelection(named(from), 'up'))).toBe(from)
  })

  // The default works out where the camera sees each Sticker from the
  // definition, whose 4×4 is a third bigger than the tutor draws it, so near
  // its corners the default sees the rows and columns askew. The 4×4 steps,
  // and turns, along the rows and columns of a face.
  it('steps and turns along the rows and columns of a face, which the default sees askew at its corners', () => {
    const defaults = controlsFor(PUZZLE, CAMERA)
    expect(nameOf(defaults.stepSelection(named('U12'), 'up'))).toBe('U12')
    expect(defaults.turnFor(named('U12'), 'up').name).toBe("F'")
    expect(nameOf(controls.stepSelection(named('U12'), 'up'))).toBe('U8')
    expect(controls.turnFor(named('U12'), 'up').name).toBe("L'")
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

describe('growing the 4×4’s selection with Alt', () => {
  it('adds a row or column that way, keeping the Sticker selected first', () => {
    expect(names(growSelection!([named('F5')], 'right'))).toEqual(['F5', 'F6'])
    expect(names(growSelection!([named('F5')], 'up'))).toEqual(['F5', 'F1'])
    expect(names(growSelection!([named('F5')], 'left'))).toEqual(['F5', 'F4'])
    expect(names(growSelection!([named('F5')], 'down'))).toEqual(['F5', 'F9'])
  })

  it('grows to three rows or columns and no further', () => {
    let selection: Selection = [named('F4')]
    selection = growSelection!(selection, 'right')
    selection = growSelection!(selection, 'right')
    expect(names(selection)).toEqual(['F4', 'F5', 'F6'])
    expect(names(growSelection!(selection, 'right'))).toEqual(['F4', 'F5', 'F6'])
    // Down three rows, then no further, though the face has a fourth.
    let rows: Selection = [named('F1')]
    rows = growSelection!(rows, 'down')
    rows = growSelection!(rows, 'down')
    expect(names(rows)).toEqual(['F1', 'F5', 'F9'])
    expect(names(growSelection!(rows, 'down'))).toEqual(['F1', 'F5', 'F9'])
    // Growing the other way can't pass three either.
    expect(names(growSelection!(rows, 'up'))).toEqual(['F1', 'F5', 'F9'])
  })

  it('grows rows and columns both, to a block of up to three by three', () => {
    let selection: Selection = [named('F5')]
    for (const direction of ['right', 'down', 'right', 'down', 'right', 'down'] as const) {
      selection = growSelection!(selection, direction)
    }
    expect(names(selection)).toEqual(['F5', 'F6', 'F7', 'F9', 'F10', 'F11', 'F13', 'F14', 'F15'])
  })

  it('stays on its face', () => {
    expect(names(growSelection!([named('F1')], 'up'))).toEqual(['F1'])
    expect(names(growSelection!([named('F7')], 'right'))).toEqual(['F7'])
    expect(names(growSelection!([named('U15')], 'down'))).toEqual(['U15'])
    expect(names(growSelection!([named('R4')], 'left'))).toEqual(['R4'])
  })

  // Rows and columns are the ones the camera shows: growing one Sticker of a
  // Center block takes in the Sticker the default's step that way, worked
  // out from the camera alone, would select.
  it('grows the way the camera shows each face', () => {
    const fromCamera = controlsFor(PUZZLE, CAMERA)
    for (const face of ['U', 'R', 'F']) {
      for (const s of [5, 6, 9, 10].map((n) => named(`${face}${n}`))) {
        for (const direction of DIRECTIONS) {
          expect(names(growSelection!([s], direction)), `${nameOf(s)} ${direction}`).toEqual([
            nameOf(s),
            nameOf(fromCamera.stepSelection(s, direction)),
          ])
        }
      }
    }
  })

  it('grows the way the selection keys step, within a face', () => {
    for (const s of stickers.keys()) {
      if (!controls.isSelectable(s)) continue
      for (const direction of DIRECTIONS) {
        const step = controls.stepSelection(s, direction)
        const onFace = step !== s && stickers[step]?.face === stickers[s]?.face
        expect(names(growSelection!([s], direction)), `${nameOf(s)} ${direction}`).toEqual(
          onFace ? [nameOf(s), nameOf(step)] : [nameOf(s)],
        )
      }
    }
  })
})

describe('extending the 4×4’s selection with Alt + a click', () => {
  it('selects the block from the Sticker selected first to the one clicked', () => {
    expect(names(extendSelection!([named('F5')], named('F15')))).toEqual(['F5', 'F6', 'F7', 'F9', 'F10', 'F11', 'F13', 'F14', 'F15'])
    expect(names(extendSelection!([named('F10')], named('F9')))).toEqual(['F10', 'F9'])
  })

  it('reaches three rows and columns at most, toward the clicked Sticker', () => {
    expect(names(extendSelection!([named('F0')], named('F15')))).toEqual(['F0', 'F1', 'F2', 'F4', 'F5', 'F6', 'F8', 'F9', 'F10'])
    expect(names(extendSelection!([named('U12')], named('U0')))).toEqual(['U12', 'U4', 'U8'])
  })

  it('starts again from the Sticker selected first, not from the selection as it was', () => {
    const grown = extendSelection!([named('F5')], named('F15'))
    expect(names(extendSelection!(grown, named('F1')))).toEqual(['F5', 'F1'])
  })

  it('selects only the clicked Sticker on another face', () => {
    expect(names(extendSelection!([named('F5'), named('F6')], named('R0')))).toEqual(['R0'])
  })
})

describe('the 4×4’s rotations', () => {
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
