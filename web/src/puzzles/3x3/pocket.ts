// The corners-only 2×2's model, until #62 gives the 2×2 its own module and
// #63 removes this file. It is a mode of the 3×3, so it is the 3×3's Cube
// with its face Turns cut to the corners: its 24 corner Stickers move and the
// other 30 stay frozen and hidden. The registry's 2x2 entry is made of these,
// the 3×3's definition and pocketLook.ts.
import { isCornerSticker, isRotation, type Cube, type Move } from '../../cube/index.ts'
import type { ControlOverrides } from '../../controls/index.ts'
import { CONTROL_OVERRIDES } from './controls.ts'

export { generatePocketScramble } from './scramble.ts'

/**
 * The corners-only 2×2's controls: the 3×3's, with only the corner Stickers
 * selectable. The default controls consult the final isSelectable, so the
 * selection steps from corner to corner and starts on one.
 */
export const POCKET_CONTROL_OVERRIDES: ControlOverrides = (defaults, puzzle) => {
  const overrides = CONTROL_OVERRIDES(defaults, puzzle)
  const selectable = overrides.isSelectable ?? defaults.isSelectable
  return { ...overrides, isSelectable: (s) => selectable(s) && isCornerSticker(s) }
}

/**
 * Applies Moves to the corners-only 2×2's Cube. A Puzzle rotation is rigid,
 * so it moves the frozen Stickers with the corners and a solved 2×2 stays
 * solved in any orientation; a face Turn moves only the corners
 * (Cube.applyPocket).
 */
export function applyCornersOnly(cube: Cube, moves: readonly Move[]): Cube {
  for (const move of moves) cube = isRotation(move) ? cube.apply([move]) : cube.applyPocket([move])
  return cube
}
