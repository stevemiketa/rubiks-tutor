import { useId } from 'react'
import { PUZZLE_IDS, isPuzzleId, puzzleOf, type PuzzleId } from '../puzzles/registry.ts'

/**
 * The in-tutor Puzzle switch, listing every registered Puzzle by name:
 * picking another Puzzle starts a fresh Session of it; picking the one being
 * solved starts a new Scramble. It is disabled while the Scramble plays or a
 * share link opens.
 */
export function PuzzleSwitch({
  puzzle,
  disabled,
  onSwitch,
}: {
  puzzle: PuzzleId
  disabled?: boolean
  onSwitch: (puzzle: PuzzleId) => void
}) {
  const id = useId()
  return (
    <span className="puzzle-switch">
      <label htmlFor={id}>Puzzle</label>
      <select
        id={id}
        value={puzzle}
        disabled={disabled}
        onChange={(event) => {
          const chosen = event.currentTarget.value
          if (isPuzzleId(chosen)) onSwitch(chosen)
        }}
      >
        {PUZZLE_IDS.map((id) => (
          <option key={id} value={id}>
            {puzzleOf(id).name}
          </option>
        ))}
      </select>
    </span>
  )
}
