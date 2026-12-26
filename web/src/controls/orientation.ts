// How the whole Puzzle is turned, as a unit quaternion, and the orientations
// a drag snaps to: the ones the Puzzle's own rotations reach.
import type { Move, Puzzle } from '../engine/index.ts'
import { vec } from './view.ts'

/**
 * How a drag has turned the whole Puzzle from where it started, as a unit
 * quaternion in the Puzzle's space, with positive angles counterclockwise as
 * seen from an axis's tip. A three.js Quaternion is one.
 */
export interface Orientation {
  readonly x: number
  readonly y: number
  readonly z: number
  readonly w: number
}

const IDENTITY: Orientation = { x: 0, y: 0, z: 0, w: 1 }

/** Turning by a, then by b, both about axes fixed in space. */
function then(a: Orientation, b: Orientation): Orientation {
  return {
    w: b.w * a.w - b.x * a.x - b.y * a.y - b.z * a.z,
    x: b.w * a.x + b.x * a.w + b.y * a.z - b.z * a.y,
    y: b.w * a.y - b.x * a.z + b.y * a.w + b.z * a.x,
    z: b.w * a.z + b.x * a.y - b.y * a.x + b.z * a.w,
  }
}

// How alike two orientations are: 1 for the same, falling with the angle
// between them. A quaternion and its negation are the same orientation.
const likeness = (a: Orientation, b: Orientation): number => Math.abs(a.x * b.x + a.y * b.y + a.z * b.z + a.w * b.w)

/** An orientation a drag can snap to, with the Puzzle rotations that reach it. */
export interface SquareOn {
  readonly orientation: Orientation
  readonly rotations: readonly Move[]
}

/**
 * Every orientation the Puzzle's rotations reach, each with the fewest
 * rotations that reach it. Shorter sequences come first, and among equals
 * the one whose Moves come first in the definition.
 */
export function squareOn(puzzle: Puzzle): readonly SquareOn[] {
  const axes = new Map(puzzle.definition.rotations.map((r) => [r.name, vec(r.axis)]))
  // A Move turns clockwise as seen from its axis's tip, which is a negative
  // angle by the right-hand rule.
  const rotations = puzzle.moves
    .filter((m) => m.isRotation)
    .map((move) => {
      const [x, y, z] = axes.get(move.rotation ?? '') ?? [0, 0, 0]
      const half = (-move.angle * Math.PI) / 360
      const s = Math.sin(half)
      return { move, orientation: { x: x * s, y: y * s, z: z * s, w: Math.cos(half) } }
    })
  const found: SquareOn[] = [{ orientation: IDENTITY, rotations: [] }]
  // Each round tries one more rotation after each orientation the last round
  // found, until a round finds nothing new.
  let last: readonly SquareOn[] = found
  while (last.length > 0) {
    const next: SquareOn[] = []
    for (const from of last) {
      for (const { move, orientation } of rotations) {
        const candidate = { orientation: then(from.orientation, orientation), rotations: [...from.rotations, move] }
        if (!found.some((f) => likeness(f.orientation, candidate.orientation) > 0.999)) {
          found.push(candidate)
          next.push(candidate)
        }
      }
    }
    last = next
  }
  return found
}

/** The orientation of the ones given that is nearest an orientation. */
export function nearest(orientations: readonly SquareOn[], orientation: Orientation): SquareOn {
  return orientations.reduce((best, c) =>
    likeness(c.orientation, orientation) > likeness(best.orientation, orientation) ? c : best,
  )
}
