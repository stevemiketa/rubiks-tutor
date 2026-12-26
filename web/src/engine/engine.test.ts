// The engine's own checks of a definition. A definition reaches the web as
// JSON, so the engine checks everything it relies on before making a Puzzle,
// rather than misbehaving later. Each broken definition here is the 3×3's
// with one thing changed. web/src/puzzles/sharedCases.test.ts covers how a
// good definition behaves.
import { describe, expect, it } from 'vitest'
import definition from '../puzzles/3x3/definition.json'
import { Puzzle } from './index.ts'

type Draft = typeof definition

// broken returns the 3×3's definition with one change made to a copy.
function broken(change: (def: Draft) => void): Draft {
  const def = structuredClone(definition)
  change(def)
  return def
}

// move returns the Move of the draft with this name.
function move(def: Draft, name: string): Draft['moves'][number] {
  const m = def.moves.find((m) => m.name === name)
  if (m === undefined) throw new Error(`no Move ${name}`)
  return m
}

describe('Puzzle', () => {
  it('accepts the 3×3', () => {
    expect(new Puzzle(definition).id).toBe('3x3')
  })

  it.each<[string, (def: Draft) => void, RegExp]>([
    [
      'a definition with no id',
      (def) => {
        def.id = ''
      },
      /no id/,
    ],
    [
      'a color letter of more than one character',
      (def) => {
        def.colors[0] = { name: 'white', letter: 'Wh' }
      },
      /color letter "Wh" is not one character/,
    ],
    [
      'a repeated color name',
      (def) => {
        def.colors[1] = { name: 'white', letter: 'Y' }
      },
      /color name "white" is empty or repeated/,
    ],
    [
      'a face of an unknown color',
      (def) => {
        def.faces[0] = { name: 'U', normal: [0, 1, 0], color: 'pink' }
      },
      /face "U" is unknown color "pink"/,
    ],
    [
      'a face whose normal is not a unit vector',
      (def) => {
        def.faces[0] = { name: 'U', normal: [0, 2, 0], color: 'white' }
      },
      /face "U"'s normal 0,2,0 is not a unit vector/,
    ],
    [
      'a Sticker on an unknown face',
      (def) => {
        def.stickers[0] = { face: 'Q', position: [-1, 1.5, -1], normal: [0, 1, 0] }
      },
      /Sticker 0 is on unknown face "Q"/,
    ],
    [
      'Stickers out of face order',
      (def) => {
        def.stickers[0] = { face: 'R', position: [-1, 1.5, -1], normal: [0, 1, 0] }
      },
      /Sticker 1 on face "U" is out of face order/,
    ],
    [
      'a face with no Stickers',
      (def) => {
        def.stickers = def.stickers.map((st) => (st.face === 'B' ? { ...st, face: 'L' } : st))
      },
      /face "B" has no Stickers/,
    ],
    [
      'a Sticker whose position is not three numbers',
      (def) => {
        def.stickers[0] = { face: 'U', position: [-1, 1.5], normal: [0, 1, 0] }
      },
      /Sticker 0's position -1,1.5 is not three numbers/,
    ],
    [
      'a Sticker in no Piece',
      (def) => {
        def.pieces[6]?.stickers.pop()
      },
      /Sticker 19 is in no Piece/,
    ],
    [
      'a Sticker in two Pieces',
      (def) => {
        def.pieces[0]?.stickers.push(5)
      },
      /Sticker 5 is in Pieces "white center" and "white-red edge"/,
    ],
    [
      'a Piece with an unknown Sticker',
      (def) => {
        def.pieces[0]?.stickers.push(54)
      },
      /Piece "white center" has unknown Sticker 54/,
    ],
    [
      'a Layer with an unknown Piece',
      (def) => {
        def.layers[0]?.pieces.push(26)
      },
      /Layer "R" has unknown or repeated Piece 26/,
    ],
    [
      'a Puzzle rotation whose axis is not a unit vector',
      (def) => {
        def.rotations[0] = { name: 'x', axis: [1, 1, 0], angles: [90, -90, 180] }
      },
      /Puzzle rotation "x"'s axis 1,1,0 is not a unit vector/,
    ],
    [
      'a Move that sends two Stickers to the same place',
      (def) => {
        move(def, 'R').perm[0] = 1
      },
      /Move "R".*not a reordering/,
    ],
    [
      'a Move that reorders too few Stickers',
      (def) => {
        move(def, 'U').perm.pop()
      },
      /Move "U".*not a reordering/,
    ],
    [
      'a Move whose inverse is unknown',
      (def) => {
        move(def, 'F').inverse = 'F3'
      },
      /Move "F"'s inverse "F3"/,
    ],
    [
      'a Move whose inverse does not undo it',
      (def) => {
        move(def, 'F').inverse = 'F2'
      },
      /"F2" does not undo "F"/,
    ],
    [
      'two Moves that reorder the Stickers alike',
      (def) => {
        move(def, 'M2').perm = [...move(def, 'R2').perm]
      },
      /"R2" and "M2" reorder the Stickers alike/,
    ],
    [
      'a Turn that moves a Sticker outside its Layer',
      (def) => {
        def.layers[0]?.pieces.pop()
      },
      /Move "R" moves Sticker \d+, which is not in Layer "R"/,
    ],
    [
      'a Move that has nothing to relabel to once the Puzzle is rotated',
      (def) => {
        def.layers = def.layers.filter((l) => l.name !== 'M')
        def.moves = def.moves.filter((m) => m.layer !== 'M')
      },
      /no Move does what "S" does once the Puzzle is rotated by "y"/,
    ],
    [
      'a Move name with a space in it',
      (def) => {
        move(def, 'R').name = 'R R'
      },
      /Move name "R R" is not printable ASCII without spaces/,
    ],
    [
      'a repeated Move name',
      (def) => {
        move(def, 'R2').name = 'R'
      },
      /Move name "R" .*repeated/,
    ],
    [
      'a Move that names both a Layer and a Puzzle rotation',
      (def) => {
        ;(move(def, 'x') as { layer?: string }).layer = 'R'
      },
      /Move "x" names both Layer "R" and Puzzle rotation "x"/,
    ],
    [
      'a Move that turns an unknown Layer',
      (def) => {
        ;(move(def, 'R') as { layer?: string }).layer = 'Q'
      },
      /Move "R" turns unknown Layer "Q"/,
    ],
    [
      'a Move by an angle its Layer does not allow',
      (def) => {
        move(def, 'R2').angle = 270
      },
      /Move "R2" turns "R" by 270°, which it does not allow/,
    ],
    [
      'a Layer angle that no Move turns',
      (def) => {
        def.layers[0]?.angles.push(45)
      },
      /no Move turns Layer "R" by 45°/,
    ],
  ])('rejects %s', (_, change, error) => {
    expect(() => new Puzzle(broken(change))).toThrow(error)
  })
})

describe('Puzzle.stateOf', () => {
  const puzzle = new Puzzle(definition)

  it('gives the State with each Sticker the color at its index', () => {
    // Colors are W Y G B R O, so this is a 3×3 whose U and D faces have
    // swapped colors, and the rest solved.
    const colors = [...Array(9).fill(1), ...Array(9).fill(4), ...Array(9).fill(2)]
    colors.push(...Array(9).fill(0), ...Array(9).fill(5), ...Array(9).fill(3))
    const state = puzzle.stateOf(colors)
    expect(state.toString()).toBe('YYYYYYYYY RRRRRRRRR GGGGGGGGG WWWWWWWWW OOOOOOOOO BBBBBBBBB')
    expect(state.colors).toEqual(colors)
  })

  it('rejects the wrong number of colors, or an unknown color', () => {
    expect(() => puzzle.stateOf(Array(53).fill(0))).toThrow(/53 colors for 54 Stickers/)
    expect(() => puzzle.stateOf([6, ...Array(53).fill(0)])).toThrow(/Sticker 0 has unknown color 6/)
  })
})
