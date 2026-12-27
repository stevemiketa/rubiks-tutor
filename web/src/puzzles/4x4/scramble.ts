// The 4×4's Scramble rules (ADR 0005): the random Turns that start a Session
// of it, generated in the browser.
import { cubeScrambleRules } from '../../cube/scramble.ts'
import { PUZZLE } from './puzzle.ts'

/**
 * A new Scramble: 40 random Turns of R L U D F B Rw Uw and Fw. The same
 * Layer never turns twice in a row, and no three Turns in a row share an
 * axis, so no Turn cancels or merges with another. random returns numbers in
 * [0, 1), like Math.random; tests pass a seeded one.
 */
export const generateScramble = cubeScrambleRules({
  puzzle: PUZZLE,
  // The Layers a Scramble turns, by the axis they turn about: the face
  // Turns, and a Wide Turn two slabs deep on each axis, which moves the
  // Center blocks and splits the Edge pairs as no face Turn does. These are
  // the Moves internal/puzzles/cube4x4 lets a shared Snapshot's Scramble
  // hold.
  axes: [
    ['R', 'L', 'Rw'],
    ['U', 'D', 'Uw'],
    ['F', 'B', 'Fw'],
  ],
  length: 40,
})
