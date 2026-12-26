// The 3×3's control overrides (ADR 0005): where its controls differ from the
// default worked out from its definition and the camera. Everything else, the
// whole control table in spec #3 included, comes from the default.
import { keepFacesApart, type ControlOverrides } from '../../controls/index.ts'

/**
 * The 3×3 keeps the flat layout its selection keys have always had: the top
 * face above the front face and the right face to the front's right, so the
 * selection crosses from the front to the top and to the right, but never
 * between the top and right faces, though the camera sees them meet. From
 * the top face's right edge, → stays put, as ↑ does from the right face's top
 * edge.
 */
export const CONTROL_OVERRIDES: ControlOverrides = keepFacesApart('U', 'R')
