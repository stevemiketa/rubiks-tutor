// A still picture of a Puzzle: the sides and Stickers its Look gives for the
// picture, drawn as SVG and framed as the 3D view's camera frames them, with
// only those facing the camera shown. It needs no WebGL and never moves, so
// the splash page shows it under reduced motion.
import type { State, Vec } from '../engine/index.ts'
import { CAMERA, PLASTIC, paintOf, type Look, type Outline } from './look.ts'

type Point = readonly [number, number]

const add = (a: Vec, b: Vec): Vec => [(a[0] ?? 0) + (b[0] ?? 0), (a[1] ?? 0) + (b[1] ?? 0), (a[2] ?? 0) + (b[2] ?? 0)]
const scale = (v: Vec, s: number): Vec => [(v[0] ?? 0) * s, (v[1] ?? 0) * s, (v[2] ?? 0) * s]
const dot = (a: Vec, b: Vec): number => (a[0] ?? 0) * (b[0] ?? 0) + (a[1] ?? 0) * (b[1] ?? 0) + (a[2] ?? 0) * (b[2] ?? 0)
const cross = (a: Vec, b: Vec): Vec => [
  (a[1] ?? 0) * (b[2] ?? 0) - (a[2] ?? 0) * (b[1] ?? 0),
  (a[2] ?? 0) * (b[0] ?? 0) - (a[0] ?? 0) * (b[2] ?? 0),
  (a[0] ?? 0) * (b[1] ?? 0) - (a[1] ?? 0) * (b[0] ?? 0),
]
const unit = (v: Vec): Vec => scale(v, 1 / Math.sqrt(dot(v, v)))

// The camera looks from CAMERA.position at the Puzzle's center, with y up.
const EYE: Vec = CAMERA.position
const FORWARD = unit(scale(EYE, -1))
const RIGHT = unit(cross(FORWARD, [0, 1, 0]))
const UP = cross(RIGHT, FORWARD)
const FOCAL = 1 / Math.tan((CAMERA.fov * Math.PI) / 360)

/** Where a point shows in the square view, -1 to 1 each way, with y growing downward. */
function project(p: Vec): Point {
  const d = add(p, scale(EYE, -1))
  const depth = dot(d, FORWARD)
  return [(dot(d, RIGHT) / depth) * FOCAL, (-dot(d, UP) / depth) * FOCAL]
}

/** Whether an outline faces the camera: its face is toward the eye from its middle. */
function facesCamera({ corners, normal }: Outline): boolean {
  const middle = scale(corners.reduce(add, [0, 0, 0]), 1 / Math.max(corners.length, 1))
  return dot(normal, add(EYE, scale(middle, -1))) > 0
}

/** An outline's corners as the points of an SVG polygon. */
const pointsOf = ({ corners }: Outline): string =>
  corners.map((c) => project(c).map((n) => n.toFixed(4)).join(',')).join(' ')

interface Drawn {
  readonly sides: readonly { readonly name: string; readonly points: string; readonly shade: number }[]
  readonly stickers: readonly { readonly sticker: number; readonly points: string }[]
}

// What each Look's picture draws, worked out once.
const drawn = new WeakMap<Look, Drawn>()

function drawingOf(look: Look): Drawn {
  let drawing = drawn.get(look)
  if (drawing === undefined) {
    const { sides, stickers } = look.picture
    drawing = {
      sides: sides.filter(facesCamera).map((side) => ({ name: side.name, points: pointsOf(side), shade: side.shade })),
      stickers: stickers.filter(facesCamera).map((st) => ({ sticker: st.sticker, points: pointsOf(st) })),
    }
    drawn.set(look, drawing)
  }
  return drawing
}

/** A Puzzle in a State as a still picture, the same size and from the same angle as PuzzleView shows it. */
export function PuzzlePicture({
  look,
  state,
  label,
  className,
}: {
  look: Look
  state: State
  label: string
  className?: string
}) {
  if (state.puzzle !== look.puzzle) {
    throw new RangeError(`scene: picturing a State of a Puzzle other than ${look.puzzle.id}`)
  }
  const { sides, stickers } = drawingOf(look)
  const { colors } = look.puzzle.definition
  return (
    <div className={['cube-view', 'cube-picture', className].filter(Boolean).join(' ')} role="img" aria-label={label}>
      <svg viewBox="-1 -1 2 2" aria-hidden="true">
        {sides.map(({ name, points }) => (
          <polygon key={name} points={points} fill={PLASTIC} stroke={PLASTIC} strokeWidth={0.03} strokeLinejoin="round" />
        ))}
        {stickers.map(({ sticker, points }) => {
          const paint = paintOf(colors[state.colors[sticker] ?? -1]?.name ?? '')
          return (
            <polygon key={sticker} points={points} fill={paint} stroke={paint} strokeWidth={0.008} strokeLinejoin="round" />
          )
        })}
        {sides.map(({ name, points, shade }) => (
          <polygon key={name} points={points} fill="#000" fillOpacity={shade} />
        ))}
      </svg>
    </div>
  )
}
