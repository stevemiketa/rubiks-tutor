import * as THREE from 'three'
import { describe, expect, it } from 'vitest'
import type { Vec } from '../engine/index.ts'
import { pieceBody, stickerShapes } from './look.ts'

/** The six ways a Cube's Stickers face. */
const NORMALS: readonly Vec[] = [
  [1, 0, 0],
  [-1, 0, 0],
  [0, 1, 0],
  [0, -1, 0],
  [0, 0, 1],
  [0, 0, -1],
]

/** A shape's size along each axis, as drawn. */
function sizeOf(geometry: THREE.BufferGeometry): THREE.Vector3 {
  geometry.computeBoundingBox()
  return (geometry.boundingBox ?? new THREE.Box3()).getSize(new THREE.Vector3())
}

const vec = (v: Vec): THREE.Vector3 => new THREE.Vector3(v[0], v[1], v[2])

// How far a point is out along normal, after checking it lies on the line
// from the Piece's center that way.
function outAlong(point: Vec, normal: Vec): number {
  const out = vec(point).dot(vec(normal))
  expect(vec(point).distanceTo(vec(normal).multiplyScalar(out))).toBeLessThan(1e-9)
  return out
}

/** This folder's source, by file, bar its tests. */
const SOURCES = import.meta.glob<string>(['./*.ts', '!./*.test.ts'], { query: '?raw', import: 'default', eager: true })

describe('the Cube visuals', () => {
  const half = sizeOf(pieceBody()).x / 2

  it('draw each Sticker on its side of its Piece, facing out, just proud of the body', () => {
    const shapes = stickerShapes(NORMALS.map((normal) => ({ normal })))
    expect(shapes).toHaveLength(NORMALS.length)
    shapes.forEach((shape, s) => {
      const normal = NORMALS[s]!
      expect(shape.normal).toEqual(normal)
      const out = outAlong(shape.position, normal)
      expect(out).toBeGreaterThan(half)
      expect(out).toBeLessThan(half + 0.01)
    })
  })

  // The scene draws one marker, on whichever Sticker is selected, so it must
  // show round any Sticker without covering it or hanging off the Piece.
  it('ring each Sticker with the selection marker, prouder still, inside its side of the Piece', () => {
    const body = sizeOf(pieceBody())
    stickerShapes(NORMALS.map((normal) => ({ normal }))).forEach((shape, s) => {
      const normal = NORMALS[s]!
      const out = outAlong(shape.markerPosition, normal)
      expect(out).toBeGreaterThan(outAlong(shape.position, normal))
      expect(out).toBeLessThan(half + 0.01)
      const surface = sizeOf(shape.surface)
      const marker = sizeOf(shape.marker)
      for (const axis of ['x', 'y'] as const) {
        expect(marker[axis]).toBeGreaterThan(surface[axis])
        expect(marker[axis]).toBeLessThan(body[axis])
      }
    })
  })

  // Puzzles share components, never each other's modules (ADR 0006), so a
  // component that knew one Puzzle would tie the others to it.
  it('name no Puzzle and import nothing from a Puzzle’s module', () => {
    expect(Object.keys(SOURCES)).not.toHaveLength(0)
    for (const [file, source] of Object.entries(SOURCES)) {
      expect(source, file).not.toMatch(/(?:from|import)\s*\(?\s*['"][^'"]*\/puzzles\//)
      expect(source, file).not.toMatch(/\b\d[x×]\d\b|pyraminx|megaminx|mirror cube/i)
    }
  })
})
