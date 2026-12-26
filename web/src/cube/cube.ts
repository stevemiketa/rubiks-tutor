// The Cube: its 54 Stickers as currently seen, as a State of the 3×3 on the
// shared engine (ADR 0005). Matches internal/cube.
import type { State } from '../engine/index.ts'
import { PUZZLE, toEngine } from './engine.ts'
import { COLORS, cornerMovePerm, permute, type Color, type Sticker } from './geometry.ts'
import type { Move } from './notation.ts'
import { locate, pieceAt, type Location } from './pieces.ts'

/**
 * The color of each of the 54 Stickers as currently seen, indexed by Sticker.
 * Immutable: apply returns a new Cube. Compare two Cubes by toString().
 */
export class Cube {
  readonly #state: State

  private constructor(state: State) {
    this.#state = state
  }

  /** A solved Cube in the standard orientation. */
  static solved(): Cube {
    return new Cube(PUZZLE.solved)
  }

  /**
   * Parses a state in the format toString prints. Checks the format, not
   * whether the state can be reached by Moves. Throws an Error.
   */
  static parse(state: string): Cube {
    return new Cube(PUZZLE.parseState(state))
  }

  /** The Cube as a State of the 3×3 on the shared engine, which the scene draws. */
  get state(): State {
    return this.#state
  }

  /** The color of a Sticker. */
  at(sticker: Sticker): Color {
    const color = COLORS[this.#state.colors[sticker] ?? -1]
    if (color === undefined) throw new RangeError(`no Sticker ${sticker}`)
    return color
  }

  /** The Cube after the Moves, in order. */
  apply(moves: readonly Move[]): Cube {
    return new Cube(this.#state.apply(moves.map(toEngine)))
  }

  /**
   * The Cube after the Moves, in order, applied with corner-only (2x2 Pocket
   * Cube) semantics: each Move permutes only the 24 corner Stickers and leaves
   * the 30 Phantom Stickers (edges and centers) frozen. A Move's corner
   * permutation is exactly its 3x3 permutation, so the 2x2 shares the 3x3
   * engine (ADR 0005). Only the face Turns R L U D F B and their primes and
   * doubles make sense for a 2x2.
   */
  applyPocket(moves: readonly Move[]): Cube {
    let colors = this.#state.colors
    for (const move of moves) colors = permute(colors, cornerMovePerm(move))
    return new Cube(PUZZLE.stateOf(colors))
  }

  /** Whether every face is a single color, in any orientation. */
  isSolved(): boolean {
    return this.#state.isSolved()
  }

  /**
   * The name of the Piece currently in a Slot, such as "white-green edge" in
   * "UF" of a solved Cube. Throws for an unknown Slot, or if the Slot's
   * Stickers don't form a real Piece, which only happens for a state no Moves
   * can reach.
   */
  pieceAt(slot: string): string {
    return pieceAt((s) => this.at(s), slot)
  }

  /**
   * Finds a Piece by name, such as "white-green-red corner". Names must be
   * exactly as PIECE_NAMES lists them. Throws for an unknown name.
   */
  locate(piece: string): Location {
    return locate((s) => this.at(s), piece)
  }

  /**
   * The state as six space-separated groups of nine color letters, one per
   * face in index order.
   */
  toString(): string {
    return this.#state.toString()
  }
}
