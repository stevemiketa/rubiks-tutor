// The Session: a Scramble, every Move made since, and the Solution loaded, if
// any, with the position Playback has reached in it. It is the state that is
// saved and shared; what is on screen right now (the selection, a hint, the
// animation in progress) lives in Tutor.
import { formatMoves, invert, type Move, type Puzzle, type State } from '../engine/index.ts'
import { DEFAULT_PUZZLE, isPuzzleId, puzzleOf, puzzleOfType, type PuzzleId } from '../puzzles/registry.ts'
import { insertRotation, readSolution, stageStarts, writeSolution, type Solution } from './solution.ts'
import { teachingAt, type Teaching } from './teaching.ts'

// Everything a Session holds, as plain data. Add new parts of a Session here,
// give them a starting value in Session.start and a codec in CODECS, and
// update them in the methods that change them; #with carries every other
// field forward unchanged.
interface Fields {
  /**
   * Which Puzzle the Session solves, by its id in the registry, such as
   * '3x3'. Every Move the Session holds is one of that Puzzle's Moves.
   */
  readonly puzzle: PuzzleId
  /** The Turns applied to the solved Puzzle to start the Session. */
  readonly scramble: readonly Move[]
  /** Every Move made since the Scramble, oldest first. It is the undo stack: undo takes its last Move off. */
  readonly history: readonly Move[]
  /** The redo stack: the Moves undone since the last new Move, the most recently undone last. */
  readonly undone: readonly Move[]
  /** The Solution loaded, if any, and where Playback is in it. */
  readonly solution: LoadedSolution | undefined
  /**
   * The ID of the Snapshot the Session is still an unchanged copy of: the
   * one it was opened from, or last shared as. #with forgets it at the first
   * change to what the Session would share.
   */
  readonly snapshotId: string | undefined
}

/**
 * Which way Playback plays: forward toward solved, or backward toward the
 * Cube as it was before Solve.
 */
type PlaybackDirection = 'forward' | 'backward'

/** How fast Playback animates each Move: 1 is normal, 2 twice as fast. */
export type PlaybackSpeed = 0.5 | 1 | 2 | 4

/** The speeds the learner can pick from, slowest first. */
export const PLAYBACK_SPEEDS: readonly PlaybackSpeed[] = [0.5, 1, 2, 4]

/** A Solution loaded into a Session. Playback is a position in it, not a timer. */
interface LoadedSolution {
  readonly solution: Solution
  /** How many of the Solution's Moves have been played: the Cube shows them. */
  readonly position: number
  /**
   * Which way Playback goes on once the scene has shown the current Move, or
   * undefined while it is paused.
   */
  readonly direction: PlaybackDirection | undefined
  readonly speed: PlaybackSpeed
  /** Whether Playback pauses by itself at the end of each Stage. */
  readonly autoPause: boolean
  /**
   * Whether a manual Turn has changed the Cube since Solve, so the Solution
   * no longer fits it. A stale Solution stays loaded to show its Stages, but
   * has nothing to play: its Moves played went into the Move history.
   */
  readonly stale: boolean
}

/**
 * The version of the saved format. Bump it whenever a field is added to
 * Fields or changes how it is saved: data saved in any other version is
 * outdated, and restoring it starts a new Session instead, except for
 * BEFORE_PUZZLES_VERSION. Version 6 saves the puzzle by its id, such as
 * '3x3'. Version 5, which saved 'cube' or 'pocket', was never released.
 */
const SAVED_VERSION = 6

/**
 * The version saved before a Session knew its puzzle: version 6 without the
 * puzzle field. Every Session then was a 3×3 Session, so it restores as one
 * of the Puzzle a Session with no puzzle means, the default, and a learner's
 * work from before there were other Puzzles isn't lost.
 */
const BEFORE_PUZZLES_VERSION = 4

/** A Session as plain data, ready for JSON: the format saved in browser storage. */
export type SavedSession = { readonly version: number } & { readonly [K in keyof Fields]: unknown }

/**
 * A Snapshot as the server's API takes and returns it: the frozen copy of a
 * Session that a share link opens, with its Moves in standard notation and
 * its puzzle type, which is the Puzzle's id, such as '3x3'. A missing type
 * reads as the 3x3, so every share link saved before 2x2 support still opens
 * (ADR 0005).
 */
export interface Snapshot {
  readonly scramble: string
  readonly moves: string
  readonly type?: string
}

/**
 * How one field is saved as plain data, and read back. read is given the
 * Puzzle the Session solves, whose notation its Moves are saved in, and
 * throws on data it can't read.
 */
interface Codec<T> {
  write(value: T): unknown
  read(data: unknown, puzzle: Puzzle): T
}

/** Moves are saved in their Puzzle's notation, like everything else that stores them. */
const moves: Codec<readonly Move[]> = {
  write: (value) => formatMoves(value),
  read: (data, puzzle) => {
    if (typeof data !== 'string') throw new TypeError('Moves are saved as notation')
    return puzzle.parseMoves(data)
  },
}

/**
 * The Puzzle is saved as its id in the registry, such as '3x3'. It is read
 * first, since it says which Puzzle's notation the other fields are in.
 */
const puzzleId = {
  write: (value: PuzzleId) => value,
  read: (data: unknown): PuzzleId => {
    if (!isPuzzleId(data)) throw new TypeError('the Puzzle is saved as the id of a registered Puzzle')
    return data
  },
} satisfies Codec<PuzzleId>

/**
 * The loaded Solution is saved with its Stages as POST /api/solve gives them,
 * and with where Playback is in it, or as null when there is none. Playback
 * restores paused: a reload stops it.
 */
const loadedSolution: Codec<Fields['solution']> = {
  write: (loaded) =>
    loaded === undefined
      ? null
      : {
          stages: writeSolution(loaded.solution),
          position: loaded.position,
          speed: loaded.speed,
          autoPause: loaded.autoPause,
          stale: loaded.stale,
        },
  read: (data, puzzle) => {
    if (data === null) return undefined
    if (typeof data !== 'object') throw new TypeError('a loaded Solution is saved as an object')
    const saved = data as Partial<Record<string, unknown>>
    const solution = readSolution(saved.stages, puzzle)
    const { position, speed, autoPause, stale } = saved
    if (typeof position !== 'number' || !Number.isInteger(position) || position < 0 || position > solution.moves.length) {
      throw new TypeError('the position Playback is at is not in the Solution')
    }
    if (!PLAYBACK_SPEEDS.includes(speed as PlaybackSpeed)) throw new TypeError('the Playback speed is not one of the speeds')
    if (typeof autoPause !== 'boolean' || typeof stale !== 'boolean') throw new TypeError('the Playback settings are not true or false')
    // A stale Solution's Moves played are in the Move history.
    if (stale && position !== 0) throw new TypeError('a stale Solution has no Moves played')
    return { solution, position, direction: undefined, speed: speed as PlaybackSpeed, autoPause, stale }
  },
}

/** A Snapshot's ID is saved as text, or as null when the Session is a copy of none. */
const snapshotId: Codec<Fields['snapshotId']> = {
  write: (id) => id ?? null,
  read: (data) => {
    if (data === null) return undefined
    if (typeof data !== 'string' || data === '') throw new TypeError('a Snapshot ID is saved as text')
    return data
  },
}

// One codec per field. The type requires every field to have one, so a new
// field can't be left out of what is saved.
const CODECS: { readonly [K in keyof Fields]: Codec<Fields[K]> } = {
  puzzle: puzzleId,
  scramble: moves,
  history: moves,
  undone: moves,
  solution: loadedSolution,
  snapshotId,
}
const FIELD_NAMES = Object.keys(CODECS) as (keyof Fields)[]

/**
 * A Session, as an immutable value: every change returns a new Session.
 * The Puzzle on screen is the solved Puzzle, then the Scramble, then the
 * Move history, then the loaded Solution's Moves up to the position Playback
 * has reached.
 */
export class Session {
  readonly #fields: Fields
  /** The State of the Puzzle on screen, as the class comment describes. */
  readonly state: State

  private constructor(fields: Fields, state: State) {
    this.#fields = fields
    this.state = state
  }

  /**
   * A new Session that starts by applying a Scramble to the solved Puzzle:
   * the 3x3 unless another is asked for. The Scramble and every Move after it
   * must be Moves of that Puzzle: a Move of another throws a RangeError.
   */
  static start(scramble: readonly Move[] = [], puzzle: PuzzleId = DEFAULT_PUZZLE): Session {
    return new Session(
      { puzzle, scramble, history: [], undone: [], solution: undefined, snapshotId: undefined },
      puzzleOf(puzzle).puzzle.solved.apply(scramble),
    )
  }

  /**
   * The Session a saved one describes, or undefined if the data is
   * unreadable or was saved in another version of the format. Data saved
   * in BEFORE_PUZZLES_VERSION is read as the default Puzzle's.
   */
  static restore(data: unknown): Session | undefined {
    if (typeof data !== 'object' || data === null) return undefined
    let saved = data as Partial<Record<string, unknown>>
    if (saved.version === BEFORE_PUZZLES_VERSION) saved = { ...saved, puzzle: DEFAULT_PUZZLE }
    else if (saved.version !== SAVED_VERSION) return undefined
    const fields: Partial<Record<keyof Fields, unknown>> = {}
    let puzzle: Puzzle
    try {
      puzzle = puzzleOf(puzzleId.read(saved.puzzle)).puzzle
      for (const name of FIELD_NAMES) fields[name] = CODECS[name].read(saved[name], puzzle)
    } catch {
      return undefined
    }
    const restored = fields as Fields
    // The Puzzle on screen, worked out from the fields as the class comment describes.
    const played = restored.solution?.solution.moves.slice(0, restored.solution.position) ?? []
    return new Session(restored, puzzle.solved.apply([...restored.scramble, ...restored.history, ...played]))
  }

  /**
   * A new Session that starts from a Snapshot: its Scramble, with its Moves
   * as the Move history, so undo can take them back. Given the Snapshot's
   * ID, the Session remembers it is a copy of that Snapshot: see snapshotId.
   * Throws a ParseError if the notation isn't the Puzzle's, and a TypeError
   * if the type names no Puzzle (see puzzleOfType).
   */
  static fromSnapshot(snapshot: Snapshot, id?: string): Session {
    const puzzle = puzzleOfType(snapshot.type)
    const parse = (notation: string) => puzzleOf(puzzle).puzzle.parseMoves(notation)
    const start = Session.start(parse(snapshot.scramble), puzzle)
    const history = parse(snapshot.moves)
    return start.#with({ history, snapshotId: id }, start.state.apply(history))
  }

  /**
   * The Snapshot that sharing this Session saves: the Scramble and the Move
   * history, with the Moves played from a loaded Solution after it, so it
   * shows the Cube as it is now. Undone Moves and the Solution itself are
   * left out.
   */
  toSnapshot(): Snapshot {
    return snapshotOf(this.#fields)
  }

  /** The Session, remembered as a copy of the Snapshot it was just shared as: see snapshotId. */
  sharedAs(id: string): Session {
    return this.#with({ snapshotId: id })
  }

  /**
   * The ID of the Snapshot this Session is still an unchanged copy of: the
   * one it was opened from, or the one it was last shared as. Anything that
   * leaves the Snapshot as it was keeps it, such as Solve loading a Solution
   * or Playback pausing; the first change to what the Session would share
   * (toSnapshot), such as a Move, an undo, or a Move played from a
   * Solution, forgets it for good. Undefined if it is a copy of none.
   */
  get snapshotId(): string | undefined {
    return this.#fields.snapshotId
  }

  /** The Session as plain data, in the versioned format that restore reads. JSON.stringify calls it. */
  toJSON(): SavedSession {
    const fields = this.#fields
    const saved: Record<string, unknown> = { version: SAVED_VERSION }
    for (const name of FIELD_NAMES) saved[name] = write(name, fields)
    return saved as SavedSession
  }

  /** Which Puzzle the Session solves, by its id, such as '3x3'. */
  get puzzle(): PuzzleId {
    return this.#fields.puzzle
  }

  get scramble(): readonly Move[] {
    return this.#fields.scramble
  }

  get history(): readonly Move[] {
    return this.#fields.history
  }

  /** The Moves redo makes again, the next one last. */
  get undone(): readonly Move[] {
    return this.#fields.undone
  }

  /**
   * Whether there is a Move to undo: one in the Move history, or, while a
   * Solution is loaded and not stale, one played from it. Undo never goes
   * back past the Scramble.
   */
  get canUndo(): boolean {
    return this.#fresh === undefined ? this.history.length > 0 : this.previousMove !== undefined
  }

  /**
   * Whether there is a Move to redo: one undone, or, while a Solution is
   * loaded and not stale, one left to play from it.
   */
  get canRedo(): boolean {
    return this.#fresh === undefined ? this.undone.length > 0 : this.nextMove !== undefined
  }

  /**
   * How many Moves the learner has made since the Scramble, which a new
   * Session would lose: those in the Move history, those undone (redo could
   * bring them back), and those played from the loaded Solution.
   */
  get movesMade(): number {
    return this.history.length + this.undone.length + this.position
  }

  /** The loaded Solution, if any. */
  get solution(): Solution | undefined {
    return this.#fields.solution?.solution
  }

  /** How many of the loaded Solution's Moves have been played; 0 with no Solution. */
  get position(): number {
    return this.#fields.solution?.position ?? 0
  }

  /** Whether Playback is playing the loaded Solution forward. */
  get playing(): boolean {
    return this.#fields.solution?.direction === 'forward'
  }

  /** Whether Playback is playing the loaded Solution backward. */
  get reversing(): boolean {
    return this.#fields.solution?.direction === 'backward'
  }

  /** How fast Playback animates each Move. 1× unless the learner picks another speed. */
  get speed(): PlaybackSpeed {
    return this.#fields.solution?.speed ?? 1
  }

  /** Whether the loaded Solution is stale: a manual Turn changed the Cube since Solve. */
  get stale(): boolean {
    return this.#fields.solution?.stale ?? false
  }

  /**
   * Whether a Solution Playback can play is loaded: one that isn't stale.
   * Undo and redo then step back and forward through it.
   */
  get playable(): boolean {
    return this.#fresh !== undefined
  }

  /** Whether Playback pauses by itself at the end of each Stage. On unless the learner turns it off. */
  get autoPause(): boolean {
    return this.#fields.solution?.autoPause ?? true
  }

  /** The loaded Solution's next Move to play, if there is one. A stale Solution has none. */
  get nextMove(): Move | undefined {
    const loaded = this.#fresh
    return loaded?.solution.moves[loaded.position]
  }

  /** The last Move played from the loaded Solution: the one Step back takes back. A stale Solution has none. */
  get previousMove(): Move | undefined {
    const loaded = this.#fresh
    return loaded === undefined || loaded.position === 0 ? undefined : loaded.solution.moves[loaded.position - 1]
  }

  /**
   * What Playback teaches at its position in the loaded Solution: the Stage,
   * the Move reached with its note, and the Algorithm being performed.
   * Undefined with no Solution loaded, a stale one, or one with no Stages.
   */
  get teaching(): Teaching | undefined {
    const loaded = this.#fresh
    return loaded && teachingAt(loaded.solution, loaded.position)
  }

  /** Whether the Puzzle is solved: every face a single color, in any orientation. */
  isSolved(): boolean {
    return this.state.isSolved()
  }

  /**
   * The Session after the learner makes a Move: a Turn or a Cube rotation.
   * It joins the Move history and clears the redo stack, except while a
   * Solution is loaded and not stale:
   * - A Cube rotation goes into the Solution where Playback is, as a Move
   *   played, and every Move after it is relabeled, so the Solution still
   *   solves the Cube. Playback going backward pauses, since it would take
   *   the rotation straight back.
   * - A Turn makes the Solution stale: the Moves played from it join the
   *   Move history first, then the Turn.
   */
  move(move: Move): Session {
    const loaded = this.#fresh
    const state = this.state.apply([move])
    if (loaded !== undefined && !move.isRotation) {
      const s = this.closeSolution()
      const stale = { ...loaded, position: 0, direction: undefined, stale: true }
      return s.#with({ history: [...s.history, move], undone: [], solution: stale }, state)
    }
    // A Solution with no Stages has nowhere to put a rotation, and nothing to relabel.
    const solution = loaded && insertRotation(loaded.solution, loaded.position, move)
    if (loaded !== undefined && solution !== undefined) {
      const direction = loaded.direction === 'backward' ? undefined : loaded.direction
      return this.#with({ solution: { ...loaded, solution, position: loaded.position + 1, direction } }, state)
    }
    return this.#with({ history: [...this.history, move], undone: [] }, state)
  }

  /**
   * The Session with its last Move undone, or this Session if there is none.
   * While a Solution is loaded and not stale, undo is Step back.
   */
  undo(): Session {
    if (this.#fresh !== undefined) return this.stepBack()
    const last = this.history.at(-1)
    if (last === undefined) return this
    return this.#with(
      { history: this.history.slice(0, -1), undone: [...this.undone, last] },
      this.state.apply([last.inverse]),
    )
  }

  /**
   * The Session with the last undone Move made again, or this Session if
   * there is none. While a Solution is loaded and not stale, redo is Step
   * forward.
   */
  redo(): Session {
    if (this.#fresh !== undefined) return this.stepForward()
    const next = this.undone.at(-1)
    if (next === undefined) return this
    return this.#with(
      { history: [...this.history, next], undone: this.undone.slice(0, -1) },
      this.state.apply([next]),
    )
  }

  /**
   * The Session with a Solution loaded at its start, paused. A Solution
   * already loaded is closed first, and the new one keeps its speed and
   * auto-pause setting.
   */
  loadSolution(solution: Solution): Session {
    const { speed, autoPause } = this
    return this.closeSolution().#with({
      solution: { solution, position: 0, direction: undefined, speed, autoPause, stale: false },
    })
  }

  /** Starts Playback forward from the current position. Does nothing with no Move left to play, or a stale Solution. */
  play(): Session {
    const loaded = this.#fresh
    if (loaded === undefined || loaded.direction === 'forward' || this.nextMove === undefined) return this
    return this.#with({ solution: { ...loaded, direction: 'forward' } })
  }

  /**
   * Starts Playback backward from the current position, toward the Cube as
   * it was before Solve. Does nothing at the start.
   */
  reverse(): Session {
    const loaded = this.#fresh
    if (loaded === undefined || loaded.direction === 'backward' || this.previousMove === undefined) return this
    return this.#with({ solution: { ...loaded, direction: 'backward' } })
  }

  /** Pauses Playback on the current position. */
  pause(): Session {
    const loaded = this.#fields.solution
    if (loaded === undefined || loaded.direction === undefined) return this
    return this.#with({ solution: { ...loaded, direction: undefined } })
  }

  /**
   * Plays Playback's next Move, the way it is going: forward, or backward by
   * taking back the last Move played. The scene calls for it once it has
   * shown the Move before. Playback pauses by itself at the end of the
   * Solution and back at its start, and, with auto-pause on, wherever one
   * Stage ends and the next starts, whichever way it is going. Returns this
   * Session while paused.
   */
  playNext(): Session {
    const loaded = this.#fresh
    if (loaded?.direction === undefined) return this
    const { solution } = loaded
    const position = loaded.position + (loaded.direction === 'forward' ? 1 : -1)
    if (position < 0 || position > solution.moves.length) return this
    const stops =
      position === 0 || position === solution.moves.length || (loaded.autoPause && stageStarts(solution).includes(position))
    return this.#at(loaded, position, stops ? undefined : loaded.direction)
  }

  /**
   * Scrubs to a position in the loaded Solution: the Cube shows its Moves up
   * to there, and Playback pauses. Throws a RangeError for a position that
   * isn't in the Solution (0 to its number of Moves). Returns this Session
   * with no Solution loaded, or a stale one.
   */
  seek(position: number): Session {
    const loaded = this.#fresh
    if (loaded === undefined) return this
    if (!Number.isInteger(position) || position < 0 || position > loaded.solution.moves.length) {
      throw new RangeError(`position ${position} isn't in a Solution of ${loaded.solution.moves.length} Moves`)
    }
    return this.#at(loaded, position, undefined)
  }

  /**
   * Jumps to the first Move of one of the loaded Solution's Stages, by its
   * index in Stage order, and pauses. Throws a RangeError for a Stage it
   * doesn't have. Returns this Session with no Solution loaded, or a stale one.
   */
  jumpToStage(index: number): Session {
    const loaded = this.#fresh
    if (loaded === undefined) return this
    const start = stageStarts(loaded.solution)[index]
    if (start === undefined) throw new RangeError(`the Solution has no Stage ${index}`)
    return this.#at(loaded, start, undefined)
  }

  /** Changes how fast Playback animates each Move. Does nothing with no Solution loaded. */
  setSpeed(speed: PlaybackSpeed): Session {
    const loaded = this.#fields.solution
    if (loaded === undefined || loaded.speed === speed) return this
    return this.#with({ solution: { ...loaded, speed } })
  }

  /** Turns auto-pause at the end of each Stage on or off. Does nothing with no Solution loaded. */
  setAutoPause(on: boolean): Session {
    const loaded = this.#fields.solution
    if (loaded === undefined || loaded.autoPause === on) return this
    return this.#with({ solution: { ...loaded, autoPause: on } })
  }

  /**
   * Step forward: pauses Playback and plays the loaded Solution's next Move.
   * Returns this Session if there is none.
   */
  stepForward(): Session {
    const loaded = this.#fresh
    if (loaded === undefined || this.nextMove === undefined) return this
    return this.#at(loaded, loaded.position + 1, undefined)
  }

  /**
   * Step back: pauses Playback and takes back the last Move played from the
   * loaded Solution. Returns this Session if none has been played.
   */
  stepBack(): Session {
    const loaded = this.#fresh
    if (loaded === undefined || this.previousMove === undefined) return this
    return this.#at(loaded, loaded.position - 1, undefined)
  }

  /**
   * Closes the loaded Solution: the Moves played so far move into the Move
   * history, and the Cube stays as it is. Returns this Session if none is loaded.
   */
  closeSolution(): Session {
    const loaded = this.#fields.solution
    if (loaded === undefined) return this
    const played = loaded.solution.moves.slice(0, loaded.position)
    if (played.length === 0) return this.#with({ solution: undefined })
    return this.#with({ solution: undefined, history: [...this.history, ...played], undone: [] })
  }

  // The Session with Playback at another position in the loaded Solution,
  // going the given way. The Puzzle plays or takes back the Moves in between.
  #at(loaded: LoadedSolution, position: number, direction: PlaybackDirection | undefined): Session {
    if (position === loaded.position && direction === loaded.direction) return this
    const { moves } = loaded.solution
    const state =
      position >= loaded.position
        ? this.state.apply(moves.slice(loaded.position, position))
        : this.state.apply(invert(moves.slice(position, loaded.position)))
    return this.#with({ solution: { ...loaded, position, direction } }, state)
  }

  // The loaded Solution, if Playback can play it: it isn't stale.
  get #fresh(): LoadedSolution | undefined {
    const loaded = this.#fields.solution
    return loaded?.stale ? undefined : loaded
  }

  // Every change makes a new Session here. A Session is a copy of a
  // Snapshot only until what it would share changes, unless the change
  // says which Snapshot it is a copy of.
  #with(changes: Partial<Fields>, state: State = this.state): Session {
    const fields = { ...this.#fields, ...changes }
    if (fields.snapshotId !== undefined && !('snapshotId' in changes) && !sameSnapshot(this.#fields, fields)) {
      return new Session({ ...fields, snapshotId: undefined }, state)
    }
    return new Session(fields, state)
  }
}

/** The one place that decides what a Snapshot holds: see Session.toSnapshot. */
function snapshotOf(fields: Fields): Snapshot {
  const loaded = fields.solution
  const played = loaded === undefined ? [] : loaded.solution.moves.slice(0, loaded.position)
  return {
    scramble: formatMoves(fields.scramble),
    moves: formatMoves([...fields.history, ...played]),
    type: fields.puzzle,
  }
}

function sameSnapshot(a: Fields, b: Fields): boolean {
  const [x, y] = [snapshotOf(a), snapshotOf(b)]
  return x.scramble === y.scramble && x.moves === y.moves && x.type === y.type
}

function write<K extends keyof Fields>(name: K, fields: Fields): unknown {
  return CODECS[name].write(fields[name])
}
