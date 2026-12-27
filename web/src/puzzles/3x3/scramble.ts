// The 3×3's Scramble rules (ADR 0005): the random Turns that start a Session
// of it, generated in the browser.
import { cubeScrambleRules } from '../../cube/scramble.ts'
import { PUZZLE } from './puzzle.ts'

/**
 * A new Scramble: 25 random outer-Layer Turns. The same face never turns
 * twice in a row, and no three Turns in a row share an axis (no `R L R`), so
 * no Turn cancels or merges with another. random returns numbers in [0, 1),
 * like Math.random; tests pass a seeded one.
 */
export const generateScramble = cubeScrambleRules({
  puzzle: PUZZLE,
  // The outer Layers, by the axis they turn about. Opposite faces share an axis.
  axes: [
    ['R', 'L'],
    ['U', 'D'],
    ['F', 'B'],
  ],
  length: 25,
})
