// A Puzzle in 3D, from a fixed camera that sees its front, top and right. It
// shows a MoveQueue: the queue's Cube at rest, and each queued Move animated
// in turn. The tutor and the splash page both draw with it. The Puzzle's
// web module says how it looks (a Look); nothing here knows which Puzzle it is.
import { Canvas, useFrame, useThree, type ThreeEvent } from '@react-three/fiber'
import { useEffect, useMemo, useRef } from 'react'
import * as THREE from 'three'
import { toEngine, type Move, type Sticker } from '../cube/index.ts'
import { QUARTER_TURN_MS, type MoveQueue, type Orientation, type QueuedMove } from '../session/index.ts'
import { useTheme } from '../theme/useTheme.ts'
import { CAMERA, type Look } from './look.ts'
import { PuzzleModel, turnOf } from './puzzleModel.ts'
import { prefersReducedMotion } from './usePrefersReducedMotion.ts'
import { NoWebGL, WebGLGate } from './webgl.tsx'

export interface PuzzleViewProps {
  /** How the Puzzle looks, from its web module. It is read once, when the view mounts. */
  readonly look: Look
  /** What to show and animate. */
  readonly queue: MoveQueue
  /** The selected Sticker's position, marked on the Puzzle. */
  readonly selected?: Sticker
  /** Called when the learner clicks or taps a Sticker. Omit for a Puzzle that can't be clicked. */
  readonly onSelect?: (sticker: Sticker) => void
  /** Which Stickers onSelect accepts, for the pointer cursor. All of them if omitted. */
  readonly selectable?: (sticker: Sticker) => boolean
  /**
   * Called when a drag of the empty space around the Puzzle ends, with the
   * Puzzle rotations (none, one or two) to the square-on orientation nearest
   * where it ended. It should queue them with durationMs 0, as
   * Tutor.recordDrag does, since the drag already showed them. Omit for a
   * Puzzle that can't be dragged.
   */
  readonly onRotate?: (rotations: readonly Move[]) => void
  /**
   * The Puzzle rotations that turn the Puzzle from where a drag started to
   * the square-on orientation nearest where it ended, as the Puzzle's own
   * controls snap it. A drag needs it as well as onRotate.
   */
  readonly snapRotations?: (orientation: Orientation) => readonly Move[]
  /**
   * Pieces to highlight, by name, such as 'white-green edge'; every other
   * Piece is dimmed. The highlight follows the Pieces as they move. Omit to
   * highlight none and dim none.
   */
  readonly highlighted?: readonly string[]
  /** A text description of the view, for screen readers. */
  readonly label: string
  readonly className?: string
}

/** The Puzzle in 3D, or an explanation in its place when the browser can't render WebGL. */
export function PuzzleView(props: PuzzleViewProps) {
  return (
    <WebGLGate fallback={<NoWebGL className={['cube-view', props.className].filter(Boolean).join(' ')} />}>
      <PuzzleCanvas {...props} />
    </WebGLGate>
  )
}

function PuzzleCanvas({
  look,
  queue,
  selected,
  onSelect,
  selectable,
  onRotate,
  snapRotations,
  highlighted,
  label,
  className,
}: PuzzleViewProps) {
  const classes = ['cube-view', onRotate && snapRotations && 'draggable', className].filter(Boolean).join(' ')
  return (
    <div className={classes} role="img" aria-label={label}>
      {/* flat: no tone mapping, so the Stickers keep their true colors. */}
      <Canvas frameloop="demand" flat dpr={[1, 2]} camera={{ position: [...CAMERA.position], fov: CAMERA.fov }}>
        <ambientLight intensity={1.6} />
        <directionalLight position={[3, 8, 5]} intensity={1.8} />
        <directionalLight position={[-4, -2, 6]} intensity={0.5} />
        <AnimatedPuzzle
          look={look}
          queue={queue}
          selected={selected}
          onSelect={onSelect}
          selectable={selectable}
          onRotate={onRotate}
          snapRotations={snapRotations}
          highlighted={highlighted}
        />
      </Canvas>
    </div>
  )
}

type AnimatedPuzzleProps = Pick<
  PuzzleViewProps,
  'look' | 'queue' | 'selected' | 'onSelect' | 'selectable' | 'onRotate' | 'snapRotations' | 'highlighted'
>

/**
 * The page's background, the color behind the Puzzle: the canvas is transparent.
 * On the splash page the Puzzle sits over a gradient instead, but nothing there is dimmed.
 */
const pageBackground = (): string => getComputedStyle(document.documentElement).backgroundColor

// A drag turns the Puzzle this far for each pixel, so dragging across half the
// view makes about a quarter turn.
const RADIANS_PER_VIEW_HEIGHT = Math.PI
// How fast the Puzzle settles square-on once a drag ends: as fast as a
// Puzzle rotation animates.
const SETTLE_RADIANS_PER_SECOND = Math.PI / 2 / (QUARTER_TURN_MS / 1000)
const WORLD_UP = new THREE.Vector3(0, 1, 0)
const SQUARE_ON = new THREE.Quaternion()

// The queue holds the session's Cubes and Moves (web/src/cube), and the model
// draws the engine's States and Moves, so the view hands it each Cube's State
// and the engine Move each Move is (toEngine).

/** The turn a Move makes, as three.js sees it: clockwise from the axis's tip is a negative angle. */
function quaternionOf(move: Move): THREE.Quaternion {
  const { axis, angle } = turnOf(toEngine(move))
  return new THREE.Quaternion().setFromAxisAngle(axis, angle)
}

function AnimatedPuzzle({
  look,
  queue,
  selected,
  onSelect,
  selectable,
  onRotate,
  snapRotations,
  highlighted,
}: AnimatedPuzzleProps) {
  const theme = useTheme()
  // The model is built once; a new Look needs a fresh PuzzleView (the tutor
  // remounts it for a new Puzzle), so the shapes are fixed for its lifetime.
  const model = useMemo(() => new PuzzleModel(look, pageBackground(), theme), [])
  // Turns the whole Puzzle while it is dragged and as it settles square-on.
  // The Moves it shows are in the model, so between drags it is at rest.
  const dragGroup = useMemo(() => new THREE.Group(), [])
  const invalidate = useThree((state) => state.invalidate)
  const canvas = useThree((state) => state.gl.domElement)
  const camera = useThree((state) => state.camera)
  // The Move being animated and how far into it the animation is.
  const animation = useRef<{ item: QueuedMove; elapsedMs: number } | undefined>(undefined)
  // The pointer dragging the Puzzle, and where it last was.
  const dragging = useRef<{ pointerId: number; x: number; y: number } | undefined>(undefined)
  // A finished drag's Puzzle rotations, once recorded: until the queue shows
  // the last of them, the drag group holds the Puzzle where the drag left it.
  // Then the group takes the rest of the way to square-on, and settles.
  const snap = useRef<{ last: QueuedMove; rest: THREE.Quaternion } | undefined>(undefined)

  useEffect(() => () => model.dispose(), [model])

  // Render a frame whenever the queue changes; useFrame then animates.
  useEffect(() => {
    invalidate()
    return queue.subscribe(invalidate)
  }, [queue, invalidate])

  useEffect(() => {
    model.select(selected)
    invalidate()
  }, [model, selected, invalidate])

  useEffect(() => {
    model.highlight(highlighted)
    invalidate()
  }, [model, highlighted, invalidate])

  // A new theme brings a new background for dimmed Pieces to fade toward.
  // It only recolors them, so a Move or Playback in progress carries on.
  useEffect(() => {
    model.fadeToward(pageBackground(), theme)
    invalidate()
  }, [model, theme, invalidate])

  useEffect(() => {
    if (onRotate === undefined || snapRotations === undefined) return
    const raycaster = new THREE.Raycaster()
    const pointer = new THREE.Vector2()
    const hitsPuzzle = (event: PointerEvent): boolean => {
      const rect = canvas.getBoundingClientRect()
      pointer.set(((event.clientX - rect.left) / rect.width) * 2 - 1, -((event.clientY - rect.top) / rect.height) * 2 + 1)
      raycaster.setFromCamera(pointer, camera)
      return raycaster.intersectObject(model, true).length > 0
    }

    const onPointerDown = (event: PointerEvent) => {
      // Only empty space drags, and only from rest, so a drag always starts
      // from the Puzzle the Session has.
      if (!event.isPrimary || event.button !== 0 || dragging.current !== undefined) return
      if (snap.current !== undefined || !queue.isIdle || hitsPuzzle(event)) return
      canvas.setPointerCapture(event.pointerId)
      dragging.current = { pointerId: event.pointerId, x: event.clientX, y: event.clientY }
      canvas.style.cursor = 'grabbing'
    }

    const yaw = new THREE.Quaternion()
    const pitch = new THREE.Quaternion()
    const across = new THREE.Vector3()
    const onPointerMove = (event: PointerEvent) => {
      const drag = dragging.current
      if (drag === undefined || event.pointerId !== drag.pointerId) return
      const radiansPerPixel = RADIANS_PER_VIEW_HEIGHT / Math.max(canvas.clientHeight, 1)
      // Sideways turns the Puzzle about its vertical axis; up and down about
      // the screen's horizontal axis, so the Puzzle follows the pointer.
      yaw.setFromAxisAngle(WORLD_UP, (event.clientX - drag.x) * radiansPerPixel)
      across.set(1, 0, 0).applyQuaternion(camera.quaternion)
      pitch.setFromAxisAngle(across, (event.clientY - drag.y) * radiansPerPixel)
      dragGroup.quaternion.premultiply(yaw).premultiply(pitch).normalize()
      drag.x = event.clientX
      drag.y = event.clientY
      invalidate()
    }

    const onPointerUp = (event: PointerEvent) => {
      const drag = dragging.current
      if (drag === undefined || event.pointerId !== drag.pointerId) return
      dragging.current = undefined
      canvas.style.cursor = ''
      invalidate()
      const rotations = snapRotations(dragGroup.quaternion)
      if (rotations.length === 0) return // It settles back where it started.
      const queued = queue.pending.length
      onRotate(rotations)
      const last = queue.pending.at(-1)
      if (last === undefined || queue.pending.length === queued) return
      const turned = rotations.reduce((q, m) => q.premultiply(quaternionOf(m)), new THREE.Quaternion())
      snap.current = { last, rest: dragGroup.quaternion.clone().multiply(turned.invert()) }
    }

    canvas.addEventListener('pointerdown', onPointerDown)
    canvas.addEventListener('pointermove', onPointerMove)
    canvas.addEventListener('pointerup', onPointerUp)
    canvas.addEventListener('pointercancel', onPointerUp)
    return () => {
      canvas.removeEventListener('pointerdown', onPointerDown)
      canvas.removeEventListener('pointermove', onPointerMove)
      canvas.removeEventListener('pointerup', onPointerUp)
      canvas.removeEventListener('pointercancel', onPointerUp)
    }
  }, [onRotate, snapRotations, canvas, camera, model, dragGroup, queue, invalidate])

  useFrame((_, delta) => {
    let active = animation.current
    if (active !== undefined && active.item !== queue.current) {
      // The queue dropped this Move (MoveQueue.jump).
      model.endTurn()
      active = undefined
    }
    // Starting from rest, delta is the idle time before this frame, which
    // mustn't count toward the first Move. Otherwise time carries over from
    // one Move to the next, so fast sequences keep their pace.
    let budgetMs = active === undefined ? 0 : delta * 1000
    for (;;) {
      if (active === undefined) {
        const item = queue.current
        if (item === undefined) break
        model.show(queue.shown.state)
        model.beginTurn(toEngine(item.move))
        active = { item, elapsedMs: 0 }
      }
      const remainingMs = active.item.durationMs - active.elapsedMs
      if (budgetMs < remainingMs) {
        active.elapsedMs += budgetMs
        model.poseTurn(active.elapsedMs / active.item.durationMs)
        break
      }
      budgetMs -= remainingMs
      model.endTurn()
      queue.finish(active.item)
      active = undefined
    }
    animation.current = active
    if (active === undefined) model.show(queue.shown.state)
    else invalidate()

    // The model now shows the drag's Puzzle rotations (or the queue dropped
    // them), so the group keeps only what is left of the drag.
    if (snap.current !== undefined && !queue.pending.includes(snap.current.last)) {
      dragGroup.quaternion.copy(snap.current.rest)
      snap.current = undefined
    }
    if (dragging.current === undefined && snap.current === undefined && dragGroup.quaternion.angleTo(SQUARE_ON) > 0) {
      const step = prefersReducedMotion() ? Math.PI : SETTLE_RADIANS_PER_SECOND * Math.min(delta, 0.05)
      dragGroup.quaternion.rotateTowards(SQUARE_ON, step)
      invalidate()
    }
  })

  const stickerAt = (event: ThreeEvent<PointerEvent | MouseEvent>): Sticker | undefined => {
    const sticker = PuzzleModel.stickerOf(event.object)
    return sticker !== undefined && (selectable?.(sticker) ?? true) ? sticker : undefined
  }

  if (onSelect === undefined) {
    return (
      <primitive object={dragGroup}>
        <primitive object={model} />
      </primitive>
    )
  }
  return (
    <primitive object={dragGroup}>
      <primitive
        object={model}
        onClick={(event: ThreeEvent<MouseEvent>) => {
          // Only the nearest thing under the pointer counts.
          event.stopPropagation()
          const sticker = stickerAt(event)
          if (sticker !== undefined) onSelect(sticker)
        }}
        onPointerMove={(event: ThreeEvent<PointerEvent>) => {
          event.stopPropagation()
          if (dragging.current !== undefined) return
          canvas.style.cursor = stickerAt(event) === undefined ? 'default' : 'pointer'
        }}
        onPointerOut={() => {
          if (dragging.current === undefined) canvas.style.cursor = ''
        }}
      />
    </primitive>
  )
}
