// How the fixed camera sees a Puzzle, for working out which way things move
// on screen. The camera looks at the Puzzle's center, the origin, as a
// three.js camera does after lookAt: its up vector points up on screen.
import type { Vec } from '../engine/index.ts'

/** Where the camera is. It looks at the Puzzle's center. */
export interface Camera {
  /** Where the camera sits, in the Puzzle's space. */
  readonly position: Vec
  /** The direction that points up on screen; +y, as three.js has it, if omitted. */
  readonly up?: Vec
}

/** A point or direction in space, as three numbers. */
export type Vec3 = readonly [number, number, number]

export const vec = (v: Vec): Vec3 => [v[0] ?? 0, v[1] ?? 0, v[2] ?? 0]
export const add = (a: Vec3, b: Vec3): Vec3 => [a[0] + b[0], a[1] + b[1], a[2] + b[2]]
export const sub = (a: Vec3, b: Vec3): Vec3 => [a[0] - b[0], a[1] - b[1], a[2] - b[2]]
export const scale = (a: Vec3, k: number): Vec3 => [a[0] * k, a[1] * k, a[2] * k]
export const dot = (a: Vec3, b: Vec3): number => a[0] * b[0] + a[1] * b[1] + a[2] * b[2]
export const cross = (a: Vec3, b: Vec3): Vec3 => [
  a[1] * b[2] - a[2] * b[1],
  a[2] * b[0] - a[0] * b[2],
  a[0] * b[1] - a[1] * b[0],
]
export const length = (a: Vec3): number => Math.hypot(...a)
export const unit = (a: Vec3): Vec3 => scale(a, 1 / length(a))

/** How alike two directions are: the cosine of the angle between them, 1 for the same direction. */
export const likeness = (a: Vec3, b: Vec3): number => dot(a, b) / (length(a) * length(b))

/** A direction with its part along normal taken away, leaving its part along a surface that faces along normal. */
export const along = (direction: Vec3, normal: Vec3): Vec3 => sub(direction, scale(normal, dot(direction, normal)))

/** A direction on screen, as how far it goes right and up. */
export type ScreenDirection = readonly [right: number, up: number]

/** The fixed camera's view of the Puzzle. */
export class View {
  readonly #eye: Vec3
  // The camera's own axes, as three.js's lookAt sets them up: right and up
  // on screen, and back from the Puzzle's center toward the camera.
  readonly #right: Vec3
  readonly #up: Vec3
  readonly #back: Vec3

  constructor(camera: Camera) {
    this.#eye = vec(camera.position)
    this.#back = unit(this.#eye)
    this.#right = unit(cross(vec(camera.up ?? [0, 1, 0]), this.#back))
    this.#up = cross(this.#back, this.#right)
  }

  /** A direction in the camera's own terms: how far it goes right and up on screen, and toward the camera. */
  inView(direction: Vec3): Vec3 {
    return [dot(direction, this.#right), dot(direction, this.#up), dot(direction, this.#back)]
  }

  /** Whether a surface at a point, facing along normal, faces the camera, so the camera sees it. */
  faces(point: Vec3, normal: Vec3): boolean {
    return dot(sub(this.#eye, point), normal) > 0
  }

  /** How squarely the camera sees a surface at a point, facing along normal: 1 for square on, 0 or less for edge on or facing away. */
  squareness(point: Vec3, normal: Vec3): number {
    return likeness(sub(this.#eye, point), normal)
  }

  /**
   * The direction along a surface, at a point on it and facing along
   * normal, that looks on screen as if it goes the screen direction. The
   * camera must see the surface.
   */
  onSurface(point: Vec3, normal: Vec3, [right, up]: ScreenDirection): Vec3 {
    const sight = sub(point, this.#eye)
    const onScreen = add(scale(this.#right, right), scale(this.#up, up))
    // Everything that looks to lie on the line through the point the screen
    // direction draws is on the plane through the camera that holds the line
    // of sight and the screen direction. The direction wanted lies on both
    // that plane and the surface.
    const across = cross(sight, onScreen)
    const direction = unit(cross(normal, across))
    // Going one way along it looks like going the screen direction, and the
    // other way the opposite. cross(across, sight) is the screen direction
    // squared up to the line of sight.
    return dot(direction, cross(across, sight)) >= 0 ? direction : scale(direction, -1)
  }
}
