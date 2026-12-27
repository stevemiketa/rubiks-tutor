// The view half of each registered Puzzle's module (ADR 0005, "Views"): how
// the tutor draws it, its notation sheet, and how it names its Stickers. It is kept apart from
// registry.ts, which the session imports, because a Look loads three.js and a
// notation sheet loads React. Every id in the registry has a view here, which
// the type of VIEWS checks.
import type { ComponentType } from 'react'
import type { Look } from '../scene/look.ts'
import { describeSticker as describe2x2Sticker } from './2x2/describe.ts'
import { LOOK as CUBE_2X2_LOOK } from './2x2/look.ts'
import { Notation as Cube2x2Notation } from './2x2/Notation.tsx'
import { describeSticker as describe3x3Sticker } from './3x3/describe.ts'
import { LOOK as CUBE_3X3_LOOK } from './3x3/look.ts'
import { Notation as Cube3x3Notation } from './3x3/Notation.tsx'
import { describeSticker as describe4x4Sticker } from './4x4/describe.ts'
import { LOOK as CUBE_4X4_LOOK } from './4x4/look.ts'
import { Notation as Cube4x4Notation } from './4x4/Notation.tsx'
import type { PuzzleId } from './registry.ts'

/** What a Puzzle's module registers for the page. */
export interface View {
  /** How the scene draws it: the shapes of its Pieces and Stickers, and its no-WebGL picture. */
  readonly look: Look
  /** What its notation cheat sheet says, inside the tutor's NotationSheet. */
  readonly Notation: ComponentType
  /** Names one of its Stickers, by its index in the definition, for people, such as "front face, top-right". */
  readonly describeSticker: (sticker: number) => string
}

const VIEWS: { readonly [Id in PuzzleId]: View } = {
  '3x3': { look: CUBE_3X3_LOOK, Notation: Cube3x3Notation, describeSticker: describe3x3Sticker },
  '2x2': { look: CUBE_2X2_LOOK, Notation: Cube2x2Notation, describeSticker: describe2x2Sticker },
  '4x4': { look: CUBE_4X4_LOOK, Notation: Cube4x4Notation, describeSticker: describe4x4Sticker },
}

/** The view a registered Puzzle registers. */
export function viewOf(id: PuzzleId): View {
  return VIEWS[id]
}
