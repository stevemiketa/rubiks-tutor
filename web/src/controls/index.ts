// The controls every Puzzle gets by default (ADR 0005), worked out from its
// definition and the camera, knowing nothing about any one Puzzle. A
// Puzzle's module overrides them only where the result feels wrong.
//
// Import only from here.
export {
  DIRECTIONS,
  ROTATION_DIRECTIONS,
  controlsFor,
  keepFacesApart,
  selectionOf,
  type ControlOverrides,
  type Controls,
  type Direction,
  type RotationDirection,
  type Selection,
} from './controls.ts'
export type { Orientation } from './orientation.ts'
export type { Camera } from './view.ts'
