// A Puzzle as three.js objects: its Pieces with their Stickers, a group that
// turns one Layer, and the selection markers. It draws a State and poses one
// Move at a time; PuzzleView decides which Move and how far. It knows no
// Puzzle: what to draw comes from the Puzzle's web module (a Look), and what
// turns, about which axis, from the Puzzle's definition (ADR 0005, "Views").
import * as THREE from 'three'
import { selectionOf, type Selection } from '../controls/index.ts'
import type { Move, Puzzle, State, Vec } from '../engine/index.ts'
import type { Theme } from '../theme/theme.ts'
import { PLASTIC, paintOf, type Look, type Shapes } from './look.ts'

/**
 * How far a dimmed Piece's Stickers fade toward the Puzzle's background, in
 * each theme: enough to step back, not so far that their colors are lost.
 * Light fades less, because fading toward a near-white background drains a
 * color far faster than fading toward a near-black one.
 */
const DIM_AMOUNT: Readonly<Record<Theme, number>> = { dark: 0.8, light: 0.3 }

/** The selection marker's color: unlike any Sticker, and bright on black. */
const MARKER_COLOR = '#ff3fd2'

const toVector = (v: Vec): THREE.Vector3 => new THREE.Vector3(v[0], v[1], v[2])
const FACING = new THREE.Vector3(0, 0, 1)

// Smooth start and stop.
const ease = (t: number): number => (t < 0.5 ? 4 * t * t * t : 1 - (-2 * t + 2) ** 3 / 2)

/**
 * The turn a Move makes, as three.js measures it: the axis, and the angle in
 * radians, counterclockwise as seen from the axis's tip. A definition's
 * angles are clockwise, in degrees.
 */
export function turnOf(move: Move): { axis: THREE.Vector3; angle: number } {
  const { layers, rotations } = move.puzzle.definition
  const turning =
    move.layer === undefined ? rotations.find((r) => r.name === move.rotation) : layers.find((l) => l.name === move.layer)
  if (turning === undefined) throw new RangeError(`scene: ${move.name} turns nothing its Puzzle defines`)
  return { axis: toVector(turning.axis), angle: (-move.angle * Math.PI) / 180 }
}

// The colors a Piece has, whichever way round, as a key: the same for the
// Piece wherever it is. Pieces with the same colors share a key, so
// highlighting one lights them all, which is deliberate: on a 4×4, the two
// edges of an Edge pair or the four centers of a Center block, which a
// Reduction Stage builds together.
const colorsKey = (stickers: readonly number[], colors: readonly number[]): string =>
  stickers
    .map((s) => colors[s] ?? -1)
    .sort((a, b) => a - b)
    .join()

/**
 * A Puzzle's meshes. Each Sticker mesh always stands for the same position
 * (Sticker index): between Moves every Piece is back in its place and show
 * repaints the Stickers, so no rounding builds up and what is drawn is
 * exactly the State it was given.
 */
export class PuzzleModel extends THREE.Group {
  readonly #puzzle: Puzzle
  readonly #shapes: Shapes
  readonly #pieces = new THREE.Group()
  // The turning Layer: its Pieces move in here for the length of a Move and
  // the whole group rotates.
  readonly #layer = new THREE.Group()
  // Each place a Piece sits on the solved Puzzle, by Piece index.
  readonly #places: THREE.Group[] = []
  // Each Sticker's mesh, and the place of the Piece it is on, by Sticker index.
  readonly #stickers: THREE.Mesh[] = []
  readonly #placeOf: number[] = []
  // A marker for each selected Sticker, made as a selection first needs it,
  // and the paint they share.
  readonly #markers: THREE.Mesh[] = []
  readonly #markerPaint: THREE.Material
  // The paint of each of the definition's colors, plain and dimmed.
  readonly #paints: readonly THREE.Material[]
  readonly #dimPaints: readonly THREE.MeshStandardMaterial[]
  // The State drawn, and the Pieces highlighted (by their colors), if any are.
  #state: State | undefined
  #highlighted: ReadonlySet<string> | undefined
  readonly #disposables: { dispose(): void }[] = []
  #turn: { axis: THREE.Vector3; angle: number } | undefined

  /**
   * A Puzzle drawn as its Look's shapes, with dimmed Pieces fading toward
   * background, the color behind it in theme.
   */
  constructor(look: Look, background: THREE.ColorRepresentation, theme: Theme) {
    super()
    this.name = 'Puzzle'
    this.#puzzle = look.puzzle
    const { definition } = look.puzzle
    const shapes = look.shapes()
    this.#shapes = shapes
    if (shapes.pieces.length !== definition.pieces.length || shapes.stickers.length !== definition.stickers.length) {
      throw new RangeError(`scene: ${definition.id}'s Look has shapes for the wrong number of Pieces or Stickers`)
    }

    const plastic = new THREE.MeshStandardMaterial({ color: PLASTIC, roughness: 0.55 })
    this.#paints = definition.colors.map(
      (c) => new THREE.MeshStandardMaterial({ color: paintOf(c.name), roughness: 0.4 }),
    )
    this.#dimPaints = definition.colors.map(() => new THREE.MeshStandardMaterial({ roughness: 0.6 }))
    this.fadeToward(background, theme)

    shapes.pieces.forEach((shape, p) => {
      const place = new THREE.Group()
      place.name = definition.pieces[p]?.name ?? ''
      // The whole Piece (body and Stickers) scales about its center.
      place.position.copy(toVector(shape.position))
      place.scale.setScalar(shape.scale)
      place.add(new THREE.Mesh(shape.body, plastic))
      this.#places.push(place)
      this.#pieces.add(place)
      for (const s of definition.pieces[p]?.stickers ?? []) this.#placeOf[s] = p
    })
    shapes.stickers.forEach((shape, s) => {
      const mesh = new THREE.Mesh(shape.surface, this.#paints[0])
      mesh.position.copy(toVector(shape.position))
      mesh.quaternion.setFromUnitVectors(FACING, toVector(shape.normal))
      mesh.userData.sticker = s
      this.#places[this.#placeOf[s] ?? -1]?.add(mesh)
      this.#stickers.push(mesh)
    })

    this.#markerPaint = new THREE.MeshBasicMaterial({ color: MARKER_COLOR })

    this.add(this.#pieces, this.#layer)
    this.#marker(0)
    const geometries = new Set([
      ...shapes.pieces.map((shape) => shape.body),
      ...shapes.stickers.flatMap((shape) => [shape.surface, shape.marker]),
    ])
    this.#disposables.push(...geometries, plastic, this.#markerPaint, ...this.#paints, ...this.#dimPaints)
  }

  // The i-th selection marker, made hidden if there isn't one yet.
  #marker(i: number): THREE.Mesh {
    while (this.#markers.length <= i) {
      const marker = new THREE.Mesh(this.#shapes.stickers[0]?.marker, this.#markerPaint)
      marker.visible = false
      // Clicks go through the marker to the Sticker under it.
      marker.raycast = () => {}
      this.#markers.push(marker)
      this.add(marker)
    }
    return this.#markers[i] as THREE.Mesh
  }

  /** The Sticker a pointer hit, if it hit one. */
  static stickerOf(object: THREE.Object3D): number | undefined {
    const sticker: unknown = object.userData.sticker
    return typeof sticker === 'number' ? sticker : undefined
  }

  /** Paints every Sticker from a State of the Puzzle. Call it only between Moves. */
  show(state: State): void {
    if (state.puzzle !== this.#puzzle) {
      throw new RangeError(`scene: showing a State of a Puzzle other than ${this.#puzzle.id}`)
    }
    this.#state = state
    this.#paint()
  }

  /**
   * Highlights some Pieces, by name, and dims all the others; undefined
   * highlights none and dims none. A Piece is found by its colors wherever
   * it is, so the highlight follows it through every Move, and it lights
   * every Piece with the same colors too. Mid-Move, the Pieces turning keep
   * it as they turn.
   */
  highlight(pieces: readonly string[] | undefined): void {
    const { definition, solved } = this.#puzzle
    const named = definition.pieces.filter((piece) => pieces?.includes(piece.name))
    this.#highlighted = pieces && new Set(named.map((piece) => colorsKey(piece.stickers, solved.colors)))
    this.#paint()
  }

  /**
   * Fades dimmed Pieces toward this color: the background behind the
   * Puzzle in this theme, as far as the theme fades them. It takes effect
   * at once, even mid-Move, and changes nothing else.
   */
  fadeToward(background: THREE.ColorRepresentation, theme: Theme): void {
    const toward = new THREE.Color(background)
    this.#puzzle.definition.colors.forEach((c, i) => {
      this.#dimPaints[i]?.color.set(paintOf(c.name)).lerp(toward, DIM_AMOUNT[theme])
    })
  }

  // Paints each Sticker its color in the State drawn, dimmed unless the
  // Piece in its place is highlighted (when some are).
  #paint(): void {
    const state = this.#state
    if (state === undefined) return
    const highlighted = this.#highlighted
    const dimmed = this.#puzzle.definition.pieces.map(
      (piece) => highlighted !== undefined && !highlighted.has(colorsKey(piece.stickers, state.colors)),
    )
    this.#stickers.forEach((mesh, s) => {
      const paints = dimmed[this.#placeOf[s] ?? -1] ? this.#dimPaints : this.#paints
      mesh.material = paints[state.colors[s] ?? -1] as THREE.Material
    })
  }

  /**
   * Marks the selected Sticker's position, or every Sticker's of a
   * selection of several; undefined, or none, clears the markers.
   */
  select(selected: number | Selection | undefined): void {
    const stickers = selected === undefined ? [] : selectionOf(selected)
    stickers.forEach((sticker, i) => {
      const shape = this.#shapes.stickers[sticker]
      const piece = this.#shapes.pieces[this.#placeOf[sticker] ?? -1]
      if (shape === undefined || piece === undefined) throw new RangeError(`scene: no Sticker ${sticker}`)
      // The marker sits on the Sticker wherever its Piece is drawn and however
      // much it is scaled.
      const marker = this.#marker(i)
      marker.visible = true
      marker.geometry = shape.marker
      marker.scale.setScalar(piece.scale)
      marker.position.copy(toVector(piece.position)).addScaledVector(toVector(shape.markerPosition), piece.scale)
      marker.quaternion.setFromUnitVectors(FACING, toVector(shape.normal))
    })
    for (const marker of this.#markers.slice(stickers.length)) marker.visible = false
  }

  /**
   * Gathers the Pieces a Move turns into one group, ready to rotate: its
   * Layer's, or every Piece for a Puzzle rotation.
   */
  beginTurn(move: Move): void {
    if (move.puzzle !== this.#puzzle) {
      throw new RangeError(`scene: turning ${move.name}, a Move of a Puzzle other than ${this.#puzzle.id}`)
    }
    this.endTurn()
    const layer = this.#puzzle.definition.layers.find((l) => l.name === move.layer)
    const turning = layer === undefined ? this.#places : layer.pieces.map((p) => this.#places[p])
    for (const place of turning) if (place) this.#layer.add(place)
    this.#turn = turnOf(move)
  }

  /** Rotates the turning group to a fraction (0 to 1) of the Move, eased. */
  poseTurn(fraction: number): void {
    if (this.#turn === undefined) return
    const t = ease(Math.min(Math.max(fraction, 0), 1))
    this.#layer.quaternion.setFromAxisAngle(this.#turn.axis, this.#turn.angle * t)
  }

  /** Puts every Piece back in its place. Follow with show for the new State. */
  endTurn(): void {
    for (const place of [...this.#layer.children]) this.#pieces.add(place)
    this.#layer.quaternion.identity()
    this.#turn = undefined
  }

  /** Frees the GPU resources. */
  dispose(): void {
    for (const d of this.#disposables) d.dispose()
  }
}
