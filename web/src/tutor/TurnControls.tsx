import type { PuzzleId } from '../puzzles/registry.ts'
import { DIRECTIONS, controlsOf, type Direction } from '../session/index.ts'
import { MoveButton } from './MoveButton.tsx'

const ARROWS: Readonly<Record<Direction, string>> = { up: '↑', left: '←', right: '→', down: '↓' }

/** The on-screen arrows for the selected Sticker, each labeled with its Move. */
export function TurnControls({
  puzzle,
  describeSticker,
  selected,
  disabled = false,
  onTurn,
}: {
  /** The Puzzle being solved, whose controls say which Move each arrow makes. */
  puzzle: PuzzleId
  /** Names a Sticker of the Puzzle for people, such as "front face, top-right", as its module does. */
  describeSticker: (sticker: number) => string
  /** The selected Sticker, by its index in the Puzzle's definition. */
  selected: number | undefined
  /** Whether Turns must wait, as they do while the Scramble plays. */
  disabled?: boolean
  onTurn: (direction: Direction) => void
}) {
  return (
    <section className="panel" aria-labelledby="turn-heading">
      <h2 id="turn-heading">Turn</h2>
      {/* Announced as it changes, so choosing a Sticker from the keyboard is heard. */}
      <p aria-live="polite">
        {selected === undefined ? 'No Sticker selected.' : `Selected: ${describeSticker(selected)}`}
      </p>
      {selected === undefined ? (
        <p className="muted">
          Click a Sticker on the front, top or right face, or choose one with the W, A, S and D keys. Then use the
          arrow keys or the buttons here to turn the Layers through it.
        </p>
      ) : (
        <div className="turn-pad" role="group" aria-label="Turn the selected Sticker’s Layers">
          {DIRECTIONS.map((direction) => (
            <MoveButton
              key={direction}
              move={controlsOf(puzzle).turnFor(selected, direction)}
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
