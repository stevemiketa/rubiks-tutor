import * as THREE from 'three'
import { describe, expect, it } from 'vitest'
import type { Look } from '../scene/look.ts'
import { PuzzleModel } from '../scene/puzzleModel.ts'
import { PUZZLE_IDS, puzzleOf } from './registry.ts'
import { viewOf } from './views.ts'

// How far a Look's Pieces reach from the Puzzle's center along any axis, as
// the scene draws the solved Puzzle: the furthest any Piece's body goes.
function reach(look: Look): number {
  const m = new PuzzleModel(look, '#11131a', 'dark')
  m.show(look.puzzle.solved)
  m.updateMatrixWorld(true)
  const ends = look.puzzle.definition.pieces.flatMap((piece) => {
    const place = m.getObjectByName(piece.name)
    const body = place?.children.find((c) => c instanceof THREE.Mesh && PuzzleModel.stickerOf(c) === undefined)
    if (body === undefined) throw new Error(`no body for ${piece.name}`)
    const box = new THREE.Box3().setFromObject(body)
    return [...box.max.toArray(), ...box.min.toArray().map((n) => -n)]
  })
  return Math.max(...ends)
}

describe('the Puzzle views', () => {
  // The scene refuses a State of any Puzzle but its Look's, so a view must
  // draw the very Puzzle the session holds.
  it.each(PUZZLE_IDS)('draw the %s as the Puzzle the registry gives it', (id) => {
    expect(viewOf(id).look.puzzle).toBe(puzzleOf(id).puzzle)
  })

  it.each(PUZZLE_IDS)('give the %s a notation sheet', (id) => {
    expect(viewOf(id).Notation).toBeTypeOf('function')
  })

  // The camera never moves, so a Puzzle drawn smaller or bigger than the
  // others would look further away or nearer.
  it.each(PUZZLE_IDS)('draw the %s the same size as the 3×3, seen from the fixed camera', (id) => {
    const cube3x3 = reach(viewOf('3x3').look)
    expect(Math.abs(reach(viewOf(id).look) - cube3x3)).toBeLessThan(cube3x3 * 0.01)
  })
})
