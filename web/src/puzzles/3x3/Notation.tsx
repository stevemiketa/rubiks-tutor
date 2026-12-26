// The 3×3's notation cheat sheet (ADR 0005): its Moves, Puzzle rotations and
// suffixes, and the keys, as the tutor's NotationSheet shows them.
import { Keys, N, Terms } from '../../tutor/NotationSheet.tsx'

// The Puzzle rotations Shift and the arrows make, as the keys section names them.
const ROTATIONS = { left: 'y', right: "y'", up: 'x', down: "x'" } as const

/** What the 3×3's notation cheat sheet says. */
export function Notation() {
  return (
    <>
      <p>
        A Move is a letter, sometimes followed by a suffix. Moves are written in a row, separated by spaces, and made
        from left to right: <N>R U R' U'</N> is four Moves.
      </p>
      <p>
        Letters name a Layer by where it is now, not by its color. After a Puzzle rotation, <N>R</N> is whichever Layer
        is now on the right.
      </p>

      <h3>Outer Layers</h3>
      <p>A letter alone turns that Layer a quarter turn clockwise, as you see it looking straight at that face.</p>
      <Terms
        rows={[
          ['R', 'Right'],
          ['L', 'Left'],
          ['U', 'Up: the top Layer'],
          ['D', 'Down: the bottom Layer'],
          ['F', 'Front: the Layer facing you'],
          ['B', 'Back'],
        ]}
      />

      <h3>Middle Layers</h3>
      <Terms
        rows={[
          ['M', 'The middle Layer between L and R. It turns the same way as L.'],
          ['E', 'The middle Layer between U and D. It turns the same way as D.'],
          ['S', 'The middle Layer between F and B. It turns the same way as F.'],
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

      <Keys firstSelection="the front face’s center" rotations={ROTATIONS} />
    </>
  )
}
