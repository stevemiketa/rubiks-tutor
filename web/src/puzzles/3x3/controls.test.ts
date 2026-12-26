// Where the 3×3's controls differ from the default worked out from its
// definition and the tutor's camera.
import { describe, expect, it } from 'vitest'
import { controlsFor } from '../../controls/index.ts'
import { CAMERA } from '../../scene/look.ts'
import { CONTROL_OVERRIDES, PUZZLE } from './index.ts'

const { stickers } = PUZZLE.definition

/** A Sticker by face and position on it, such as "U5": 0 to 8 row by row (internal/puzzles/cube3x3/doc.go). */
function named(name: string): number {
  const sticker = stickers.flatMap((st, s) => (st.face === name[0] ? [s] : []))[Number(name.slice(1))]
  if (sticker === undefined) throw new Error(`no Sticker ${name}`)
  return sticker
}

/** A Sticker's name, such as "U5". */
function nameOf(sticker: number): string {
  const face = stickers[sticker]?.face
  return `${face}${stickers.flatMap((st, s) => (st.face === face ? [s] : [])).indexOf(sticker)}`
}

// The tutor's camera sees the top face's right edge meet the right face's
// top edge. The default steps across it, as across every edge the camera
// sees; the 3×3 keeps the flat layout its controls have always had, with the
// top face above the front face and the right face to the front's right, so
// the top and right faces don't meet.
describe('the 3×3’s selection', () => {
  it('by default would step between the top and right faces', () => {
    const defaults = controlsFor(PUZZLE, CAMERA)
    expect(nameOf(defaults.stepSelection(named('U5'), 'right'))).toBe('R1')
    expect(nameOf(defaults.stepSelection(named('R1'), 'up'))).toBe('U5')
  })

  it.each(['U2', 'U5', 'U8'])('stays put stepping right from the top face’s right edge: %s', (from) => {
    expect(nameOf(controlsFor(PUZZLE, CAMERA, CONTROL_OVERRIDES).stepSelection(named(from), 'right'))).toBe(from)
  })

  it.each(['R0', 'R1', 'R2'])('stays put stepping up from the right face’s top edge: %s', (from) => {
    expect(nameOf(controlsFor(PUZZLE, CAMERA, CONTROL_OVERRIDES).stepSelection(named(from), 'up'))).toBe(from)
  })
})
