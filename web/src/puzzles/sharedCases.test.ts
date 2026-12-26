// The shared test cases for every Puzzle with a web module (ADR 0002). Each
// Puzzle keeps its own in testdata/puzzles/<id>. The Go engine runs them on
// the Puzzle's definition in Go (internal/engine/enginetest), and this suite
// runs them on the definition JSON the web module imports, through the
// TypeScript engine, so the two engines can't drift apart. A file of a kind
// the engine doesn't cover, or a field this suite doesn't know, fails the run
// rather than being skipped. Every registered Puzzle's definition must be
// among them.
import { describe, expect, it } from 'vitest'
import { ParseError, Puzzle, formatMoves, invert, type Definition, type State } from '../engine/index.ts'
import { PUZZLE_IDS, puzzleOf } from './registry.ts'

const definitions = import.meta.glob<Definition>('./*/definition.json', { eager: true, import: 'default' })

const caseFiles = import.meta.glob<unknown>('../../../testdata/puzzles/*/*.json', {
  eager: true,
  import: 'default',
})

// The directory a path's file is in, such as "3x3" for
// "../../../testdata/puzzles/3x3/moves.json".
const directoryOf = (path: string): string => path.split('/').at(-2) ?? ''
const fileName = (path: string): string => path.split('/').at(-1) ?? ''

type Json = Record<string, unknown>

function object(value: unknown): Json {
  expect(typeof value === 'object' && value !== null && !Array.isArray(value)).toBe(true)
  return value as Json
}

// fields checks that a case has only known fields, and has the required ones,
// so a misspelled expectation can't be silently ignored.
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

// eachCase registers one test per named case, failing on missing or repeated
// names.
function eachCase(file: Json, required: string[], optional: string[], check: (c: Json) => void): void {
  const cases = file.cases as unknown[]
  it('has uniquely named cases', () => {
    expect(cases.length).toBeGreaterThan(0)
    const names = cases.map((c) => (c as Json).name)
    expect(names.every((n) => typeof n === 'string' && n !== '')).toBe(true)
    expect(new Set(names).size).toBe(names.length)
  })
  for (const c of cases) {
    it(String((c as Json).name), () => check(fields(c, ['name', ...required], optional)))
  }
}

function notationCases(puzzle: Puzzle, file: Json): void {
  eachCase(file, ['input'], ['printed', 'error'], (c) => {
    const input = str(c, 'input')
    if (c.error !== undefined) {
      const want = fields(c.error, ['offset', 'token'])
      let thrown: unknown
      try {
        puzzle.parseMoves(input)
      } catch (err) {
        thrown = err
      }
      expect(thrown).toBeInstanceOf(ParseError)
      const err = thrown as ParseError
      expect({ offset: err.offset, token: err.token }).toEqual(want)
      return
    }
    const printed = c.printed === undefined ? input : str(c, 'printed')
    expect(formatMoves(puzzle.parseMoves(input))).toBe(printed)
  })
}

// state parses a case's state, or returns the solved Puzzle for "". It checks
// the state prints back unchanged.
function state(puzzle: Puzzle, text: string): State {
  if (text === '') return puzzle.solved
  const parsed = puzzle.parseState(text)
  expect(parsed.toString()).toBe(text)
  return parsed
}

function moveCases(puzzle: Puzzle, file: Json): void {
  it('applies every Move alone to the solved Puzzle', () => {
    const fromSolved = (file.cases as Json[]).filter((c) => c.start === undefined).map((c) => c.moves)
    for (const move of puzzle.moves) expect(fromSolved).toContain(move.name)
  })
  eachCase(file, ['moves', 'expect', 'solved'], ['start'], (c) => {
    const got = state(puzzle, str(c, 'start')).apply(puzzle.parseMoves(str(c, 'moves')))
    expect(got.toString()).toBe(state(puzzle, str(c, 'expect')).toString())
    expect(got.isSolved()).toBe(c.solved)
  })
}

function inverseCases(puzzle: Puzzle, file: Json): void {
  eachCase(file, ['moves', 'inverse'], ['start'], (c) => {
    const moves = puzzle.parseMoves(str(c, 'moves'))
    const inverse = invert(moves)
    expect(formatMoves(inverse)).toBe(c.inverse)
    const start = state(puzzle, str(c, 'start'))
    expect(start.apply(moves).apply(inverse).toString()).toBe(start.toString())
  })
}

function equivalenceCases(puzzle: Puzzle, file: Json): void {
  eachCase(file, ['a', 'b'], ['start'], (c) => {
    const start = state(puzzle, str(c, 'start'))
    const a = start.apply(puzzle.parseMoves(str(c, 'a')))
    const b = start.apply(puzzle.parseMoves(str(c, 'b')))
    expect(a.toString()).toBe(b.toString())
  })
}

function relabelCases(puzzle: Puzzle, file: Json): void {
  it('relabels every Move through every Puzzle rotation', () => {
    const cases = file.cases as Json[]
    for (const c of cases) expect(c.moves).toBe(formatMoves(puzzle.moves))
    const rotations = cases.map((c) => c.rotation)
    for (const r of puzzle.moves.filter((m) => m.isRotation)) expect(rotations).toContain(r.name)
  })
  eachCase(file, ['rotation', 'moves', 'relabeled'], ['start'], (c) => {
    const rotation = puzzle.parseMove(str(c, 'rotation'))
    const moves = puzzle.parseMoves(str(c, 'moves'))
    const want = puzzle.parseMoves(str(c, 'relabeled'))
    expect(want).toHaveLength(moves.length)
    const start = state(puzzle, str(c, 'start'))
    moves.forEach((move, i) => {
      const got = move.relabel(rotation)
      expect(got.name, `${move.name} through ${rotation.name}`).toBe(want[i]?.name)
      expect(start.apply([move, rotation]).toString()).toBe(start.apply([rotation, got]).toString())
    })
  })
}

const gcd = (a: number, b: number): number => (b === 0 ? Math.abs(a) : gcd(b, a % b))

// properties checks what holds for every Puzzle, as enginetest.Run does in
// Go: each Move undoes its inverse and comes back round after a full turn,
// Turns unsolve the solved Puzzle and Puzzle rotations don't, every Move
// relabels through every rotation, and Moves and states print and parse back.
function properties(puzzle: Puzzle): void {
  const { moves, solved } = puzzle
  // mixed is the solved Puzzle after every Turn once, so that most Moves
  // change it visibly.
  const mixed = solved.apply(moves.filter((m) => !m.isRotation))

  it('has Moves, and is solved to start with', () => {
    expect(moves.length).toBeGreaterThan(0)
    expect(solved.isSolved()).toBe(true)
  })

  it("undoes each Move with the Move's inverse", () => {
    for (const m of moves) {
      expect(mixed.apply([m, m.inverse]).toString(), `${m.name} then ${m.inverse.name}`).toBe(mixed.toString())
      expect(m.inverse.inverse, `the inverse of ${m.name}'s inverse`).toBe(m)
    }
  })

  it('brings each Move back round after a full turn', () => {
    for (const m of moves) {
      const n = 360 / gcd(m.angle, 360)
      let s = mixed
      for (let i = 1; i < n; i++) {
        s = s.apply([m])
        expect(s.toString(), `${m.name} made ${i} times`).not.toBe(mixed.toString())
      }
      expect(s.apply([m]).toString(), `${m.name} made ${n} times`).toBe(mixed.toString())
    }
  })

  it('unsolves the solved Puzzle with a Turn but not with a Puzzle rotation', () => {
    for (const m of moves) expect(solved.apply([m]).isSolved(), `after ${m.name}`).toBe(m.isRotation)
  })

  it('relabels every Move through every Puzzle rotation', () => {
    for (const r of moves.filter((m) => m.isRotation)) {
      for (const m of moves) {
        const relabeled = m.relabel(r)
        expect(mixed.apply([r, relabeled]).toString(), `${m.name} then ${r.name}`).toBe(mixed.apply([m, r]).toString())
      }
    }
  })

  it('prints Moves and parses them back', () => {
    const parsed = puzzle.parseMoves(formatMoves(moves))
    expect(parsed).toHaveLength(moves.length)
    parsed.forEach((m, i) => expect(m, `Move ${i}`).toBe(moves[i]))
    for (const m of moves) expect(puzzle.parseMove(m.name)).toBe(m)
  })

  it('prints states and parses them back', () => {
    for (const s of [solved, mixed]) expect(puzzle.parseState(s.toString()).toString()).toBe(s.toString())
  })
}

// runners maps each case-file kind the engine covers to the function that
// checks its cases.
const runners: Record<string, (puzzle: Puzzle, file: Json) => void> = {
  notation: notationCases,
  moves: moveCases,
  inverse: inverseCases,
  equivalences: equivalenceCases,
  relabel: relabelCases,
}

const puzzles = Object.entries(definitions)
  .map(([path, definition]) => ({ id: directoryOf(path), definition }))
  .sort((a, b) => a.id.localeCompare(b.id))

const casesOf = (id: string): [string, Json][] =>
  Object.entries(caseFiles)
    .filter(([path]) => directoryOf(path) === id)
    .map(([path, file]): [string, Json] => [fileName(path), file as Json])
    .sort(([a], [b]) => a.localeCompare(b))

describe('shared Puzzle test cases', () => {
  it('finds a web module with a definition', () => {
    expect(puzzles.length).toBeGreaterThan(0)
  })

  // Every registered Puzzle is checked here, through its module's definition.
  it.each(PUZZLE_IDS)('runs the cases of the %s’s definition', (id) => {
    expect(puzzles.map((p) => p.id)).toContain(puzzleOf(id).puzzle.id)
  })

  for (const { id, definition } of puzzles) {
    describe(id, () => {
      it('is the Puzzle its directory names', () => {
        expect(definition.id).toBe(id)
      })
      it('has shared case files', () => {
        expect(casesOf(id).length).toBeGreaterThan(0)
      })

      const puzzle = new Puzzle(definition)
      describe('on the engine', () => properties(puzzle))
      for (const [name, file] of casesOf(id)) {
        describe(name, () => {
          it('is of a kind the engine covers, with only known top-level fields', () => {
            expect(Object.keys(runners)).toContain(file.kind)
            fields(file, ['kind', 'description', 'cases'])
          })
          runners[String(file.kind)]?.(puzzle, file)
        })
      }
    })
  }
})
