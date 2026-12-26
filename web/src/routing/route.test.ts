import { describe, expect, it } from 'vitest'
import { PUZZLE_IDS } from '../puzzles/registry.ts'
import { parseRoute, pathOf } from './route.ts'

describe('parseRoute', () => {
  it.each([
    ['/', { page: 'splash' }],
    ['/app', { page: 'tutor', puzzle: '3x3' }],
    ['/app/3x3', { page: 'tutor', puzzle: '3x3' }],
    ['/app/2x2', { page: 'tutor', puzzle: '2x2' }],
    // The puzzle a share link opens comes from its Snapshot, not the path.
    ['/s/Ab3_x-9QzK', { page: 'tutor', snapshotId: 'Ab3_x-9QzK' }],
  ])('maps %s to its page', (pathname, route) => {
    expect(parseRoute(pathname)).toEqual(route)
  })

  // The server answers these with a 404 of its own, so the app never sees them.
  // 'cube' and 'pocket' were the web's ids before there was one id per Puzzle.
  it.each(['/nope', '/app/extra', '/app/cube', '/app/pocket', '/app/2x2/', '/app/constructor', '/s/', '/s/a/b'])(
    'maps %s to no page, as the server serves none there',
    (pathname) => {
      expect(parseRoute(pathname)).toBeUndefined()
    },
  )
})

describe('pathOf', () => {
  it('gives /app for the 3×3 and /app/<id> for any other Puzzle', () => {
    expect(pathOf('3x3')).toBe('/app')
    expect(pathOf('2x2')).toBe('/app/2x2')
  })

  it.each(PUZZLE_IDS)('gives a path that opens the %s', (id) => {
    expect(parseRoute(pathOf(id))).toEqual({ page: 'tutor', puzzle: id })
  })
})
