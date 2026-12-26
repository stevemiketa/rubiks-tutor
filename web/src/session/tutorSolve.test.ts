// Solve and Playback in the Tutor: asking the solver, loading its Solution,
// and playing it one Move at a time as the scene finishes each.
import { afterEach, describe, expect, it, vi } from 'vitest'
import { formatMoves, type Move, type State } from '../engine/index.ts'
import { PUZZLE as CUBE_2X2 } from '../puzzles/2x2/index.ts'
import { PUZZLE } from '../puzzles/3x3/index.ts'
import {
  Session,
  SolveRefused,
  Tutor,
  parseSolveResponse,
  type MoveQueue,
  type SolveResult,
  type TutorOptions,
} from './index.ts'

// The 3x3's Moves, in its notation.
const parseMoves = (notation: string): Move[] => PUZZLE.parseMoves(notation)

// The 3×3's Sticker at a row and column of a face: face*9 + row*3 + col, as
// laid out in internal/puzzles/cube3x3/doc.go.
const stickerAt = (face: string, row: number, col: number): number => 'URFDLB'.indexOf(face) * 9 + row * 3 + col

// The name of the color of Sticker s in a 3×3 State, such as 'white'.
const colorAt = (state: State, s: number): string | undefined => PUZZLE.definition.colors[state.colors[s] ?? -1]?.name

// Recorded from the Go solver (POST /api/solve) for this Scramble and Move history.
const scramble = "D2 F' R U2 B L' D R2 F U' L2 B' D' R F2 U L D2 B2 R' U2 F L' B D'"
const history = 'M x'
const recorded = {
  solved: false,
  stages: [
    {
      id: 'white-cross',
      name: 'White cross',
      goal: 'Make a white cross on top, with each edge matching the center beside it.',
      moves: "U B2 R' D' B2 U B U' L",
      notes: [
        { at: 0, text: 'put the white-green edge in place, white on top, next to the green center' },
        { at: 1, text: 'move the white-red edge toward its place next to the red center' },
        { at: 2, text: 'put the white-red edge in place, white on top, next to the red center' },
        { at: 3, text: 'move the white-blue edge toward its place next to the blue center' },
        { at: 4, text: 'put the white-blue edge in place, white on top, next to the blue center' },
        { at: 5, text: 'move the white-orange edge toward its place; this moves the cross out of the way for now' },
        { at: 6, text: 'move the white-orange edge toward its place next to the orange center' },
        { at: 7, text: 'bring back the cross' },
        { at: 8, text: 'put the white-orange edge in place, white on top, next to the orange center' },
      ],
      algorithms: [],
      pieces: ['white-green edge', 'white-red edge', 'white-blue edge', 'white-orange edge'],
    },
  ],
}

function play(session: Session, notation: string): Session {
  return parseMoves(notation).reduce((s, move) => s.move(move), session)
}

const scrambled = (): Session => play(Session.start(parseMoves(scramble)), history)

// A solver the test answers by hand: each call waits until the test resolves
// or rejects it.
function handSolver() {
  const calls: { scramble: string; moves: string; resolve: (r: SolveResult) => void; reject: (e: Error) => void }[] =
    []
  const solve = (s: readonly Move[], m: readonly Move[]) =>
    new Promise<SolveResult>((resolve, reject) => {
      calls.push({ scramble: formatMoves(s), moves: formatMoves(m), resolve, reject })
    })
  return { calls, solve }
}

// A solver that always answers with the recorded Solution.
const recordedSolver = () => Promise.resolve(parseSolveResponse(recorded))

// The recorded Stage split in two by hand, for a Solution with a boundary
// between Stages: the same Moves, so it solves the same Cube.
const [crossStage] = recorded.stages
const twoStageSolver = () =>
  Promise.resolve(
    parseSolveResponse({
      solved: false,
      stages: [
        { ...crossStage, moves: "U B2 R' D' B2", notes: [], pieces: [] },
        { ...crossStage, id: 'white-corners', name: 'White corners', moves: "U B U' L", notes: [], pieces: [] },
      ],
    }),
  )

function tutorWith(session: Session, options: TutorOptions = {}): Tutor {
  return new Tutor(session, options)
}

// Plays the queue the way the scene does: finishes the current Move, which
// may queue the next, until nothing is left.
function playAll(queue: MoveQueue): void {
  for (let item = queue.current; item !== undefined; item = queue.current) queue.finish(item)
}

const queued = (queue: MoveQueue): string => formatMoves(queue.pending.map((q) => q.move))

describe('Tutor.solve', () => {
  it('sends the Scramble and the Move history, and loads the Solution, paused at its start', async () => {
    const solver = handSolver()
    const tutor = tutorWith(scrambled(), { solve: solver.solve })

    const done = tutor.solve()
    expect(tutor.getState().solveStatus).toBe('solving')
    expect(solver.calls.map((c) => [c.scramble, c.moves])).toEqual([[scramble, history]])

    solver.calls[0]?.resolve(parseSolveResponse(recorded))
    await done

    const { session, solveStatus } = tutor.getState()
    expect(solveStatus).toBe('idle')
    expect(session.solution?.stages.map((s) => s.name)).toEqual(['White cross'])
    expect(session.position).toBe(0)
    expect(session.playing).toBe(false)
    expect(session.state.toString()).toBe(scrambled().state.toString())
    expect(tutor.queue.isIdle).toBe(true)
  })

  it('does nothing while the Scramble plays', async () => {
    const solver = handSolver()
    const tutor = Tutor.open({ solve: solver.solve })
    expect(tutor.getState().scrambling).toBe(true)

    await tutor.solve()

    expect(solver.calls).toEqual([])
    expect(tutor.getState().solveStatus).toBe('idle')
  })

  it('says when the Cube is already solved, until the next Move', async () => {
    const tutor = tutorWith(play(Session.start(parseMoves('R U')), "U' R'"), {
      solve: () => Promise.resolve({ solved: true }),
    })

    await tutor.solve()

    expect(tutor.getState().solveStatus).toBe('already-solved')
    expect(tutor.getState().session.solution).toBeUndefined()

    tutor.rotate('left')
    expect(tutor.getState().solveStatus).toBe('idle')
  })

  it('says when Solve fails, and trying again can succeed', async () => {
    const solver = handSolver()
    const tutor = tutorWith(scrambled(), { solve: solver.solve })

    const first = tutor.solve()
    solver.calls[0]?.reject(new Error('offline'))
    await first
    expect(tutor.getState().solveStatus).toBe('failed')
    expect(tutor.getState().session.solution).toBeUndefined()

    const retry = tutor.solve()
    expect(tutor.getState().solveStatus).toBe('solving')
    solver.calls[1]?.resolve(parseSolveResponse(recorded))
    await retry
    expect(tutor.getState().solveStatus).toBe('idle')
    expect(tutor.getState().session.solution?.stages).toHaveLength(1)
  })

  // The server's answers, through the real POST /api/solve client.
  describe.each([
    ['413, a Session with more Moves than Solve takes', 413, 'too-many-moves'],
    ['400, a request the solver refuses', 400, 'rejected'],
    ['422, another refusal', 422, 'rejected'],
    ['429, too many requests for now', 429, 'failed'],
    ['408, a request that took too long', 408, 'failed'],
    ['500, a server error', 500, 'failed'],
    ['503, a server that is unavailable', 503, 'failed'],
  ] as const)('when the server answers %s', (_, status, solveStatus) => {
    afterEach(() => vi.unstubAllGlobals())

    it(`says so as '${solveStatus}'`, async () => {
      vi.stubGlobal('fetch', () => Promise.resolve(Response.json({ code: 'x', message: 'y' }, { status })))
      const tutor = tutorWith(scrambled())

      await tutor.solve()

      expect(tutor.getState().solveStatus).toBe(solveStatus)
      expect(tutor.getState().session.solution).toBeUndefined()
    })
  })

  it('says the server couldn’t be reached as a failure that trying again may fix', async () => {
    vi.stubGlobal('fetch', () => Promise.reject(new TypeError('Failed to fetch')))
    const tutor = tutorWith(scrambled())

    await tutor.solve()

    expect(tutor.getState().solveStatus).toBe('failed')
    vi.unstubAllGlobals()
  })

  it('clears a refusal at the next Move, as it does a failure', async () => {
    const solver = handSolver()
    const tutor = tutorWith(scrambled(), { solve: solver.solve })
    const done = tutor.solve()
    solver.calls[0]?.reject(new SolveRefused(413))
    await done
    expect(tutor.getState().solveStatus).toBe('too-many-moves')

    tutor.rotate('left')

    expect(tutor.getState().solveStatus).toBe('idle')
  })

  it('drops a Solution for a Cube that changed while Solve was waiting', async () => {
    const solver = handSolver()
    const tutor = tutorWith(scrambled(), { solve: solver.solve })

    const done = tutor.solve()
    tutor.rotate('left')
    solver.calls[0]?.resolve(parseSolveResponse(recorded))
    await done

    expect(tutor.getState().session.solution).toBeUndefined()
    expect(tutor.getState().solveStatus).toBe('idle')
  })

  it('sends the Moves already played from a loaded Solution as part of the Move history', async () => {
    const solver = handSolver()
    const tutor = tutorWith(scrambled(), { solve: solver.solve })
    const first = tutor.solve()
    solver.calls[0]?.resolve(parseSolveResponse(recorded))
    await first
    tutor.play()
    tutor.queue.finish(tutor.queue.current!)
    tutor.pause()
    playAll(tutor.queue)

    void tutor.solve()

    expect(solver.calls[1]?.moves).toBe('M x U B2')
  })
})

describe('Tutor Playback', () => {
  async function solved(options: TutorOptions = {}): Promise<Tutor> {
    const tutor = tutorWith(scrambled(), { solve: recordedSolver, ...options })
    await tutor.solve()
    return tutor
  }

  it('plays the Solution one Move at a time, queuing each when the one before finishes, then stops', async () => {
    const tutor = await solved()

    tutor.play()
    expect(tutor.getState().session.playing).toBe(true)
    expect(queued(tutor.queue)).toBe('U')

    tutor.queue.finish(tutor.queue.current!)
    expect(queued(tutor.queue)).toBe('B2')
    expect(tutor.getState().session.position).toBe(2)

    playAll(tutor.queue)

    const { session } = tutor.getState()
    expect(session.position).toBe(9)
    expect(session.playing).toBe(false)
    expect(tutor.queue.shown.toString()).toBe(session.state.toString())
    // The recorded Stage leaves a white cross on top.
    const top = [stickerAt('U', 0, 1), stickerAt('U', 1, 0), stickerAt('U', 1, 1), stickerAt('U', 1, 2), stickerAt('U', 2, 1)]
    expect(top.map((s) => colorAt(session.state, s))).toEqual(['white', 'white', 'white', 'white', 'white'])
  })

  it('pauses on the current Move: it finishes, and nothing more is queued until Play', async () => {
    const tutor = await solved()
    tutor.play()

    tutor.pause()
    playAll(tutor.queue)

    expect(tutor.getState().session.position).toBe(1)
    expect(tutor.getState().session.playing).toBe(false)
    expect(tutor.queue.isIdle).toBe(true)

    tutor.play()
    expect(queued(tutor.queue)).toBe('B2')
  })

  it('waits for a Move still animating before playing the first Move', async () => {
    const tutor = await solved()
    tutor.select(stickerAt('F', 1, 1))
    tutor.turn('up')
    tutor.turn('down')
    await tutor.solve()

    tutor.play()

    expect(queued(tutor.queue)).toBe("M' M")
    playAll(tutor.queue)
    expect(tutor.getState().session.position).toBe(9)
  })

  it('plays on through a Cube rotation the learner makes, with the Moves after it relabeled', async () => {
    const tutor = await solved()
    tutor.play()
    tutor.queue.finish(tutor.queue.current!)

    tutor.rotate('left')
    // The rotation shows once the Move animating now finishes.
    expect(queued(tutor.queue)).toBe('B2 y')
    playAll(tutor.queue)

    const { session } = tutor.getState()
    expect(formatMoves(session.history)).toBe('M x')
    // y brings the right Layer to the front, the back to the right and the left to the back.
    expect(formatMoves(session.solution?.moves ?? [])).toBe("U B2 y F' D' R2 U R U' B")
    expect(session.position).toBe(10)
    expect(tutor.queue.shown.toString()).toBe(session.state.toString())
    const top = [stickerAt('U', 0, 1), stickerAt('U', 1, 0), stickerAt('U', 1, 1), stickerAt('U', 1, 2), stickerAt('U', 2, 1)]
    expect(top.map((s) => colorAt(session.state, s))).toEqual(['white', 'white', 'white', 'white', 'white'])
  })

  it('stops Playback when the learner turns a Layer, which makes the Solution stale', async () => {
    const tutor = await solved()
    tutor.play()
    tutor.queue.finish(tutor.queue.current!)

    tutor.select(stickerAt('F', 1, 1))
    tutor.turn('up')
    expect(queued(tutor.queue)).toBe("B2 M'")
    playAll(tutor.queue)

    const { session } = tutor.getState()
    expect(session.stale).toBe(true)
    expect(session.playing).toBe(false)
    expect(formatMoves(session.history)).toBe("M x U B2 M'")
    expect(tutor.queue.isIdle).toBe(true)
    expect(tutor.queue.shown.toString()).toBe(session.state.toString())
  })

  it('shows every Move at once when there is no scene to animate them', async () => {
    const tutor = await solved({ animates: () => false })

    tutor.play()

    const { session } = tutor.getState()
    expect(session.position).toBe(9)
    expect(session.playing).toBe(false)
    expect(tutor.queue.isIdle).toBe(true)
    expect(tutor.queue.shown.toString()).toBe(session.state.toString())
  })

  it('steps forward and back one Move at a time, animating each, and stops back at the Cube from before Solve', async () => {
    const tutor = await solved()

    tutor.stepForward()
    tutor.stepForward()
    expect(queued(tutor.queue)).toBe('U B2')
    expect(tutor.getState().session.position).toBe(2)

    tutor.stepBack()
    expect(queued(tutor.queue)).toBe('U B2 B2')
    playAll(tutor.queue)
    expect(tutor.getState().session.position).toBe(1)
    expect(tutor.queue.shown.toString()).toBe(tutor.getState().session.state.toString())

    tutor.stepBack()
    tutor.stepBack()
    expect(queued(tutor.queue)).toBe("U'")
    playAll(tutor.queue)
    expect(tutor.getState().session.position).toBe(0)
    expect(tutor.queue.shown.toString()).toBe(scrambled().state.toString())
  })

  it('pauses Playback to step: the step plays after the Move animating now, and nothing after it', async () => {
    const tutor = await solved()
    tutor.play()

    tutor.stepForward()
    playAll(tutor.queue)

    expect(tutor.getState().session.playing).toBe(false)
    expect(tutor.getState().session.position).toBe(2)
    expect(tutor.queue.shown.toString()).toBe(tutor.getState().session.state.toString())
  })

  it('animates a half Turn in the Solution as one 180° Move', async () => {
    const tutor = await solved()
    tutor.stepForward()
    playAll(tutor.queue)

    tutor.stepForward()

    expect(tutor.queue.pending).toHaveLength(1)
    expect(tutor.queue.current?.move.name).toBe('B2')
  })

  it('reverses one Move at a time as the scene finishes each, and stops at the Cube from before Solve', async () => {
    const tutor = await solved()
    tutor.stepForward()
    tutor.stepForward()
    tutor.stepForward()

    tutor.reverse()
    expect(tutor.getState().session.reversing).toBe(true)
    // The steps finish first; then Playback takes back R', then B2.
    expect(queued(tutor.queue)).toBe("U B2 R'")
    playAll(tutor.queue)

    const { session } = tutor.getState()
    expect(session.position).toBe(0)
    expect(session.reversing).toBe(false)
    expect(tutor.queue.shown.toString()).toBe(scrambled().state.toString())
  })

  it('animates the Solution’s Moves at the speed the learner picks', async () => {
    const tutor = await solved()

    tutor.setSpeed(2)
    tutor.play()
    expect(tutor.getState().session.speed).toBe(2)
    // At 1× a quarter Turn takes 250 ms and a half Turn 375 ms.
    expect(tutor.queue.current?.durationMs).toBe(125)
    tutor.queue.finish(tutor.queue.current!)
    expect(tutor.queue.current?.durationMs).toBe(187.5)

    tutor.setSpeed(0.5)
    tutor.stepBack()
    expect(tutor.queue.pending.map((q) => q.durationMs)).toEqual([187.5, 750])
  })

  it('scrubs to any Move at once, pausing Playback', async () => {
    const tutor = await solved()
    tutor.play()

    tutor.seek(5)

    const { session } = tutor.getState()
    expect(session.position).toBe(5)
    expect(session.playing).toBe(false)
    expect(tutor.queue.isIdle).toBe(true)
    expect(tutor.queue.shown.toString()).toBe(play(scrambled(), "U B2 R' D' B2").state.toString())

    tutor.seek(1)
    expect(tutor.queue.shown.toString()).toBe(play(scrambled(), 'U').state.toString())
  })

  it('jumps to a Stage’s first Move at once', async () => {
    const tutor = await solved({ solve: twoStageSolver })
    tutor.play()

    tutor.jumpToStage(1)

    const { session } = tutor.getState()
    expect(session.position).toBe(5)
    expect(session.playing).toBe(false)
    expect(tutor.queue.isIdle).toBe(true)
    expect(tutor.queue.shown.toString()).toBe(play(scrambled(), "U B2 R' D' B2").state.toString())
  })

  it('pauses at the end of each Stage, until the learner turns auto-pause off', async () => {
    const tutor = await solved({ solve: twoStageSolver })

    tutor.play()
    playAll(tutor.queue)
    expect(tutor.getState().session.position).toBe(5)
    expect(tutor.getState().session.playing).toBe(false)

    tutor.jumpToStage(0)
    tutor.setAutoPause(false)
    tutor.play()
    playAll(tutor.queue)
    expect(tutor.getState().session.position).toBe(9)
    expect(tutor.getState().session.autoPause).toBe(false)
  })

  it('plays and pauses with Space while a Solution is loaded, and leaves Space to the browser otherwise', async () => {
    const tutor = tutorWith(scrambled(), { solve: recordedSolver })
    expect(tutor.press({ key: ' ' })).toBe(false)
    await tutor.solve()

    expect(tutor.press({ key: ' ' })).toBe(true)
    expect(tutor.getState().session.playing).toBe(true)
    expect(tutor.press({ key: ' ' })).toBe(true)
    expect(tutor.getState().session.playing).toBe(false)

    playAll(tutor.queue)
    tutor.reverse()
    tutor.press({ key: ' ' })
    expect(tutor.getState().session.reversing).toBe(false)

    const withModifiers = [{ shiftKey: true }, { ctrlKey: true }, { metaKey: true }, { altKey: true }]
    expect(withModifiers.map((m) => tutor.press({ key: ' ', ...m }))).toEqual([false, false, false, false])
  })
})

// Recorded from the Go solver (POST /api/solve, type 2x2) for this 2x2 Scramble.
const scramble2x2 = "R U' F2 R2 U F' R U2 F R' U"
const YELLOW_CORNERS = [
  'yellow-green-red corner',
  'yellow-green-orange corner',
  'yellow-blue-red corner',
  'yellow-blue-orange corner',
]
const recorded2x2 = {
  solved: false,
  stages: [
    {
      id: 'white-corners',
      name: 'White corners',
      goal: 'Fill in the white corners to finish the first layer.',
      moves: "x' y D R' D' R D y2 D' R' D' R D R' D' R D R' D' R D y' D' R' D' R D R' D' R D R' D' R D",
      notes: [
        { at: 0, text: 'rotate the Cube so the white-green-orange corner has white on top' },
        { at: 1, text: "rotate so the white-green-red corner's place is at front-right" },
        { at: 2, text: 'turn the bottom so the white-green-red corner is below its place' },
        { at: 7, text: "rotate so the white-blue-orange corner's place is at front-right" },
        { at: 8, text: 'turn the bottom so the white-blue-orange corner is below its place' },
        { at: 21, text: "rotate so the white-blue-red corner's place is at front-right" },
        { at: 22, text: 'turn the bottom so the white-blue-red corner is below its place' },
      ],
      algorithms: [3, 9, 13, 17, 23, 27, 31].map((start) => ({
        name: 'Corner trigger',
        notation: "R' D' R D",
        start,
        length: 4,
      })),
      pieces: ['white-green-red corner', 'white-green-orange corner', 'white-blue-red corner', 'white-blue-orange corner'],
    },
    {
      id: 'yellow-face',
      name: 'Yellow face',
      goal: 'Twist the top corners until the whole top is yellow.',
      moves: "x2 U' R U R' U R U2 R' U R U R' U R U2 R'",
      notes: [
        { at: 0, text: 'turn the Cube over so the white face is on the bottom' },
        { at: 1, text: 'turn the top so the front-left corner has yellow facing left' },
        { at: 9, text: 'turn the top so the one corner with yellow on top is at front-left' },
      ],
      algorithms: [2, 10].map((start) => ({ name: 'Sune', notation: "R U R' U R U2 R'", start, length: 7 })),
      pieces: YELLOW_CORNERS,
    },
    {
      id: 'yellow-corners',
      name: 'Yellow corners',
      goal: 'Move the top corners to their correct spots.',
      moves: "U' y2 R' F R' B2 R F' R' B2 R2",
      notes: [
        { at: 0, text: 'turn the top so the yellow-blue-red corner is in place' },
        { at: 1, text: 'rotate so the yellow-blue-red corner, which is in place, is at front-left' },
      ],
      algorithms: [{ name: 'A-perm', notation: "R' F R' B2 R F' R' B2 R2", start: 2, length: 9 }],
      pieces: YELLOW_CORNERS,
    },
  ],
}

describe('Tutor on the 2x2', () => {
  const scrambled2x2 = (): Session => Session.start(CUBE_2X2.parseMoves(scramble2x2), '2x2')
  const recorded2x2Solver = () => Promise.resolve(parseSolveResponse(recorded2x2, '2x2'))

  it('asks the solver to solve the 2x2, and reads its Solution in the 2x2’s Moves', async () => {
    const asked: unknown[] = []
    const tutor = tutorWith(scrambled2x2(), {
      solve: (s, m, puzzle) => {
        asked.push([formatMoves(s), formatMoves(m), puzzle])
        return Promise.resolve(parseSolveResponse(recorded2x2, puzzle))
      },
    })

    await tutor.solve()

    expect(asked).toEqual([[scramble2x2, '', '2x2']])
    const { solution } = tutor.getState().session
    expect(solution?.stages.map((s) => s.name)).toEqual(['White corners', 'Yellow face', 'Yellow corners'])
    expect(solution?.moves.every((m) => m.puzzle === CUBE_2X2)).toBe(true)
  })

  it('plays the 2x2’s Solution to the end, Puzzle rotations and all, and the 2x2 is then solved', async () => {
    const tutor = tutorWith(scrambled2x2(), { solve: recorded2x2Solver })
    await tutor.solve()
    tutor.setAutoPause(false)
    expect(tutor.getState().session.isSolved()).toBe(false)

    tutor.play()
    playAll(tutor.queue)

    const { session } = tutor.getState()
    expect(session.position).toBe(session.solution?.moves.length)
    expect(session.playing).toBe(false)
    expect(session.isSolved()).toBe(true)
    expect(tutor.queue.shown.toString()).toBe(session.state.toString())
    // The Solution ends with white on the bottom, so the 2x2 is solved facing
    // another way than it started: there are no centers to say which way is
    // the right one.
    expect(session.state.toString()).not.toBe(CUBE_2X2.solved.toString())
  })

  it('pauses at the end of each Stage, with each Stage’s Pieces highlighted', async () => {
    const tutor = tutorWith(scrambled2x2(), { solve: recorded2x2Solver })
    await tutor.solve()
    const highlighted = () => tutor.getState().session.teaching?.stage.pieces

    expect(highlighted()).toEqual(recorded2x2.stages[0]?.pieces)
    tutor.play()
    playAll(tutor.queue)
    expect(tutor.getState().session.position).toBe(35)
    expect(tutor.getState().session.isSolved()).toBe(false)
    tutor.stepForward()
    expect(highlighted()).toEqual(YELLOW_CORNERS)
    expect(tutor.getState().session.teaching?.stage.id).toBe('yellow-face')
  })
})
