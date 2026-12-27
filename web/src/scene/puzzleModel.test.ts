import * as THREE from 'three'
import { describe, expect, it } from 'vitest'
import { Puzzle, type Definition } from '../engine/index.ts'
import { LOOK } from '../puzzles/3x3/look.ts'
import type { Theme } from '../theme/theme.ts'
import { paintOf, type Look } from './look.ts'
import { PuzzleModel } from './puzzleModel.ts'

// The two themes' backgrounds behind the Puzzle.
const DARK = '#11131a'
const LIGHT = '#f3f4f7'

// A Puzzle no module defines, so the scene can know nothing about it: a tower
// of two Pieces, one on the other, whose top Piece turns about the vertical
// axis (the Layer "top", Moves T, T' and T2) and which spins whole (Moves
// spin, spin' and spin2). Its ten Stickers are the top's U and the bottom's
// D, and one of each Piece's on each of F, R, B and L.
const STICKERS: readonly [string, number[], number[]][] = [
  ['U', [0, 1, 0], [0, 1, 0]],
  ['F', [0, 0.5, 0.5], [0, 0, 1]],
  ['F', [0, -0.5, 0.5], [0, 0, 1]],
  ['R', [0.5, 0.5, 0], [1, 0, 0]],
  ['R', [0.5, -0.5, 0], [1, 0, 0]],
  ['B', [0, 0.5, -0.5], [0, 0, -1]],
  ['B', [0, -0.5, -0.5], [0, 0, -1]],
  ['L', [-0.5, 0.5, 0], [-1, 0, 0]],
  ['L', [-0.5, -0.5, 0], [-1, 0, 0]],
  ['D', [0, -1, 0], [0, -1, 0]],
]

// Where each Sticker goes in a quarter turn clockwise from above: front to
// left, left to back, back to right, right to front.
const CYCLE: ReadonlyMap<number, number> = new Map([
  [1, 7],
  [7, 5],
  [5, 3],
  [3, 1],
  [2, 8],
  [8, 6],
  [6, 4],
  [4, 2],
])
const TOP = new Set([0, 1, 3, 5, 7])

function perm(quarters: number, moves: (s: number) => boolean): number[] {
  return STICKERS.map((_, s) => {
    let to = s
    for (let q = 0; q < quarters && moves(s); q++) to = CYCLE.get(to) ?? to
    return to
  })
}

const TOWER: Definition = {
  id: 'tower',
  colors: [
    { name: 'white', letter: 'W' },
    { name: 'yellow', letter: 'Y' },
    { name: 'green', letter: 'G' },
    { name: 'red', letter: 'R' },
    { name: 'blue', letter: 'B' },
    { name: 'orange', letter: 'O' },
  ],
  faces: [
    { name: 'U', normal: [0, 1, 0], color: 'white' },
    { name: 'F', normal: [0, 0, 1], color: 'green' },
    { name: 'R', normal: [1, 0, 0], color: 'red' },
    { name: 'B', normal: [0, 0, -1], color: 'blue' },
    { name: 'L', normal: [-1, 0, 0], color: 'orange' },
    { name: 'D', normal: [0, -1, 0], color: 'yellow' },
  ],
  stickers: STICKERS.map(([face, position, normal]) => ({ face, position, normal })),
  pieces: [
    { name: 'top', position: [0, 0.5, 0], stickers: [0, 1, 3, 5, 7] },
    { name: 'bottom', position: [0, -0.5, 0], stickers: [2, 4, 6, 8, 9] },
  ],
  layers: [{ name: 'top', axis: [0, 1, 0], angles: [90, -90, 180], pieces: [0] }],
  rotations: [{ name: 'spin', axis: [0, 1, 0], angles: [90, -90, 180] }],
  moves: [
    { name: 'T', layer: 'top', angle: 90, inverse: "T'", perm: perm(1, (s) => TOP.has(s)) },
    { name: "T'", layer: 'top', angle: -90, inverse: 'T', perm: perm(3, (s) => TOP.has(s)) },
    { name: 'T2', layer: 'top', angle: 180, inverse: 'T2', perm: perm(2, (s) => TOP.has(s)) },
    { name: 'spin', rotation: 'spin', angle: 90, inverse: "spin'", perm: perm(1, () => true) },
    { name: "spin'", rotation: 'spin', angle: -90, inverse: 'spin', perm: perm(3, () => true) },
    { name: 'spin2', rotation: 'spin', angle: 180, inverse: 'spin2', perm: perm(2, () => true) },
  ],
}

// The tower is drawn as unit boxes a little apart, with each Sticker a
// square a little proud of its Piece's face.
const LIFT = 0.46
const TOWER_LOOK: Look = {
  puzzle: new Puzzle(TOWER),
  shapes: () => {
    const body = new THREE.BoxGeometry(0.9, 0.9, 0.9)
    const surface = new THREE.PlaneGeometry(0.8, 0.8)
    const marker = new THREE.RingGeometry(0.4, 0.45)
    return {
      pieces: TOWER.pieces.map((piece) => ({ body, position: piece.position, scale: 1 })),
      stickers: STICKERS.map(([, , normal]) => ({
        surface,
        position: normal.map((n) => n * LIFT),
        normal,
        marker,
        markerPosition: normal.map((n) => n * (LIFT + 0.01)),
      })),
    }
  },
  picture: { sides: [], stickers: [] },
}

/** Where the model draws each Sticker's center, by Sticker. */
function stickerCenters(model: PuzzleModel): Map<number, THREE.Vector3> {
  model.updateMatrixWorld(true)
  const centers = new Map<number, THREE.Vector3>()
  model.traverse((object) => {
    const sticker = PuzzleModel.stickerOf(object)
    if (sticker !== undefined) centers.set(sticker, object.getWorldPosition(new THREE.Vector3()))
  })
  return centers
}

/** The paint each Sticker is drawn in, by Sticker. */
function paintsOf(model: PuzzleModel): Map<number, string> {
  const paints = new Map<number, string>()
  model.traverse((object) => {
    const sticker = PuzzleModel.stickerOf(object)
    const material = (object as THREE.Mesh).material as THREE.MeshStandardMaterial
    if (sticker !== undefined) paints.set(sticker, `#${material.color.getHexString()}`)
  })
  return paints
}

const near = (actual: THREE.Vector3 | undefined, expected: readonly number[]): void => {
  expect(actual?.toArray().map((n) => Math.round(n * 1e9) / 1e9 + 0)).toEqual(expected)
}

describe('PuzzleModel, on a Puzzle it knows nothing of', () => {
  function tower(): PuzzleModel {
    const model = new PuzzleModel(TOWER_LOOK, DARK, 'dark')
    model.show(TOWER_LOOK.puzzle.solved)
    return model
  }

  it('turns the Pieces of the Move’s Layer about the Layer’s axis, by the Move’s angle, and nothing else', () => {
    const model = tower()
    model.beginTurn(TOWER_LOOK.puzzle.parseMove('T'))
    model.poseTurn(1)
    const centers = stickerCenters(model)
    near(centers.get(1), [-0.46, 0.5, 0]) // The top's front Sticker, now on the left.
    near(centers.get(0), [0, 0.96, 0]) // The top's U Sticker, turning in place.
    near(centers.get(2), [0, -0.5, 0.46]) // The bottom's front Sticker, which stays.
  })

  it('turns every Piece for a Puzzle rotation', () => {
    const model = tower()
    model.beginTurn(TOWER_LOOK.puzzle.parseMove("spin'"))
    model.poseTurn(1)
    const centers = stickerCenters(model)
    near(centers.get(1), [0.46, 0.5, 0]) // The top's front Sticker, now on the right.
    near(centers.get(2), [0.46, -0.5, 0]) // The bottom's, with it.
  })

  it('paints each Sticker its color in the State shown, and dims the Pieces not highlighted', () => {
    const model = tower()
    model.show(TOWER_LOOK.puzzle.solved.apply(TOWER_LOOK.puzzle.parseMoves('T')))
    expect(paintsOf(model).get(7)).toBe(paintOf('green')) // The top's front Sticker went left.
    model.highlight(['bottom'])
    expect(paintsOf(model).get(2)).toBe(paintOf('green')) // The bottom's front Sticker.
    expect(paintsOf(model).get(7)).not.toBe(paintOf('green')) // Dimmed, on the top.
    model.highlight(undefined)
    expect(paintsOf(model).get(7)).toBe(paintOf('green'))
  })

  it('marks the selected Sticker, on its face, and stays put while a Layer turns', () => {
    const model = tower()
    model.select(3) // The top's right Sticker.
    model.beginTurn(TOWER_LOOK.puzzle.parseMove('T'))
    model.poseTurn(0.5)
    model.updateMatrixWorld(true)
    const marker = model.children.find((child) => child instanceof THREE.Mesh && child.visible) as THREE.Mesh
    near(marker.getWorldPosition(new THREE.Vector3()), [0.47, 0.5, 0])
    near(new THREE.Vector3(0, 0, 1).applyQuaternion(marker.getWorldQuaternion(new THREE.Quaternion())), [1, 0, 0])
    model.select(undefined)
    expect(marker.visible).toBe(false)
  })

  it('marks every Sticker of a selection of several, and only those', () => {
    const model = tower()
    const markers = () =>
      model.children
        .filter((child): child is THREE.Mesh => child instanceof THREE.Mesh && child.visible)
        .map((marker) => marker.getWorldPosition(new THREE.Vector3()))
    model.select([1, 2, 3]) // The front's two Stickers and the top's right one.
    model.updateMatrixWorld(true)
    const marked = markers()
    expect(marked).toHaveLength(3)
    near(marked[0]!, [0, 0.5, 0.47])
    near(marked[1]!, [0, -0.5, 0.47])
    near(marked[2]!, [0.47, 0.5, 0])
    model.select([4])
    model.updateMatrixWorld(true)
    expect(markers()).toHaveLength(1)
    near(markers()[0]!, [0.47, -0.5, 0])
    model.select([])
    expect(markers()).toHaveLength(0)
  })

  it('refuses a State or a Move of another Puzzle', () => {
    const model = tower()
    const other = new Puzzle({ ...TOWER, id: 'other tower' })
    expect(() => model.show(other.solved)).toThrow(RangeError)
    expect(() => model.beginTurn(other.parseMove('T'))).toThrow(RangeError)
  })
})

const HIGHLIGHTED = 'white-green edge'

/** Every mesh the model draws, by id, with its color and where it is. */
function drawn(model: PuzzleModel): Map<string, { color: string; at: THREE.Vector3; sticker?: number }> {
  model.updateMatrixWorld(true)
  const meshes = new Map<string, { color: string; at: THREE.Vector3; sticker?: number }>()
  model.traverse((object) => {
    if (!(object instanceof THREE.Mesh)) return
    const material = object.material as THREE.MeshBasicMaterial | THREE.MeshStandardMaterial
    meshes.set(object.uuid, {
      color: material.color.getHexString(),
      at: object.getWorldPosition(new THREE.Vector3()),
      sticker: PuzzleModel.stickerOf(object),
    })
  })
  return meshes
}

/** How far apart two colors are, in sRGB. */
const distance = (a: string, b: string): number => {
  const [x, y] = [new THREE.Color(`#${a}`), new THREE.Color(b)].map((c) => c.getRGB(new THREE.Color(), THREE.SRGBColorSpace))
  return Math.hypot(x!.r - y!.r, x!.g - y!.g, x!.b - y!.b)
}

/** How colorful a color is: its strongest sRGB channel less its weakest. */
const chroma = (hex: string): number => {
  const { r, g, b } = new THREE.Color(hex).getRGB(new THREE.Color(), THREE.SRGBColorSpace)
  return Math.max(r, g, b) - Math.min(r, g, b)
}

/** The name of the color of a Sticker of the solved 3×3, such as 'white'. */
function solvedColor(sticker: number): string {
  const { puzzle } = LOOK
  return puzzle.definition.colors[puzzle.solved.colors[sticker] ?? -1]?.name ?? ''
}

/** A solved 3×3 whose Pieces are all dimmed but one, faded toward background as theme fades them. */
function highlightedCube(background: string, theme: Theme): PuzzleModel {
  const model = new PuzzleModel(LOOK, background, theme)
  model.show(LOOK.puzzle.solved)
  model.highlight([HIGHLIGHTED])
  return model
}

describe('PuzzleModel, drawing the 3×3', () => {
  it.each<[Theme, string]>([
    ['dark', DARK],
    ['light', LIGHT],
  ])('fades dimmed Pieces toward the %s background behind the Cube, and leaves the highlighted Piece its paint', (theme, background) => {
    const stickers = [...drawn(highlightedCube(background, theme)).values()].filter((mesh) => mesh.sticker !== undefined)
    const isHighlighted = (sticker: number): boolean =>
      LOOK.puzzle.definition.pieces.find((piece) => piece.stickers.includes(sticker))?.name === HIGHLIGHTED

    const painted = stickers.filter(({ sticker }) => isHighlighted(sticker!))
    expect(painted).toHaveLength(2) // The highlighted edge's two Stickers.
    for (const { sticker, color } of painted) expect(`#${color}`).toBe(paintOf(solvedColor(sticker!)))
    for (const { sticker, color } of stickers.filter((mesh) => !painted.includes(mesh))) {
      // On light, white is all but the background already: it has nowhere to fade.
      if (theme === 'light' && solvedColor(sticker!) === 'white') continue
      expect(distance(color, background)).toBeLessThan(distance(paintOf(solvedColor(sticker!)).slice(1), background))
    }
  })

  it.each<[Theme, string]>([
    ['dark', DARK],
    ['light', LIGHT],
  ])('keeps a quarter of each dimmed Sticker’s color in the %s theme, so the color still reads', (theme, background) => {
    for (const { sticker, color } of drawn(highlightedCube(background, theme)).values()) {
      if (sticker === undefined || solvedColor(sticker) === 'white') continue // White has no color to keep.
      expect(chroma(`#${color}`)).toBeGreaterThanOrEqual(chroma(paintOf(solvedColor(sticker))) / 4)
    }
  })

  it('restyles the dimmed Pieces at once when the theme changes, mid-Move, and nothing else', () => {
    const model = highlightedCube(DARK, 'dark')
    model.select(0)
    model.beginTurn(LOOK.puzzle.parseMove('R'))
    model.poseTurn(0.5)
    const before = drawn(model)

    model.fadeToward(LIGHT, 'light')
    const after = drawn(model)

    const changed = [...after].filter(([id, mesh]) => mesh.color !== before.get(id)?.color)
    // Every Sticker but the highlighted edge's two; not the plastic or the selection marker.
    expect(changed.map(([, mesh]) => mesh.sticker).filter((s) => s !== undefined)).toHaveLength(52)
    expect(changed).toHaveLength(52)
    for (const [, mesh] of changed) expect(distance(mesh.color, LIGHT)).toBeLessThan(distance(mesh.color, DARK))
    // The Move in progress is still posed where it was.
    for (const [id, mesh] of after) expect(mesh.at.distanceTo(before.get(id)!.at)).toBeLessThan(1e-9)
  })
})
