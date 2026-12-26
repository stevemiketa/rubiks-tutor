// A Puzzle's definition: the JSON that go generate writes from the Puzzle's
// Go module (internal/puzzles/gendefs), and that the Puzzle's web module
// imports (ADR 0005). These types mirror internal/engine/definition.go, with
// the two fields DefinitionJSON adds to each Move: its inverse and its
// reordering of the Stickers. Lists refer to Stickers and Pieces by index,
// and to everything else by name.

/** A point or direction in the Puzzle's space, as three numbers, with the Puzzle's center at the origin. */
export type Vec = readonly number[]

/** A Sticker color. */
export interface Color {
  /** Such as "white". */
  readonly name: string
  /** The one character that stands for it in a printed state, such as "W". */
  readonly letter: string
}

/** A side of the Puzzle by position, not color: whichever side is there now. */
export interface Face {
  /** Such as "U". */
  readonly name: string
  /** The unit vector pointing out of it. */
  readonly normal: Vec
  /** The name of its color on the solved Puzzle. */
  readonly color: string
}

/** One colored surface of a Piece, in its place on the solved Puzzle. */
export interface Sticker {
  /** The name of the face it is on. */
  readonly face: string
  /** Its center. */
  readonly position: Vec
  /** The unit vector it faces along. */
  readonly normal: Vec
}

/** One of the parts the Puzzle is made of, in its place on the solved Puzzle. */
export interface Piece {
  /** Such as "white-green-red corner". */
  readonly name: string
  /** Its center. */
  readonly position: Vec
  /** The index of each of its Stickers. */
  readonly stickers: readonly number[]
}

/** A set of Pieces that turn together about an axis, relative to the rest of the Puzzle. */
export interface Layer {
  /** Such as "R". */
  readonly name: string
  /** The unit vector it turns about. */
  readonly axis: Vec
  /** The angles a Turn of it may take, in degrees clockwise as seen from the tip of axis. */
  readonly angles: readonly number[]
  /** The index of each Piece in it. */
  readonly pieces: readonly number[]
}

/** An axis the whole Puzzle can be rotated about. */
export interface Rotation {
  /** Such as "x". */
  readonly name: string
  /** The unit vector it rotates about. */
  readonly axis: Vec
  /** The angles it may take, in degrees clockwise as seen from the tip of axis. */
  readonly angles: readonly number[]
}

/** One Move: a Turn of a Layer, or a Puzzle rotation, by one of its angles. Exactly one of layer and rotation is set. */
export interface MoveDef {
  /** The Move in notation, such as "R'". */
  readonly name: string
  /** The name of the Layer it turns. */
  readonly layer?: string
  /** The name of the Puzzle rotation it makes. */
  readonly rotation?: string
  /** One of the Layer's or rotation's angles. */
  readonly angle: number
  /** The name of the Move that undoes it. */
  readonly inverse: string
  /** How it reorders the Stickers: the Sticker at index i moves to index perm[i]. */
  readonly perm: readonly number[]
}

/** Everything the engine knows about one Puzzle. */
export interface Definition {
  /** The Puzzle's id, the same in code, a solve request's type, routes and saved Sessions. */
  readonly id: string
  /** The Sticker colors. */
  readonly colors: readonly Color[]
  /** The faces, in the order a printed state lists them. */
  readonly faces: readonly Face[]
  /** Every Sticker, grouped by face in faces order. */
  readonly stickers: readonly Sticker[]
  /** Every Piece, each in its place on the solved Puzzle. */
  readonly pieces: readonly Piece[]
  /** What a Turn can turn. */
  readonly layers: readonly Layer[]
  /** The axes the whole Puzzle can be rotated about. */
  readonly rotations: readonly Rotation[]
  /** The Moves, in the order Puzzle.moves lists them. */
  readonly moves: readonly MoveDef[]
}
