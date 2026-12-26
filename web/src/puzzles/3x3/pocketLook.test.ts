import * as THREE from 'three'
import { describe, expect, it } from 'vitest'
import { Cube, SLOTS, type Vec } from '../../cube/index.ts'
import type { PieceShape } from '../../scene/look.ts'
import { PuzzleModel } from '../../scene/puzzleModel.ts'
import { LOOK } from './look.ts'
import { POCKET_LOOK } from './pocketLook.ts'

// The eight corner Slots: the ones whose position has no zero component.
const CORNERS = SLOTS.filter((slot) => slot.position.every((n) => n !== 0)).map((slot) => slot.name)
const NON_CORNERS = SLOTS.filter((slot) => slot.position.some((n) => n === 0)).map((slot) => slot.name)

/** The side of a Piece as drawn: its body's, scaled with it. */
function sizeOf(shape: PieceShape): number {
  shape.body.computeBoundingBox()
  return (shape.body.boundingBox ?? new THREE.Box3()).getSize(new THREE.Vector3()).x * shape.scale
}

/** How each Look draws the Piece in each Slot, by Slot name. */
const byName = (shapes: readonly PieceShape[]): Map<string, PieceShape> =>
  new Map(SLOTS.map((slot, p) => [slot.name, shapes[p] as PieceShape]))

describe('the Pocket Cube’s Look', () => {
  const layout = byName(POCKET_LOOK.shapes().pieces)

  it('shows the eight corner Pieces and hides the eighteen others', () => {
    for (const name of CORNERS) expect(layout.get(name)?.visible, name).toBe(true)
    for (const name of NON_CORNERS) expect(layout.get(name)?.visible, name).toBe(false)
    const visible = [...layout.values()].filter((p) => p.visible)
    expect(visible).toHaveLength(8)
  })

  it('enlarges the corner Pieces beyond their 3x3 size', () => {
    const cube = byName(LOOK.shapes().pieces)
    for (const name of CORNERS) {
      expect(sizeOf(layout.get(name)!)).toBeGreaterThan(sizeOf(cube.get(name)!))
    }
  })

  it('pulls each corner toward the centre, keeping its octant', () => {
    for (const slot of SLOTS.filter((s) => CORNERS.includes(s.name))) {
      const at = layout.get(slot.name)!.position
      // Same sign on every axis as the Slot: still the same corner of the Cube.
      slot.position.forEach((n, i) => expect(Math.sign(at[i]!)).toBe(Math.sign(n)))
      // Closer to the centre than the 3x3 grid position it came from.
      const distance = (v: readonly number[]): number => Math.hypot(...v)
      expect(distance(at)).toBeLessThan(distance(slot.position as Vec))
    }
  })

  it('makes the eight corners a true 2x2x2: two along an axis just meet at the centre', () => {
    // UFR and DFR share the front-right edge but opposite U/D: their facing
    // surfaces should touch at (or near) the centre plane, with only the gap
    // between them, not overlap and not a 3x3's worth of space.
    const ufr = layout.get('UFR')!
    const dfr = layout.get('DFR')!
    const gap = ufr.position[1]! - sizeOf(ufr) / 2 - (dfr.position[1]! + sizeOf(dfr) / 2)
    expect(gap).toBeGreaterThanOrEqual(0) // They don't overlap.
    expect(gap).toBeLessThan(0.1) // They meet at the centre, bar the black gap.
  })
})

// Whether an Object3D is shown (it and every ancestor visible).
const shown = (object: THREE.Object3D): boolean => {
  for (let o: THREE.Object3D | null = object; o; o = o.parent) if (!o.visible) return false
  return true
}

describe('PuzzleModel for the Pocket Cube', () => {
  function pocket(): PuzzleModel {
    const model = new PuzzleModel(POCKET_LOOK, '#11131a', 'dark')
    model.show(Cube.solved().state)
    model.updateMatrixWorld(true)
    return model
  }
  // The model's group for the Piece in a Slot.
  const pieceIn = (model: PuzzleModel, slot: string): THREE.Object3D =>
    model.getObjectByName(POCKET_LOOK.puzzle.definition.pieces[SLOTS.findIndex((s) => s.name === slot)]!.name)!

  it('draws the eight corner Pieces and hides the eighteen others', () => {
    const model = pocket()
    for (const slot of SLOTS) {
      expect(shown(pieceIn(model, slot.name)), slot.name).toBe(CORNERS.includes(slot.name))
    }
  })

  it('enlarges the corner Pieces beyond the 3x3 and pulls them in to meet at the centre', () => {
    const pocketModel = pocket()
    const cubeModel = new PuzzleModel(LOOK, '#11131a', 'dark')
    cubeModel.show(Cube.solved().state)
    cubeModel.updateMatrixWorld(true)

    for (const name of CORNERS) {
      const scale = (m: PuzzleModel): number => pieceIn(m, name).getWorldScale(new THREE.Vector3()).x
      expect(scale(pocketModel)).toBeGreaterThan(scale(cubeModel))
      const centre = (m: PuzzleModel): number => pieceIn(m, name).getWorldPosition(new THREE.Vector3()).length()
      expect(centre(pocketModel)).toBeLessThan(centre(cubeModel))
    }
  })

  it('shows the 24 corner Stickers and no others', () => {
    const model = pocket()
    const stickerMeshes: THREE.Mesh[] = []
    model.traverse((o) => {
      if (o instanceof THREE.Mesh && PuzzleModel.stickerOf(o) !== undefined) stickerMeshes.push(o)
    })
    expect(stickerMeshes).toHaveLength(54) // All 54 exist...
    expect(stickerMeshes.filter(shown)).toHaveLength(24) // ...but only the corners' 24 show.
  })
})
