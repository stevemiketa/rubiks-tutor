// Shapes a Puzzle's Look builds its Pieces and Stickers from (ADR 0005,
// "Views"), shared so no Look copies another's. It loads three.js, so only
// the Looks import it, never the session.
import * as THREE from 'three'
import { add, scale, type Vec, type Vec3 } from '../engine/index.ts'

/** A flat square of side size with rounded corners of this radius, centered on the origin and facing +z. */
export function roundedSquare(size: number, radius: number): THREE.Shape {
  const h = size / 2
  const shape = new THREE.Shape()
  shape.moveTo(-h + radius, -h)
  shape.lineTo(h - radius, -h)
  shape.quadraticCurveTo(h, -h, h, -h + radius)
  shape.lineTo(h, h - radius)
  shape.quadraticCurveTo(h, h, h - radius, h)
  shape.lineTo(-h + radius, h)
  shape.quadraticCurveTo(-h, h, -h, h - radius)
  shape.lineTo(-h, -h + radius)
  shape.quadraticCurveTo(-h, -h, -h + radius, -h)
  return shape
}

/**
 * The corners of a square of side size centered on c, facing along normal,
 * which must be along one of the axes, in order round it: for a still
 * picture's outlines.
 */
export function square(c: Vec, normal: Vec, size: number): Vec3[] {
  const axis = normal.findIndex((n) => n !== 0)
  const e = (i: number): Vec3 => [i === 0 ? 1 : 0, i === 1 ? 1 : 0, i === 2 ? 1 : 0]
  const a = scale(e((axis + 1) % 3), size / 2)
  const b = scale(e((axis + 2) % 3), size / 2)
  return [add(a, b), add(a, scale(b, -1)), scale(add(a, b), -1), add(scale(a, -1), b)].map((k) => add(c, k))
}
