// The view half of each registered Puzzle's module (ADR 0005, "Views"): how
// the tutor draws it and its notation sheet. It is kept apart from
// registry.ts, which the session imports, because a Look loads three.js and a
// notation sheet loads React. Every id in the registry has a view here, which
// the type of VIEWS checks.
import type { ComponentType } from 'react'
import type { Look } from '../scene/look.ts'
import { LOOK as CUBE_3X3_LOOK } from './3x3/look.ts'
import { Notation as Cube3x3Notation } from './3x3/Notation.tsx'
import { POCKET_LOOK } from './3x3/pocketLook.ts'
import type { PuzzleId } from './registry.ts'

/** What a Puzzle's module registers for the page. */
export interface View {
  /** How the scene draws it: the shapes of its Pieces and Stickers, and its no-WebGL picture. */
  readonly look: Look
  /** What its notation cheat sheet says, inside the tutor's NotationSheet. */
  readonly Notation: ComponentType
}

// Until #62, the 2x2 is the corners-only 2×2, which shows the 3×3's notation
// sheet, as it always has.
const VIEWS: { readonly [Id in PuzzleId]: View } = {
  '3x3': { look: CUBE_3X3_LOOK, Notation: Cube3x3Notation },
  '2x2': { look: POCKET_LOOK, Notation: Cube3x3Notation },
}

/** The view a registered Puzzle registers. */
export function viewOf(id: PuzzleId): View {
  return VIEWS[id]
}
