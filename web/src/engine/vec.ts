// Arithmetic on the points and directions a definition gives, for the code
// that lays a Puzzle out and looks at it: the controls, the scene and each
// Puzzle's Look. The engine checks that every Vec in a definition holds three
// numbers; these read any it lacks as zero.
import type { Vec } from './definition.ts'

/** A point or direction in space, as exactly three numbers. */
export type Vec3 = readonly [number, number, number]

/** A Vec as exactly three numbers. */
export const vec = (v: Vec): Vec3 => [v[0] ?? 0, v[1] ?? 0, v[2] ?? 0]

export function add(a: Vec, b: Vec): Vec3 {
  const [ax, ay, az] = vec(a)
  const [bx, by, bz] = vec(b)
  return [ax + bx, ay + by, az + bz]
}

export function sub(a: Vec, b: Vec): Vec3 {
  const [ax, ay, az] = vec(a)
  const [bx, by, bz] = vec(b)
  return [ax - bx, ay - by, az - bz]
}

export function scale(v: Vec, k: number): Vec3 {
  const [x, y, z] = vec(v)
  return [x * k, y * k, z * k]
}

export function dot(a: Vec, b: Vec): number {
  const [ax, ay, az] = vec(a)
  const [bx, by, bz] = vec(b)
  return ax * bx + ay * by + az * bz
}

export function cross(a: Vec, b: Vec): Vec3 {
  const [ax, ay, az] = vec(a)
  const [bx, by, bz] = vec(b)
  return [ay * bz - az * by, az * bx - ax * bz, ax * by - ay * bx]
}

/** How long a Vec is. */
export const length = (v: Vec): number => Math.hypot(...vec(v))

/** The direction a Vec points in, as a Vec one long. */
export const unit = (v: Vec): Vec3 => scale(v, 1 / length(v))
