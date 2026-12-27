import type { PuzzleId } from '../puzzles/registry.ts'
import { DIRECTIONS, controlsOf, type Direction, type Selection } from '../session/index.ts'
import { MoveButton } from './MoveButton.tsx'

const ARROWS: Readonly<Record<Direction, string>> = { up: '↑', left: '←', right: '→', down: '↓' }

/** The on-screen arrows for the selection, each labeled with its Move. */
export function TurnControls({
  puzzle,
  describeSticker,
  selection,
  disabled = false,
  onTurn,
}: {
  /** The Puzzle being solved, whose controls say which Move each arrow makes. */
  puzzle: PuzzleId
  /** Names a Sticker of the Puzzle for people, such as "front face, top-right", as its module does. */
  describeSticker: (sticker: number) => string
  /**
   * The selected Stickers, by their index in the Puzzle's definition: one,
   * or a rectangle of them that Alt has grown it to, or none.
   */
  selection: Selection
  /** Whether Turns must wait, as they do while the Scramble plays. */
  disabled?: boolean
  onTurn: (direction: Direction) => void
}) {
  return (
    <section className="panel" aria-labelledby="turn-heading">
      <h2 id="turn-heading">Turn</h2>
      {/* Announced as it changes, so choosing a Sticker from the keyboard is heard. */}
      <p aria-live="polite">{selected(selection, describeSticker)}</p>
      {selection.length === 0 ? (
        <p className="muted">
          Click a Sticker on the front, top or right face, or choose one with the W, A, S and D keys. Then use the
          arrow keys or the buttons here to turn the Layers through it.
        </p>
      ) : (
        <div className="turn-pad" role="group" aria-label="Turn the selected Sticker’s Layers">
          {DIRECTIONS.map((direction) => (
            <MoveButton
              key={direction}
              move={controlsOf(puzzle).turnFor(selection, direction)}
              name={`Turn ${direction}`}
              glyph={ARROWS[direction]}
              className={`turn-${direction}`}
              disabled={disabled}
              onClick={() => onTurn(direction)}
            />
          ))}
        </div>
      )}
    </section>
  )
}

// What is selected, for people: one Sticker, or a rectangle of them by its
// corners, the first and last in the definition's order, which are its
// top-left and bottom-right as the camera shows a face.
function selected(selection: Selection, describeSticker: (sticker: number) => string): string {
  if (selection.length === 0) return 'No Sticker selected.'
  if (selection.length === 1) return `Selected: ${describeSticker(selection[0] ?? -1)}`
  const first = Math.min(...selection)
  const last = Math.max(...selection)
  return `Selected: ${selection.length} Stickers, ${describeSticker(first)} to ${describeSticker(last)}`
}
