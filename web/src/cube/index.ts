// The cube model: the Cube as its 54 Stickers as currently seen. It is a thin
// layer over the shared Puzzle engine in web/src/engine and the 3×3's module
// in web/src/puzzles/3x3 (ADR 0005): Moves are applied, inverted, relabeled,
// parsed and printed there, and the Stickers, Slots, Piece names and what
// each Move turns come from the 3×3's definition. It matches the Go model in
// internal/cube, and both run the shared test cases in testdata/puzzles/3x3
// and testdata/cube (ADR 0002). See internal/cube/doc.go for the Sticker
// layout.
export {
  LETTERS,
  ParseError,
  formatMove,
  formatMoves,
  inverse,
  invert,
  isRotation,
  parseMove,
  parseMoves,
  type Amount,
  type Letter,
  type Move,
} from './notation.ts'
export {
  COLORS,
  FACES,
  SOLVED_COLORS,
  faceNormal,
  isCornerSticker,
  moveAxis,
  relabel,
  stickerAt,
  stickerCol,
  stickerFace,
  stickerName,
  stickerRow,
  type Color,
  type Face,
  type Sticker,
  type Vec,
} from './geometry.ts'
export { PIECE_NAMES, SLOTS, type Location, type Slot } from './pieces.ts'
export {
  DEFAULT_PUZZLE,
  isLiveSticker,
  isPuzzle,
  puzzleFromWireType,
  puzzleWireType,
  type Puzzle,
  type PuzzleWireType,
} from './puzzle.ts'
export { Cube } from './cube.ts'
export { toEngine } from './engine.ts'
