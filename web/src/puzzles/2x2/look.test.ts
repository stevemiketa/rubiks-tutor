import { createElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import * as THREE from 'three'
import { describe, expect, it } from 'vitest'
import { PLASTIC, paintOf, type Look } from '../../scene/look.ts'
import { PuzzleModel } from '../../scene/puzzleModel.ts'
import { PuzzlePicture } from '../../scene/PuzzlePicture.tsx'
import { LOOK as CUBE_3X3_LOOK } from '../3x3/look.ts'
import { PUZZLE } from './index.ts'
import { LOOK } from './look.ts'

const { definition } = PUZZLE

function model(look: Look = LOOK): PuzzleModel {
  const m = new PuzzleModel(look, '#11131a', 'dark')
  m.show(look.puzzle.solved)
  m.updateMatrixWorld(true)
  return m
}

// Whether an Object3D is shown: it and every ancestor visible.
const shown = (object: THREE.Object3D): boolean => {
  for (let o: THREE.Object3D | null = object; o; o = o.parent) if (!o.visible) return false
  return true
}

// Each Piece's black body as drawn, in the Puzzle's space, by Piece index.
function bodies(m: PuzzleModel, look: Look = LOOK): THREE.Box3[] {
  return look.puzzle.definition.pieces.map((piece) => {
    const place = m.getObjectByName(piece.name)
    const body = place?.children.find((c) => c instanceof THREE.Mesh && PuzzleModel.stickerOf(c) === undefined)
    if (body === undefined) throw new Error(`no body for ${piece.name}`)
    return new THREE.Box3().setFromObject(body)
  })
}

// Each Sticker's mesh, by Sticker index.
function stickerMeshes(m: PuzzleModel): THREE.Mesh[] {
  const meshes: THREE.Mesh[] = []
  m.traverse((o) => {
    const s = PuzzleModel.stickerOf(o)
    if (s !== undefined && o instanceof THREE.Mesh) meshes[s] = o
  })
  return meshes
}

// How far the drawn Puzzle reaches from its center along each axis.
const reach = (boxes: readonly THREE.Box3[]): number =>
  Math.max(...boxes.flatMap((b) => [...b.max.toArray(), ...b.min.toArray().map((n) => -n)]))

const vec = (v: readonly number[]): THREE.Vector3 => new THREE.Vector3(v[0], v[1], v[2])

describe('the 2x2’s Look', () => {
  it('draws its eight Pieces with their 24 Stickers, every one shown', () => {
    const m = model()
    for (const piece of definition.pieces) expect(shown(m.getObjectByName(piece.name)!), piece.name).toBe(true)
    const meshes = stickerMeshes(m)
    expect(meshes.filter(Boolean)).toHaveLength(24)
    expect(meshes.every(shown)).toBe(true)
  })

  it('makes a true 2x2x2: each Piece fills its eighth of the Cube, and the eight meet at the center', () => {
    const boxes = bodies(model())
    const size = boxes[0]!.getSize(new THREE.Vector3()).x
    definition.pieces.forEach((piece, p) => {
      const box = boxes[p]!
      // A cube, all the same size, in the eighth the definition puts it in.
      const center = box.getCenter(new THREE.Vector3())
      expect(box.getSize(new THREE.Vector3()).toArray().map((n) => n.toFixed(9))).toEqual(Array(3).fill(size.toFixed(9)))
      piece.position.forEach((n, i) => expect(Math.sign(center.getComponent(i)), piece.name).toBe(Math.sign(n)))
      // Its inside corner is at the center, bar half the black gap between Pieces on each axis.
      const inside = new THREE.Vector3(...piece.position.map((n, i) => (n > 0 ? box.min : box.max).getComponent(i)))
      for (const n of inside.toArray()) {
        expect(Math.abs(n), piece.name).toBeGreaterThan(0)
        expect(Math.abs(n), piece.name).toBeLessThan(size * 0.05)
      }
    })
  })

  it('reads as the same size as the 3x3 from the fixed camera', () => {
    const cube3x3 = reach(bodies(model(CUBE_3X3_LOOK), CUBE_3X3_LOOK))
    expect(Math.abs(reach(bodies(model())) - cube3x3)).toBeLessThan(cube3x3 * 0.01)
  })

  it('draws each Sticker on the outside of its Piece, facing the way the definition says', () => {
    const outside = reach(bodies(model()))
    stickerMeshes(model()).forEach((mesh, s) => {
      const { normal } = definition.stickers[s]!
      const facing = new THREE.Vector3(0, 0, 1).applyQuaternion(mesh.getWorldQuaternion(new THREE.Quaternion()))
      expect(facing.distanceTo(vec(normal)), `Sticker ${s}`).toBeLessThan(1e-9)
      const out = mesh.getWorldPosition(new THREE.Vector3()).dot(vec(normal))
      expect(out, `Sticker ${s}`).toBeGreaterThanOrEqual(outside)
      expect(out, `Sticker ${s}`).toBeLessThan(outside + 0.01)
    })
  })

  // The Stage highlighting matches the solver's Piece names against the
  // definition's: the first Stage of the 2x2's Method works on its four
  // white corners.
  it('highlights a Stage’s Pieces by the names the solver gives them, and dims the rest', () => {
    const m = model()
    const white = ['white-green-red corner', 'white-green-orange corner', 'white-blue-red corner', 'white-blue-orange corner']
    const before = stickerMeshes(m).map((mesh) => mesh.material)
    m.highlight(white)
    const after = stickerMeshes(m).map((mesh) => mesh.material)
    const kept = after.flatMap((material, s) => (material === before[s] ? [s] : []))
    const whiteStickers = definition.pieces.filter((piece) => white.includes(piece.name)).flatMap((piece) => piece.stickers)
    expect(kept.sort((a, b) => a - b)).toEqual(whiteStickers.sort((a, b) => a - b))
  })

  it('turns a Layer of four Pieces, and every Piece for a Puzzle rotation', () => {
    const m = model()
    const at = () => definition.pieces.map((piece) => m.getObjectByName(piece.name)!.getWorldPosition(new THREE.Vector3()))
    const rest = at()
    m.beginTurn(PUZZLE.parseMove('R'))
    m.poseTurn(1)
    m.updateMatrixWorld(true)
    const moved = at().map((p, i) => p.distanceTo(rest[i]!) > 1e-6)
    expect(moved).toEqual(definition.pieces.map((piece) => (piece.position[0] ?? 0) > 0))
    m.beginTurn(PUZZLE.parseMove('y'))
    m.poseTurn(0.5)
    m.updateMatrixWorld(true)
    expect(at().every((p, i) => p.distanceTo(rest[i]!) > 1e-6)).toBe(true)
  })
})

describe('the 2x2’s still picture, for when there is no WebGL', () => {
  const { sides, stickers } = LOOK.picture

  it('draws the six sides and 24 Stickers', () => {
    expect(sides.map((side) => side.name).sort()).toEqual(['B', 'D', 'F', 'L', 'R', 'U'])
    expect(stickers.map((sticker) => sticker.sticker).sort((a, b) => a - b)).toEqual([...Array(24).keys()])
  })

  it('draws each Sticker where the 3D view draws it, two by two on each side', () => {
    const meshes = stickerMeshes(model())
    for (const { sticker, corners, normal } of stickers) {
      const middle = corners.map(vec).reduce((sum, c) => sum.add(c), new THREE.Vector3()).divideScalar(corners.length)
      const drawn = meshes[sticker]!.getWorldPosition(new THREE.Vector3())
      expect(middle.distanceTo(drawn), `Sticker ${sticker}`).toBeLessThan(0.05)
      expect(vec(normal).toArray()).toEqual(definition.stickers[sticker]!.normal)
    }
  })

  it('shows the camera the top, front and right faces, four Stickers each', () => {
    const svg = renderToStaticMarkup(createElement(PuzzlePicture, { look: LOOK, state: PUZZLE.solved, label: 'The 2×2' }))
    const fills = [...svg.matchAll(/<polygon [^>]*fill="(#[0-9a-f]+)"/g)].map((m) => m[1])
    // Each side the camera sees, in plastic and then shaded, and its Stickers between.
    expect(fills.filter((f) => f === PLASTIC)).toHaveLength(3)
    expect(fills.filter((f) => f === '#000')).toHaveLength(3)
    const painted = fills.filter((f) => f !== PLASTIC && f !== '#000')
    expect(painted.sort()).toEqual(
      [...Array(4).fill(paintOf('white')), ...Array(4).fill(paintOf('green')), ...Array(4).fill(paintOf('red'))].sort(),
    )
  })

  it('draws each side as big as the 3D view draws the Cube', () => {
    const outside = reach(bodies(model()))
    for (const { name, corners, normal } of sides) {
      expect(corners, name).toHaveLength(4)
      for (const corner of corners.map(vec)) {
        const out = corner.dot(vec(normal))
        const across = corner.toArray().map((n, i) => (normal[i] === 0 ? Math.abs(n) : 0))
        for (const n of [out, ...across.filter((n) => n !== 0)]) {
          expect(Math.abs(n - outside), name).toBeLessThan(outside * 0.03)
        }
      }
    }
  })
})
