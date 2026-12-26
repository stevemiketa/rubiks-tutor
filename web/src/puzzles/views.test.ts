import { describe, expect, it } from 'vitest'
import { PUZZLE_IDS, puzzleOf } from './registry.ts'
import { viewOf } from './views.ts'

describe('the Puzzle views', () => {
  // The scene refuses a State of any Puzzle but its Look's, so a view must
  // draw the very Puzzle the session holds.
  it.each(PUZZLE_IDS)('draw the %s as the Puzzle the registry gives it', (id) => {
    expect(viewOf(id).look.puzzle).toBe(puzzleOf(id).puzzle)
  })

  it.each(PUZZLE_IDS)('give the %s a notation sheet', (id) => {
    expect(viewOf(id).Notation).toBeTypeOf('function')
  })
})
