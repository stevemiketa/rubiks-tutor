import { describe, expect, it } from 'vitest'
import { formatMoves } from '../engine/index.ts'
import { puzzleOf } from '../puzzles/registry.ts'
import { Session } from './index.ts'

const CUBE_3X3 = puzzleOf('3x3').puzzle
const CUBE_2X2 = puzzleOf('2x2').puzzle
const parseMoves = (notation: string) => CUBE_3X3.parseMoves(notation)
const parseMoves2x2 = (notation: string) => CUBE_2X2.parseMoves(notation)

function play(session: Session, notation: string): Session {
  return parseMoves(notation).reduce((s, move) => s.move(move), session)
}

function play2x2(session: Session, notation: string): Session {
  return parseMoves2x2(notation).reduce((s, move) => s.move(move), session)
}

describe('Session', () => {
  it('starts with a solved Cube and an empty Move history', () => {
    const session = Session.start()
    expect(session.history).toEqual([])
    expect(session.isSolved()).toBe(true)
    expect(session.state.toString()).toBe('WWWWWWWWW RRRRRRRRR GGGGGGGGG YYYYYYYYY OOOOOOOOO BBBBBBBBB')
  })

  it('adds every Move to the Move history in order', () => {
    const session = play(Session.start(), "R U' M2 x")
    expect(formatMoves(session.history)).toBe("R U' M2 x")
  })

  it('shows the Cube the Move history produces', () => {
    const session = play(Session.start(), 'R')
    // R takes the front's right column to the top, from a solved Cube.
    expect(session.state.toString()).toBe('WWGWWGWWG RRRRRRRRR GGYGGYGGY YYBYYBYYB OOOOOOOOO WBBWBBWBB')
    expect(session.isSolved()).toBe(false)
  })

  it('is solved again once the Moves undo each other', () => {
    expect(play(Session.start(), "M' E E' M").isSolved()).toBe(true)
  })

  it('counts a Cube rotation of a solved Cube as solved', () => {
    expect(play(Session.start(), 'y x2').isSolved()).toBe(true)
  })

  it('leaves the Session it was made from unchanged', () => {
    const start = Session.start()
    play(start, 'R U')
    expect(start.history).toEqual([])
    expect(start.isSolved()).toBe(true)
  })

  it('starts from a Scramble, applied before the Move history', () => {
    const session = Session.start(parseMoves('R'))
    expect(formatMoves(session.scramble)).toBe('R')
    expect(session.history).toEqual([])
    expect(play(session, "R'").isSolved()).toBe(true)
  })
})

describe('Session puzzle', () => {
  it('is a 3x3 by default', () => {
    expect(Session.start().puzzle).toBe('3x3')
    expect(Session.start(parseMoves('R U')).puzzle).toBe('3x3')
  })

  it('tracks the 2x2 when started as one', () => {
    expect(Session.start(parseMoves2x2('R U'), '2x2').puzzle).toBe('2x2')
  })

  // A Snapshot's type is the Puzzle's id, the same as the Session's puzzle.
  it('opens a Snapshot as the Puzzle its type names, and shares it under the same type', () => {
    const session = Session.fromSnapshot({ scramble: 'R U', moves: 'F', type: '2x2' })
    expect(session.puzzle).toBe('2x2')
    expect(session.toSnapshot().type).toBe('2x2')
    expect(Session.start([], '3x3').toSnapshot().type).toBe('3x3')
  })

  it('opens a Snapshot with no type as the 3x3, as every share link from before 2x2 support has', () => {
    expect(Session.fromSnapshot({ scramble: 'R U', moves: 'F' }).puzzle).toBe('3x3')
  })

  it('carries the puzzle through undo and redo', () => {
    const session = play2x2(Session.start(parseMoves2x2('R'), '2x2'), 'U').undo()
    expect(session.puzzle).toBe('2x2')
    expect(session.redo().puzzle).toBe('2x2')
  })
})

describe('Session on the 2x2', () => {
  it('starts with a solved 2x2: four Stickers a face', () => {
    const session = Session.start([], '2x2')
    expect(session.isSolved()).toBe(true)
    expect(session.state.toString()).toBe('WWWW RRRR GGGG YYYY OOOO BBBB')
  })

  // U turns the top Layer one way and D' the bottom one the same way, and a
  // 2x2 has no middle Layer between them, so together they turn the whole
  // Cube as y does: every face is still one color.
  it("is solved after U D' on a solved 2x2", () => {
    const session = play2x2(Session.start([], '2x2'), "U D'")
    expect(session.state.toString()).toBe('WWWW BBBB RRRR YYYY GGGG OOOO')
    expect(session.isSolved()).toBe(true)
  })

  it('turns the Layer a Move names: R takes the front’s right column to the top', () => {
    const session = play2x2(Session.start([], '2x2'), 'R')
    expect(session.state.toString()).toBe('WGWG RRRR GYGY YBYB OOOO WBWB')
    expect(session.isSolved()).toBe(false)
  })

  it('is solved again once its Scramble is undone', () => {
    const session = Session.start(parseMoves2x2("R U F' L D"), '2x2')
    expect(session.isSolved()).toBe(false)
    expect(play2x2(session, "D' L' F U' R'").isSolved()).toBe(true)
  })

  it('undoes and redoes the 2x2’s Moves', () => {
    const session = play2x2(Session.start([], '2x2'), 'R U')
    expect(session.undo().undo().isSolved()).toBe(true)
    expect(session.undo().redo().state.toString()).toBe(session.state.toString())
  })

  it('refuses a Move of another Puzzle', () => {
    expect(() => Session.start([], '2x2').move(parseMoves('R')[0]!)).toThrow(RangeError)
  })
})

const SOLVED = 'WWWWWWWWW RRRRRRRRR GGGGGGGGG YYYYYYYYY OOOOOOOOO BBBBBBBBB'
// y turns the whole Cube as U does: the front goes to the left, so the
// right face's red comes to the front and the back's blue to the right.
const AFTER_Y = 'WWWWWWWWW BBBBBBBBB RRRRRRRRR YYYYYYYYY GGGGGGGGG OOOOOOOOO'

describe('Session undo and redo', () => {
  it('undoes the last Move, taking it off the Move history', () => {
    const session = play(Session.start(), "R U'").undo()
    expect(formatMoves(session.history)).toBe('R')
    // R takes the front's right column to the top, from a solved Cube.
    expect(session.state.toString()).toBe('WWGWWGWWG RRRRRRRRR GGYGGYGGY YYBYYBYYB OOOOOOOOO WBBWBBWBB')
  })

  it('undoes every Move back to the Scramble, and no further', () => {
    const scrambled = Session.start(parseMoves('R'))
    const session = play(scrambled, "U x'").undo().undo().undo()
    expect(session.history).toEqual([])
    expect(session.state.toString()).toBe('WWGWWGWWG RRRRRRRRR GGYGGYGGY YYBYYBYYB OOOOOOOOO WBBWBBWBB')
    expect(session.canUndo).toBe(false)
  })

  it('redoes undone Moves in the order they were made', () => {
    const session = play(Session.start(), "R U' y").undo().undo().undo().redo().redo()
    expect(formatMoves(session.history)).toBe("R U'")
    expect(formatMoves(session.redo().history)).toBe("R U' y")
  })

  it('undoes and redoes Cube rotations like any other Move', () => {
    const rotated = play(Session.start(), 'y')
    expect(rotated.state.toString()).toBe(AFTER_Y)
    expect(rotated.undo().state.toString()).toBe(SOLVED)
    expect(rotated.undo().redo().state.toString()).toBe(AFTER_Y)
  })

  it('clears the redo stack when a new Move is made', () => {
    const session = play(play(Session.start(), 'R U').undo(), 'F')
    expect(session.canRedo).toBe(false)
    expect(formatMoves(session.redo().history)).toBe('R F')
  })

  it('says whether there is anything to undo or redo', () => {
    const start = Session.start(parseMoves('R'))
    expect([start.canUndo, start.canRedo]).toEqual([false, false])
    const moved = play(start, 'U')
    expect([moved.canUndo, moved.canRedo]).toEqual([true, false])
    expect([moved.undo().canUndo, moved.undo().canRedo]).toEqual([false, true])
  })

  it('does nothing when there is nothing to undo or redo', () => {
    const start = Session.start()
    expect(start.undo()).toBe(start)
    expect(start.redo()).toBe(start)
  })

  it('keeps the undone Moves as plain data, the most recently undone last', () => {
    const session = play(Session.start(), "R U' M2").undo().undo()
    expect(formatMoves(session.undone)).toBe("M2 U'")
  })

  it('leaves the Session it was made from unchanged', () => {
    const moved = play(Session.start(), 'R')
    moved.undo()
    expect(formatMoves(moved.history)).toBe('R')
    expect(moved.undone).toEqual([])
  })
})
