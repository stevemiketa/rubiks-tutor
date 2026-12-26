/**
 * The page the address bar points at. These match the server's page routes
 * (internal/server), which all serve the same entry page.
 */
import { DEFAULT_PUZZLE, isPuzzleId, type PuzzleId } from '../puzzles/registry.ts'

export type Route = { page: 'splash' } | { page: 'tutor'; puzzle?: PuzzleId; snapshotId?: string }

const snapshotPath = /^\/s\/([^/]+)$/
const puzzlePath = /^\/app\/([^/]+)$/

/**
 * The page at pathname, or undefined for any other path. The server answers
 * those with a 404 of its own, so the app is never loaded at one. Each
 * registered Puzzle is at /app/<id>, and /app is the 3×3 too. A share link
 * carries no puzzle in its path: the Session reads it from the loaded
 * Snapshot (ADR 0005).
 */
export function parseRoute(pathname: string): Route | undefined {
  if (pathname === '/') return { page: 'splash' }
  if (pathname === '/app') return { page: 'tutor', puzzle: DEFAULT_PUZZLE }
  const puzzle = puzzlePath.exec(pathname)?.[1]
  if (isPuzzleId(puzzle)) return { page: 'tutor', puzzle }
  const snapshot = snapshotPath.exec(pathname)
  if (snapshot?.[1]) return { page: 'tutor', snapshotId: snapshot[1] }
  return undefined
}

/**
 * The address of a Puzzle's tutor, which the address bar shows while it is
 * being solved: /app for the 3×3, which /app has always opened, and
 * /app/<id> for any other Puzzle.
 */
export function pathOf(puzzle: PuzzleId): string {
  return puzzle === DEFAULT_PUZZLE ? '/app' : `/app/${puzzle}`
}
