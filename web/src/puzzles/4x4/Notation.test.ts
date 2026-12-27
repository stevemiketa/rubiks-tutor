import { createElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { describe, expect, it } from 'vitest'
import { Notation } from './Notation.tsx'
import { PUZZLE } from './puzzle.ts'

// The sheet as text, and the notation it defines, in order.
const html = renderToStaticMarkup(createElement(Notation))
const text = html.replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ')
const terms = [...html.matchAll(/<dt class="notation">([^<]*)<\/dt>/g)].map((m) => m[1]?.replace(/&#x27;/g, "'"))

describe('the 4×4’s notation cheat sheet', () => {
  it('explains face Turns, Inner slabs, Wide Turns two and three slabs deep, M E S and Puzzle rotations, in that order', () => {
    expect(terms).toEqual([
      ...['R', 'L', 'U', 'D', 'F', 'B'],
      ...['2R', '2L', '2U', '2D', '2F', '2B'],
      ...['Rw', 'Lw', 'Uw', 'Dw', 'Fw', 'Bw'],
      ...['3Rw', '3Lw', '3Uw', '3Dw', '3Fw', '3Bw'],
      ...['M', 'E', 'S'],
      ...['x', 'y', 'z'],
      ...['R', "R'", 'R2'],
    ])
  })

  it('names only Moves the 4×4 has', () => {
    for (const term of terms) expect(() => PUZZLE.parseMove(term ?? ''), term).not.toThrow()
  })

  it('ends with the keys, starting on the top-left Sticker of the front face’s Center block, and growing the selection with Alt', () => {
    expect(text).toContain('the first press selects the top-left Sticker of the front face’s Center block')
    expect(text).toMatch(/Alt \+ W A S D/)
    expect(text).toMatch(/Alt \+ click/)
    expect(text.indexOf('Keys')).toBeGreaterThan(text.indexOf('Suffixes'))
  })
})
