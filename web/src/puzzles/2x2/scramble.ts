// The 2×2's Scramble rules (ADR 0005): the random Turns that start a Session
// of it, generated in the browser.
import { cubeScrambleRules } from '../../cube/scramble.ts'
import { PUZZLE } from './puzzle.ts'

/**
 * A new Scramble: 11 random Turns of the right, top and front Layers. The
 * same Layer never turns twice in a row, so no Turn cancels or merges with
 * the one before it. random returns numbers in [0, 1), like Math.random;
 * tests pass a seeded one.
 */
export const generateScramble = cubeScrambleRules({
  puzzle: PUZZLE,
  // The Layers a Scramble turns, one on each axis. A 2×2 has no middle
  // Layer, so turning a Layer and the one opposite it differ only by a
  // Puzzle rotation, and these three reach every position, as the 2×2
  // Scrambles of competitions do.
  axes: [['R'], ['U'], ['F']],
  // 11, the most any position of the 2×2 needs, counting a half Turn as one.
  length: 11,
})
