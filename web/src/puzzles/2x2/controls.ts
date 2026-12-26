// The 2×2's control overrides (ADR 0005): where its controls differ from the
// default worked out from its definition and the camera. Everything else,
// every Turn the arrows make included, comes from the default.
import type { ControlOverrides } from '../../controls/index.ts'

// The faces the selection never steps between.
const APART: ReadonlySet<string> = new Set(['U', 'R'])

/**
 * The selection never steps between the top and right faces, though the
 * camera sees them meet. The default would step → from the top face's right
 * edge onto the right face, but ← from there goes on to the front face, so
 * the step couldn't be taken back the way it was made. Kept apart, the top
 * face sits above the front face and the right face to the front's right, as
 * on the 3×3, and every step is undone by the opposite key. From the top
 * face's right edge, → stays put, as ↑ does from the right face's top edge.
 */
export const CONTROL_OVERRIDES: ControlOverrides = (defaults, puzzle) => {
  const faceOf = (s: number): string | undefined => puzzle.definition.stickers[s]?.face
  return {
    stepSelection(selected, direction) {
      const next = defaults.stepSelection(selected, direction)
      if (selected === undefined) return next
      const from = faceOf(selected)
      const to = faceOf(next)
      return from !== to && APART.has(from ?? '') && APART.has(to ?? '') ? selected : next
    },
  }
}
