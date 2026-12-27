import { createElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import * as THREE from 'three'
import { describe, expect, it } from 'vitest'
import { PLASTIC, paintOf } from '../../scene/look.ts'
import { PuzzleModel } from '../../scene/puzzleModel.ts'
import { PuzzlePicture } from '../../scene/PuzzlePicture.tsx'
import { LOOK } from './look.ts'
import { PUZZLE } from './puzzle.ts'

const { definition } = PUZZLE

function model(): PuzzleModel {
  const m = new PuzzleModel(LOOK, '#11131a', 'dark')
  m.show(PUZZLE.solved)
  m.updateMatrixWorld(true)
  return m
}

// Whether an Object3D is shown: it and every ancestor visible.
const shown = (object: THREE.Object3D): boolean => {
  for (let o: THREE.Object3D | null = object; o; o = o.parent) if (!o.visible) return false
  return true
}

// Each Piece's black body as drawn, in the Puzzle's space, by Piece index.
function bodies(m: PuzzleModel): THREE.Box3[] {
  return definition.pieces.map((piece) => {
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

describe('the 4x4’s Look', () => {
  it('draws its 56 Pieces with their 96 Stickers, every one shown', () => {
    const m = model()
    for (const piece of definition.pieces) expect(shown(m.getObjectByName(piece.name)!), piece.name).toBe(true)
    const meshes = stickerMeshes(m)
    expect(meshes.filter(Boolean)).toHaveLength(96)
    expect(meshes.every(shown)).toBe(true)
  })

  it('draws every Piece the same size, one Piece apart, where the definition puts it', () => {
    const boxes = bodies(model())
    const size = boxes[0]!.getSize(new THREE.Vector3()).x
    const spacing = boxes[0]!.getCenter(new THREE.Vector3()).length() / vec(definition.pieces[0]!.position).length()
    definition.pieces.forEach((piece, p) => {
      const box = boxes[p]!
      expect(box.getSize(new THREE.Vector3()).toArray().map((n) => n.toFixed(9))).toEqual(Array(3).fill(size.toFixed(9)))
      expect(box.getCenter(new THREE.Vector3()).distanceTo(vec(piece.position).multiplyScalar(spacing)), piece.name).toBeLessThan(1e-9)
    })
    // Neighbors leave a thin black gap between them, as on every Cube.
    expect(size).toBeLessThan(spacing)
    expect(size).toBeGreaterThan(spacing * 0.9)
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

  it('turns an Inner slab of twelve Pieces, and every Piece for a Puzzle rotation', () => {
    const m = model()
    const at = () => definition.pieces.map((piece) => m.getObjectByName(piece.name)!.getWorldPosition(new THREE.Vector3()))
    const rest = at()
    m.beginTurn(PUZZLE.parseMove('2R'))
    m.poseTurn(1)
    m.updateMatrixWorld(true)
    const moved = at().map((p, i) => p.distanceTo(rest[i]!) > 1e-6)
    expect(moved).toEqual(definition.pieces.map((piece) => piece.position[0] === 0.5))
    expect(moved.filter(Boolean)).toHaveLength(12)
    m.beginTurn(PUZZLE.parseMove('y'))
    m.poseTurn(0.5)
    m.updateMatrixWorld(true)
    expect(at().every((p, i) => p.distanceTo(rest[i]!) > 1e-6)).toBe(true)
  })
})

// Stage highlighting matches the solver's Piece names against the
// definition's, and lights a Piece by its colors wherever it is. On a 4x4,
// two edges and four centers share their colors, so naming one lights them
// all: both edges of an Edge pair, and the whole Center block. That is
// deliberate: they are the Pieces a Reduction Stage builds together.
describe('the 4x4’s Stage highlighting', () => {
  // The Stickers left their paint when some Pieces are highlighted, after Moves.
  function lit(names: readonly string[], moves: string): number[] {
    const m = model()
    m.show(PUZZLE.solved.apply(PUZZLE.parseMoves(moves)))
    const before = stickerMeshes(m).map((mesh) => mesh.material)
    m.highlight(names)
    const after = stickerMeshes(m).map((mesh) => mesh.material)
    return after.flatMap((material, s) => (material === before[s] ? [s] : [])).sort((a, b) => a - b)
  }
  // Where a State has the Pieces with these colors: the Stickers of the
  // places holding them.
  function holding(moves: string, colors: readonly string[]): number[] {
    const st = PUZZLE.solved.apply(PUZZLE.parseMoves(moves))
    const want = colors.map((c) => definition.colors.findIndex((d) => d.name === c)).sort()
    return definition.pieces
      .filter((piece) => {
        const has = piece.stickers.map((s) => st.colors[s] ?? -1).sort()
        return has.length === want.length && has.every((c, i) => c === want[i])
      })
      .flatMap((piece) => piece.stickers)
      .sort((a, b) => a - b)
  }
  // A Scramble that splits the Edge pairs and the Center blocks.
  const SCRAMBLED = "Rw U Fw' 2R L2 Uw' F 3Rw B' Dw2 2U M'"

  it('lights both edges of an Edge pair, wherever they are, for the name of one', () => {
    const stickers = lit(['white-green edge at (-0.5, 1.5, 1.5)'], SCRAMBLED)
    expect(stickers).toHaveLength(4)
    expect(stickers).toEqual(holding(SCRAMBLED, ['white', 'green']))
  })

  it('lights all four centers of a Center block, wherever they are, for the name of one', () => {
    const stickers = lit(['green center at (-0.5, 0.5, 1.5)'], SCRAMBLED)
    expect(stickers).toHaveLength(4)
    expect(stickers).toEqual(holding(SCRAMBLED, ['green']))
  })
})

describe('the 4x4’s still picture, for when there is no WebGL', () => {
  const { sides, stickers } = LOOK.picture

  it('draws the six sides and 96 Stickers', () => {
    expect(sides.map((side) => side.name).sort()).toEqual(['B', 'D', 'F', 'L', 'R', 'U'])
    expect(stickers.map((sticker) => sticker.sticker).sort((a, b) => a - b)).toEqual([...Array(96).keys()])
  })

  it('draws each Sticker where the 3D view draws it, four by four on each side', () => {
    const meshes = stickerMeshes(model())
    for (const { sticker, corners, normal } of stickers) {
      const middle = corners.map(vec).reduce((sum, c) => sum.add(c), new THREE.Vector3()).divideScalar(corners.length)
      const drawn = meshes[sticker]!.getWorldPosition(new THREE.Vector3())
      expect(middle.distanceTo(drawn), `Sticker ${sticker}`).toBeLessThan(0.05)
      expect(vec(normal).toArray()).toEqual(definition.stickers[sticker]!.normal)
    }
  })

  it('shows the camera the top, front and right faces, sixteen Stickers each', () => {
    const svg = renderToStaticMarkup(createElement(PuzzlePicture, { look: LOOK, state: PUZZLE.solved, label: 'The 4×4' }))
    const fills = [...svg.matchAll(/<polygon [^>]*fill="(#[0-9a-f]+)"/g)].map((m) => m[1])
    // Each side the camera sees, in plastic and then shaded, and its Stickers between.
    expect(fills.filter((f) => f === PLASTIC)).toHaveLength(3)
    expect(fills.filter((f) => f === '#000')).toHaveLength(3)
    const painted = fills.filter((f) => f !== PLASTIC && f !== '#000')
    expect(painted.sort()).toEqual(
      [...Array(16).fill(paintOf('white')), ...Array(16).fill(paintOf('green')), ...Array(16).fill(paintOf('red'))].sort(),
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
