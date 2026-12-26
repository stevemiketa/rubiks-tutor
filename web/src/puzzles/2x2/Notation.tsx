// The 2×2's notation cheat sheet (ADR 0005): its Moves, Puzzle rotations and
// suffixes, and the keys, as the tutor's NotationSheet shows them. A 2×2 has
// no middle Layers, so it has no M, E or S.
import { Key, N, Terms } from '../../tutor/NotationSheet.tsx'

/** What the 2×2's notation cheat sheet says. */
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

      <h3>Layers</h3>
      <p>
        The 2×2 is two Layers deep each way, so every Layer is an outer one. A letter alone turns that Layer a quarter
        turn clockwise, as you see it looking straight at that face.
      </p>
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
      <p>
        With no middle Layer between them, turning two opposite Layers the same way as you see them from one side,
        such as <N>U D'</N>, only turns the whole Cube.
      </p>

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

      <h3>Keys</h3>
      <dl className="terms keys">
        <Key keys="← → ↑ ↓">Turn the Layers through the selected Sticker, the way the arrow points.</Key>
        <Key keys="W A S D">
          Select a Sticker without a mouse: the first press selects the front face’s top-left Sticker, and then each
          moves the selection up, left, down or right, across the front, top and right faces.
        </Key>
        <Key keys="Esc">Clear the selection.</Key>
        <Key keys="Shift + ← →">
          Rotate the Cube left (<N>y</N>) or right (<N>y'</N>).
        </Key>
        <Key keys="Shift + ↑ ↓">
          Rotate the Cube up (<N>x</N>) or down (<N>x'</N>).
        </Key>
        <Key keys="Ctrl+Z or ⌘Z">Undo the last Move, or Step back while a Solution is loaded.</Key>
        <Key keys="Shift+Ctrl+Z or Shift+⌘Z">Redo it, or Step forward while a Solution is loaded.</Key>
        <Key keys="Space">Play or pause the loaded Solution.</Key>
      </dl>
      <p>Holding a key down makes one Move, not a stream of them: press it again for each Move.</p>
    </>
  )
}
