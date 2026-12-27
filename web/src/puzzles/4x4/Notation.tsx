// The 4×4's notation cheat sheet (ADR 0005, ADR 0007): its face Turns, Inner
// slabs, Wide Turns, M E S, Puzzle rotations and suffixes, and the keys, as
// the tutor's NotationSheet shows them.
import { Keys, N, Terms } from '../../tutor/NotationSheet.tsx'

// The Puzzle rotations Shift and the arrows make, as the keys section names them.
const ROTATIONS = { left: 'y', right: "y'", up: 'x', down: "x'" } as const

/** What the 4×4's notation cheat sheet says. */
export function Notation() {
  return (
    <>
      <p>
        A Move is a letter, sometimes with a number before it or a w after it, and sometimes followed by a suffix.
        Moves are written in a row, separated by spaces, and made from left to right: <N>Rw U R' U'</N> is four Moves.
      </p>
      <p>
        Letters name a Layer by where it is now, not by its color. After a Puzzle rotation, <N>R</N> is whichever Layer
        is now on the right.
      </p>

      <h3>Face Turns</h3>
      <p>
        The 4×4 is four slabs deep each way: a face on each side, and two Inner slabs between them. A letter alone
        turns that face a quarter turn clockwise, as you see it looking straight at that face.
      </p>
      <Terms
        rows={[
          ['R', 'Right'],
          ['L', 'Left'],
          ['U', 'Up: the top face'],
          ['D', 'Down: the bottom face'],
          ['F', 'Front: the face toward you'],
          ['B', 'Back'],
        ]}
      />

      <h3>Inner slabs</h3>
      <p>A 2 before a letter turns the Inner slab next to that face, alone, the same way as the face.</p>
      <Terms
        rows={[
          ['2R', 'The Inner slab next to R'],
          ['2L', 'The Inner slab next to L'],
          ['2U', 'The Inner slab next to U'],
          ['2D', 'The Inner slab next to D'],
          ['2F', 'The Inner slab next to F'],
          ['2B', 'The Inner slab next to B'],
        ]}
      />

      <h3>Wide Turns</h3>
      <p>
        A w after a letter turns that face and the Inner slab next to it together, two slabs deep, the same way as the
        face.
      </p>
      <Terms
        rows={[
          ['Rw', 'R and 2R'],
          ['Lw', 'L and 2L'],
          ['Uw', 'U and 2U'],
          ['Dw', 'D and 2D'],
          ['Fw', 'F and 2F'],
          ['Bw', 'B and 2B'],
        ]}
      />
      <p>With a 3 before it as well, a Wide Turn is three slabs deep: everything but the opposite face.</p>
      <Terms
        rows={[
          ['3Rw', 'Everything but L'],
          ['3Lw', 'Everything but R'],
          ['3Uw', 'Everything but D'],
          ['3Dw', 'Everything but U'],
          ['3Fw', 'Everything but B'],
          ['3Bw', 'Everything but F'],
        ]}
      />

      <h3>Both Inner slabs</h3>
      <Terms
        rows={[
          ['M', 'Both Inner slabs between L and R. They turn the same way as L.'],
          ['E', 'Both Inner slabs between U and D. They turn the same way as D.'],
          ['S', 'Both Inner slabs between F and B. They turn the same way as F.'],
        ]}
      />

      <h3>Puzzle rotations</h3>
      <p>A Puzzle rotation turns the whole Cube. It changes which side faces you, not how the Pieces are arranged.</p>
      <Terms
        rows={[
          ['x', 'The whole Cube turns the way R does: the front goes up.'],
          ['y', 'The whole Cube turns the way U does: the front goes to the left.'],
          ['z', 'The whole Cube turns the way F does: clockwise, as you look at it.'],
        ]}
      />

      <h3>Suffixes</h3>
      <Terms
        rows={[
          ['R', 'No suffix: a quarter turn clockwise.'],
          ["R'", 'A prime (said “R prime”): a quarter turn counterclockwise, undoing R.'],
          ['R2', 'A 2: a half turn. Either way round gives the same result.'],
        ]}
      />

      <Keys
        firstSelection="the top-left Sticker of the front face’s Center block"
        rotations={ROTATIONS}
        grows={{ example: 'Rw' }}
      />
    </>
  )
}
