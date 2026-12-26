// The 2×2's control overrides (ADR 0005): where its controls differ from the
// default worked out from its definition and the camera. Everything else,
// every Turn the arrows make included, comes from the default.
import { keepFacesApart, type ControlOverrides } from '../../controls/index.ts'

/**
 * The selection never steps between the top and right faces, though the
 * camera sees them meet. The default would step → from the top face's right
 * edge onto the right face, but ← from there goes on to the front face, so
 * the step couldn't be taken back the way it was made. Kept apart, the top
 * face sits above the front face and the right face to the front's right, as
 * on the 3×3, and every step is undone by the opposite key. From the top
 * face's right edge, → stays put, as ↑ does from the right face's top edge.
 */
export const CONTROL_OVERRIDES: ControlOverrides = keepFacesApart('U', 'R')
