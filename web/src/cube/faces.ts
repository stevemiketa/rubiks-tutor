// What every Cube calls its faces for people (ADR 0006), as its web module
// names its Stickers. Shared components live outside puzzles/, so this names
// no Puzzle.

/** Each face's name for people, by the name a Cube's definition gives it, such as 'front' for F. */
export const FACE_NAMES: Readonly<Record<string, string>> = {
  U: 'top',
  R: 'right',
  F: 'front',
  D: 'bottom',
  L: 'left',
  B: 'back',
}
