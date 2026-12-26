// The 3×3's control overrides (ADR 0005): where its controls differ from the
// default worked out from its definition and the camera. Everything else, the
// whole control table in spec #3 included, comes from the default.
import type { ControlOverrides } from '../../controls/index.ts'

// The faces the selection never steps between.
const APART: ReadonlySet<string> = new Set(['U', 'R'])

/**
 * The 3×3 keeps the flat layout its selection keys have always had: the top
 * face above the front face and the right face to the front's right, so the
 * selection crosses from the front to the top and to the right, but never
 * between the top and right faces, though the camera sees them meet. From
 * the top face's right edge, → stays put, as ↑ does from the right face's top
 * edge.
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
