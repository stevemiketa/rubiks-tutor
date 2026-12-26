import * as THREE from 'three'
import { describe, expect, it } from 'vitest'
import { SLOTS } from '../../cube/index.ts'
import type { PieceShape } from '../../scene/look.ts'
import { LOOK } from './look.ts'

/** The side of a Piece as drawn: its body's, scaled with it. */
function sizeOf(shape: PieceShape): number {
  shape.body.computeBoundingBox()
  return (shape.body.boundingBox ?? new THREE.Box3()).getSize(new THREE.Vector3()).x * shape.scale
}

describe('the 3x3’s Look', () => {
  const { pieces } = LOOK.shapes()

  it('places every Piece on the unit grid at its Slot, unchanged', () => {
    SLOTS.forEach((slot, p) => {
      expect(pieces[p]?.position).toEqual(slot.position)
      expect(pieces[p]?.visible).toBe(true)
    })
  })

  it('draws all 26 Pieces at one size', () => {
    const sizes = new Set(pieces.map(sizeOf))
    expect(pieces).toHaveLength(26)
    expect(sizes.size).toBe(1)
    expect(pieces.every((p) => p.visible)).toBe(true)
  })
})
