// The 3×3's Slots and Piece names, which only its modules have, not the
// engines: the shared cases in testdata/puzzles/3x3/module (ADR 0002), which
// internal/puzzles/cube3x3 runs too. They check the definition this module
// imports, and where its Moves take each Piece. A file of another kind, or a
// field this suite doesn't know, fails the run rather than being skipped.
import { describe, expect, it } from 'vitest'
import type { State } from '../../engine/index.ts'
import { PUZZLE } from './index.ts'

const files = import.meta.glob<unknown>('../../../../testdata/puzzles/3x3/module/*.json', {
  eager: true,
  import: 'default',
})

const { definition } = PUZZLE

type Json = Record<string, unknown>

function object(value: unknown): Json {
  expect(typeof value === 'object' && value !== null && !Array.isArray(value)).toBe(true)
  return value as Json
}

// fields checks that a value has only known fields, and has the required
// ones, so a misspelled expectation can't be silently ignored.
function fields(value: unknown, required: string[], optional: string[] = []): Json {
  const json = object(value)
  for (const key of Object.keys(json)) {
    expect([...required, ...optional], `unknown field "${key}"`).toContain(key)
  }
  for (const key of required) {
    expect(json, `missing field "${key}"`).toHaveProperty(key)
  }
  return json
}

function str(json: Json, key: string): string {
  const value = json[key] ?? ''
  expect(typeof value, `field "${key}"`).toBe('string')
  return value as string
}

// state parses a case's state, or returns the solved 3×3 for "".
function state(text: string): State {
  if (text === '') return PUZZLE.solved
  const parsed = PUZZLE.parseState(text)
  expect(parsed.toString()).toBe(text)
  return parsed
}

// A Sticker's name, its face and its place on the face, as the case files
// write it, such as "U8": Sticker s is face*9 + row*3 + col.
const stickerName = (s: number): string => `${definition.stickers[s]?.face ?? '?'}${s % 9}`
const stickerNames = (stickers: readonly number[]): string => stickers.map(stickerName).join(' ')

// Each Slot, where one of the definition's Pieces is on the solved 3×3,
// named by the faces its Stickers are on.
const SLOTS = definition.pieces.map((piece) => ({
  name: piece.stickers.map((s) => definition.stickers[s]?.face ?? '?').join(''),
  stickers: piece.stickers,
  position: piece.position,
}))

// The colors of a State's Stickers, by their index in the definition.
const colorsAt = (st: State, stickers: readonly number[]): number[] => stickers.map((s) => st.colors[s] ?? -1)
const sameColors = (a: readonly number[], b: readonly number[]): boolean =>
  a.length === b.length && a.every((c) => b.includes(c))

// Each Piece's colors on the solved 3×3, in the definition's color order:
// the order its name lists them.
const PIECES = definition.pieces.map((piece) => ({
  name: piece.name,
  colors: colorsAt(PUZZLE.solved, piece.stickers).sort((a, b) => a - b),
}))

/** The name of the Piece in a Slot. */
function pieceAt(st: State, slotName: string): string | undefined {
  const slot = SLOTS.find((s) => s.name === slotName)
  expect(slot, `a Slot ${slotName}`).toBeDefined()
  const colors = colorsAt(st, slot?.stickers ?? [])
  return PIECES.find((piece) => sameColors(piece.colors, colors))?.name
}

/**
 * Finds the Piece with this exact name: the Slot it is in, and the Sticker
 * each of its colors is on, in the order its name lists them. Throws for a
 * name that isn't a Piece's.
 */
function locate(st: State, name: string): { slot: string; stickers: number[] } {
  const piece = PIECES.find((p) => p.name === name)
  if (piece === undefined) throw new RangeError(`no Piece is named "${name}"`)
  const slot = SLOTS.find((s) => sameColors(piece.colors, colorsAt(st, s.stickers)))
  if (slot === undefined) throw new Error(`the ${name} is not on this 3×3`)
  return { slot: slot.name, stickers: piece.colors.map((c) => slot.stickers.find((s) => st.colors[s] === c) ?? -1) }
}

// slotOf names the Slot that holds the given Stickers, such as "UFR" for
// "R0 U8 F2".
function slotOf(stickers: string): string {
  const names = stickers.split(' ')
  const slot = SLOTS.find((s) => s.stickers.length === names.length && s.stickers.every((st) => names.includes(stickerName(st))))
  expect(slot, `a Slot with Stickers ${stickers}`).toBeDefined()
  return slot?.name ?? ''
}

function pieceCases(file: Json): void {
  it('lists every Slot', () => {
    const want = (file.slots as unknown[]).map((s) => fields(s, ['slot', 'stickers', 'position']))
    expect(SLOTS.map((s) => ({ slot: s.name, stickers: stickerNames(s.stickers), position: s.position }))).toEqual(want)
  })
  it('names every Piece', () => {
    expect(PIECES.map((piece) => piece.name)).toEqual(file.names)
  })
  it('rejects names that are not Pieces', () => {
    for (const name of file.invalidNames as string[]) {
      expect(() => locate(PUZZLE.solved, name), JSON.stringify(name)).toThrow()
    }
  })
  const cases = file.cases as unknown[]
  it('has uniquely named cases', () => {
    expect(cases.length).toBeGreaterThan(0)
    const names = cases.map((c) => (c as Json).name)
    expect(names.every((n) => typeof n === 'string' && n !== '')).toBe(true)
    expect(new Set(names).size).toBe(names.length)
  })
  for (const value of cases) {
    it(String((value as Json).name), () => {
      const c = fields(value, ['name', 'moves', 'at', 'locate'], ['start'])
      const st = state(str(c, 'start')).apply(PUZZLE.parseMoves(str(c, 'moves')))
      for (const [slot, piece] of Object.entries(object(c.at))) {
        expect(pieceAt(st, slot), `Piece at ${slot}`).toBe(piece)
      }
      for (const [piece, stickers] of Object.entries(object(c.locate))) {
        const location = locate(st, piece)
        expect(stickerNames(location.stickers), `Stickers of ${piece}`).toBe(stickers)
        expect(location.slot, `Slot of ${piece}`).toBe(slotOf(String(stickers)))
      }
    })
  }
}

const loaded = Object.entries(files).sort(([a], [b]) => a.localeCompare(b))

describe('the 3×3’s Slots and Piece names', () => {
  it('finds its case files, all of kind pieces', () => {
    expect(loaded.length).toBeGreaterThan(0)
    for (const [, file] of loaded) expect((file as Json).kind).toBe('pieces')
  })

  for (const [path, value] of loaded) {
    const file = value as Json
    describe(path.slice(path.lastIndexOf('/') + 1), () => {
      it('has only known top-level fields', () => {
        fields(file, ['kind', 'description', 'slots', 'names', 'invalidNames', 'cases'])
      })
      pieceCases(file)
    })
  }
})
