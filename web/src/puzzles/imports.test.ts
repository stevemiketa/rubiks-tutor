// Puzzles share components, never each other's modules (ADR 0006). Every
// folder under web/src/puzzles is a Puzzle's module, as internal/puzzles/<module>
// is in Go. registry.ts, views.ts and the tests beside them reach every module
// by design. Code more than one Puzzle uses lives outside web/src/puzzles, in
// a shared component such as the engine, web/src/cube or the scene.
import { describe, expect, it } from 'vitest'
import { PUZZLE_IDS } from './registry.ts'

// The source of every file in a Puzzle's folder, by its path from here, such
// as "./3x3/look.ts".
const sources = import.meta.glob<string>('./*/**/*.{ts,tsx}', { query: '?raw', import: 'default', eager: true })

// Each pattern finds the module a file names in one kind of import: `from`
// in an import or export, a bare import for its side effects, a dynamic
// import(), or import.meta.glob.
const IMPORTS = [
  /\bfrom\s*(['"])(.+?)\1/g,
  /\bimport\s*(['"])(.+?)\1/g,
  /\bimport\s*\(\s*(['"])(.+?)\1/g,
  /\bimport\.meta\.glob\s*(?:<[^>]*>)?\s*\(\s*(['"])(.+?)\1/g,
]

// HERE is web/src/puzzles as a URL that resolves paths as Vite does, with
// web/ as the root.
const HERE = new URL('file:///src/puzzles/')

// The Puzzle's folder a file is in, such as "3x3" for HERE's "./3x3/look.ts",
// or undefined for a file in no Puzzle's folder.
function folderOf(file: URL): string | undefined {
  return /^\/src\/puzzles\/([^/]+)\//.exec(file.pathname)?.[1]
}

// siblingImports lists each import, in the files given by their path from
// here, of a Puzzle's folder from another's, sorted, as
// "./2x2/look.ts imports ../3x3/puzzle.ts".
function siblingImports(files: Readonly<Record<string, string>>): string[] {
  const found = new Set<string>()
  for (const [path, source] of Object.entries(files)) {
    const file = new URL(path, HERE)
    for (const pattern of IMPORTS) {
      for (const [, , specifier = ''] of source.matchAll(pattern)) {
        // A bare specifier, such as 'three', names a package.
        const folder = /^[./]/.test(specifier) ? folderOf(new URL(specifier, file)) : undefined
        if (folder !== undefined && folder !== folderOf(file)) {
          found.add(`${path} imports ${specifier}`)
        }
      }
    }
  }
  return [...found].sort()
}

describe('the import rule', () => {
  it('reads the files of every registered Puzzle', () => {
    for (const id of PUZZLE_IDS) {
      expect(Object.keys(sources).some((path) => path.startsWith(`./${id}/`)), id).toBe(true)
    }
  })

  it("finds no Puzzle's module importing another Puzzle's", () => {
    expect(siblingImports(sources)).toEqual([])
  })

  it('catches a sibling import planted in a Puzzle module: a test of the test above', () => {
    const planted = {
      ...sources,
      './2x2/planted.ts': "import { PUZZLE } from '../3x3/puzzle.ts'\nimport { LOOK } from '../../cube/look.ts'\n",
      './3x3/planted.test.ts': "it('loads', async () => {\n  await import('../2x2/look.ts')\n})\n",
      './3x3/deeper/planted.ts': "export * from '../../2x2/index.ts'\nexport { DEFAULT_PUZZLE } from '../../registry.ts'\n",
    }
    expect(siblingImports(planted)).toEqual([
      './2x2/planted.ts imports ../3x3/puzzle.ts',
      './3x3/deeper/planted.ts imports ../../2x2/index.ts',
      './3x3/planted.test.ts imports ../2x2/look.ts',
    ])
  })
})
