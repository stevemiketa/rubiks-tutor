// Puzzles, their Moves and their States: the TypeScript twin of
// internal/engine (ADR 0005). A Puzzle is made from the definition JSON its
// Go module generates, which already holds how each Move reorders the
// Stickers, so this engine needs no geometry of its own.
import { check } from './check.ts'
import type { Definition } from './definition.ts'

// What a Puzzle works out from its definition once, shared by its Moves and
// States.
interface Tables {
  readonly puzzle: Puzzle
  readonly definition: Definition
  /** faceOf[s] is the index of Sticker s's face. */
  readonly faceOf: readonly number[]
  /** firstOn[f] is the first Sticker on face f. */
  readonly firstOn: readonly number[]
  readonly moves: readonly Move[]
  /** inverse[i] is the index of the Move that undoes moves[i]. */
  readonly inverse: readonly number[]
  /** For a Puzzle rotation r, relabeled.get(r)[i] is the index of moves[i] relabeled through it. */
  readonly relabeled: ReadonlyMap<number, readonly number[]>
}

/**
 * One of a Puzzle's Moves: a single Turn or Puzzle rotation. Each Move
 * belongs to one Puzzle, which makes it once, so compare Moves with ===.
 */
export class Move {
  /** The Move's name in its Puzzle's notation, such as "R'" on the 3×3. */
  readonly name: string
  /** The name of the Layer a Turn turns, or undefined for a Puzzle rotation. */
  readonly layer: string | undefined
  /** The name of the Puzzle rotation the Move makes, or undefined for a Turn. */
  readonly rotation: string | undefined
  /** How far the Move turns, in degrees clockwise as seen from the tip of its axis. */
  readonly angle: number
  /** How the Move reorders the Stickers: the Sticker at index i moves to index perm[i]. */
  readonly perm: readonly number[]
  readonly #tables: Tables
  readonly #index: number

  /** Moves come from their Puzzle; there's no making one directly. */
  constructor(tables: Tables, index: number) {
    const def = tables.definition.moves[index]
    if (def === undefined) throw new RangeError(`engine: no Move ${index}`)
    this.name = def.name
    this.layer = def.layer
    this.rotation = def.rotation
    this.angle = def.angle
    this.perm = def.perm
    this.#tables = tables
    this.#index = index
  }

  /** The Puzzle the Move belongs to. */
  get puzzle(): Puzzle {
    return this.#tables.puzzle
  }

  /** The Move that undoes this one: the same Layer or Puzzle rotation turned back by the same angle, such as R' for R. */
  get inverse(): Move {
    return this.#tables.moves[this.#tables.inverse[this.#index] as number] as Move
  }

  /** Whether the Move is a Puzzle rotation rather than a Turn. */
  get isRotation(): boolean {
    return this.rotation !== undefined
  }

  /**
   * The Move that does physically what this one did, once the Puzzle
   * rotation rotation has been made: applying this Move then rotation gives
   * the same State as applying rotation then the relabeled Move. On the 3×3,
   * for example, F relabeled through y is L, because y brings the front Layer
   * to the left. Throws if rotation is not a Puzzle rotation of this Move's
   * Puzzle.
   */
  relabel(rotation: Move): Move {
    const row = rotation.puzzle === this.puzzle ? this.#tables.relabeled.get(rotation.#index) : undefined
    if (row === undefined) {
      throw new RangeError(`engine: relabeling through ${rotation.name}, which is not a Puzzle rotation of this Puzzle`)
    }
    return this.#tables.moves[row[this.#index] as number] as Move
  }

  toString(): string {
    return this.name
  }
}

/** The sequence that undoes a sequence: each Move inverted, in reverse order. */
export function invert(moves: readonly Move[]): Move[] {
  return moves.map((m) => m.inverse).reverse()
}

/**
 * A Puzzle's state: the color of each of its Stickers as currently seen.
 * States are values: apply returns a new one. Compare two with toString.
 */
export class State {
  /** The color of each Sticker, as an index into the definition's colors, by Sticker index. */
  readonly colors: readonly number[]
  readonly #tables: Tables

  /**
   * States come from their Puzzle, or from applying Moves to another State;
   * there's no making one directly. The State keeps colors, and freezes it.
   */
  constructor(tables: Tables, colors: number[]) {
    this.#tables = tables
    this.colors = Object.freeze(colors)
  }

  /** The Puzzle the State belongs to. */
  get puzzle(): Puzzle {
    return this.#tables.puzzle
  }

  /** The State after the Moves, in order. Throws if a Move belongs to another Puzzle. */
  apply(moves: readonly Move[]): State {
    if (moves.length === 0) return this
    let current = this.colors
    let next: number[] = []
    for (const move of moves) {
      if (move.puzzle !== this.puzzle) throw new RangeError(`engine: applying ${move.name}, a Move of another Puzzle`)
      const from = current
      next = new Array<number>(from.length)
      move.perm.forEach((to, s) => {
        next[to] = from[s] as number
      })
      current = next
    }
    return new State(this.#tables, next)
  }

  /** Whether every face is a single color, whichever color that is, so a Puzzle rotation never unsolves a Puzzle. */
  isSolved(): boolean {
    const { faceOf, firstOn } = this.#tables
    return this.colors.every((color, s) => color === this.colors[firstOn[faceOf[s] as number] as number])
  }

  /**
   * The State as one group of color letters per face, in face order,
   * separated by single spaces. Each group lists the face's Stickers in index
   * order.
   */
  toString(): string {
    const { definition, faceOf } = this.#tables
    let text = ''
    this.colors.forEach((color, s) => {
      if (s > 0 && faceOf[s] !== faceOf[s - 1]) text += ' '
      text += definition.colors[color]?.letter ?? '?'
    })
    return text
  }
}

/** The first invalid token in a Move sequence. */
export class ParseError extends Error {
  /** The invalid token's text. */
  readonly token: string
  /** The 0-based character offset where the token starts. */
  readonly offset: number

  constructor(token: string, offset: number) {
    super(`invalid Move "${token}" at offset ${offset}`)
    this.name = 'ParseError'
    this.token = token
    this.offset = offset
  }
}

/** Prints a Move sequence in its Puzzle's notation, separated by single spaces. */
export function formatMoves(moves: readonly Move[]): string {
  return moves.map((m) => m.name).join(' ')
}

// Only ASCII whitespace separates Move tokens, as in the Go engine.
const TOKEN = /[^ \t\n\r]+/g

/**
 * A Puzzle the engine can work with, made from its definition. It never
 * changes afterward.
 */
export class Puzzle {
  /** The Puzzle's id, such as "3x3". */
  readonly id: string
  /** The definition the Puzzle was made from. It is frozen. */
  readonly definition: Definition
  /** Every Move, in the order the definition lists them. */
  readonly moves: readonly Move[]
  /** The solved Puzzle: each Sticker the color of its face. */
  readonly solved: State
  readonly #tables: Tables
  readonly #byName: ReadonlyMap<string, Move>

  /**
   * Makes a Puzzle from its definition. Throws an Error naming the problem
   * if the definition is not one the engine can work with.
   */
  constructor(definition: Definition) {
    const def = deepFreeze(structuredClone(definition))
    check(def)
    this.id = def.id
    this.definition = def

    const faceIndex = new Map(def.faces.map((f, i) => [f.name, i]))
    const faceOf = def.stickers.map((st) => faceIndex.get(st.face) as number)
    const firstOn = def.faces.map((_, f) => faceOf.indexOf(f))
    const colorIndex = new Map(def.colors.map((c, i) => [c.name, i]))
    const solved = faceOf.map((f) => colorIndex.get(def.faces[f]?.color ?? '') as number)

    const moves: Move[] = []
    const inverse: number[] = []
    const relabeled = new Map<number, readonly number[]>()
    const tables: Tables = { puzzle: this, definition: def, faceOf, firstOn, moves, inverse, relabeled }
    def.moves.forEach((_, i) => moves.push(new Move(tables, i)))
    this.#byName = new Map(moves.map((m) => [m.name, m]))
    def.moves.forEach((m) => inverse.push(moves.indexOf(this.#byName.get(m.inverse) as Move)))

    const byPerm = new Map(moves.map((m, i) => [m.perm.join(','), i]))
    moves.forEach((r, ri) => {
      if (!r.isRotation) return
      const undo = (moves[inverse[ri] as number] as Move).perm
      relabeled.set(
        ri,
        moves.map((m) => {
          // Undo r, make m, then make r again.
          const want = undo.map((_, s) => r.perm[m.perm[undo[s] as number] as number] as number)
          const relabel = byPerm.get(want.join(','))
          if (relabel === undefined) {
            throw new Error(`engine: no Move does what "${m.name}" does once the Puzzle is rotated by "${r.name}"`)
          }
          return relabel
        }),
      )
    })
    this.#tables = tables
    this.moves = Object.freeze([...moves])
    this.solved = new State(tables, solved)
  }

  /** Parses one Move token, such as R' on the 3×3. Throws a ParseError. */
  parseMove(token: string): Move {
    const move = this.#byName.get(token)
    if (move === undefined) throw new ParseError(token, 0)
    return move
  }

  /**
   * Parses a whitespace-separated sequence of the Puzzle's Move names. An
   * empty or all-whitespace string is an empty sequence. A token that is not
   * one of the names throws a ParseError for the first one.
   */
  parseMoves(notation: string): Move[] {
    const moves: Move[] = []
    for (const match of notation.matchAll(TOKEN)) {
      const move = this.#byName.get(match[0])
      // Everything before an invalid token is ASCII, since Move names and
      // separators are, so the UTF-16 index is also the character offset.
      if (move === undefined) throw new ParseError(match[0], match.index)
      moves.push(move)
    }
    return moves
  }

  /**
   * The State in which each Sticker s has color colors[s], an index into the
   * definition's colors. Throws unless there is one known color per Sticker.
   */
  stateOf(colors: readonly number[]): State {
    const { definition } = this.#tables
    if (colors.length !== definition.stickers.length) {
      throw new RangeError(`engine: ${colors.length} colors for ${definition.stickers.length} Stickers`)
    }
    colors.forEach((c, s) => {
      if (definition.colors[c] === undefined) throw new RangeError(`engine: Sticker ${s} has unknown color ${c}`)
    })
    return new State(this.#tables, [...colors])
  }

  /**
   * Parses a state in the format State.toString prints. It checks the
   * format, not whether Moves can reach the state. Throws an Error.
   */
  parseState(text: string): State {
    const { definition, faceOf } = this.#tables
    const groups = text.split(' ')
    if (groups.length !== definition.faces.length) {
      throw new Error(`engine: state "${text}": want ${definition.faces.length} space-separated faces`)
    }
    const colors: number[] = []
    groups.forEach((group, f) => {
      const want = faceOf.filter((face) => face === f).length
      if (group.length !== want) {
        throw new Error(
          `engine: state "${text}": face ${definition.faces[f]?.name} has ${group.length} Stickers, want ${want}`,
        )
      }
      for (const letter of group) {
        const color = definition.colors.findIndex((c) => c.letter === letter)
        if (color < 0) throw new Error(`engine: state "${text}": "${letter}" is not a color letter`)
        colors.push(color)
      }
    })
    return new State(this.#tables, colors)
  }
}

function deepFreeze<T>(value: T): T {
  if (typeof value === 'object' && value !== null) {
    for (const child of Object.values(value)) deepFreeze(child)
    Object.freeze(value)
  }
  return value
}
