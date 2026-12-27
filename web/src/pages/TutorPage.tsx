import type { PuzzleId } from '../puzzles/registry.ts'
import { viewOf } from '../puzzles/views.ts'
import { navigate } from '../routing/navigation.ts'
import { Link } from '../routing/Link.tsx'
import { pathOf } from '../routing/route.ts'
import { PuzzleView } from '../scene/PuzzleView.tsx'
import { controlsOf } from '../session/index.ts'
import { MoveHistory } from '../tutor/MoveHistory.tsx'
import { NotationSheet } from '../tutor/NotationSheet.tsx'
import { PuzzleSwitch } from '../tutor/PuzzleSwitch.tsx'
import { RotateControls } from '../tutor/RotateControls.tsx'
import { ScramblePanel } from '../tutor/ScramblePanel.tsx'
import { Share } from '../tutor/Share.tsx'
import { SnapshotMissing } from '../tutor/SnapshotMissing.tsx'
import { SolutionPanel } from '../tutor/SolutionPanel.tsx'
import { ThemeControl } from '../tutor/ThemeControl.tsx'
import { TurnControls } from '../tutor/TurnControls.tsx'
import { useSnapshotAddress } from '../tutor/useSnapshotAddress.ts'
import { useTutor } from '../tutor/useTutor.ts'

// snapshotId is set when the tutor was opened from a share link, which
// opens that Snapshot. puzzle is the Puzzle the route asks a new Session to
// solve (the 3x3 at /app, and each Puzzle at /app/<id>). The page stays
// mounted when the address switches between a Puzzle's address and a share
// link, so both are read only once. Everything that differs between Puzzles
// comes from the Session's Puzzle's registry entries.
export function TutorPage({ snapshotId, puzzle }: { snapshotId?: string; puzzle?: PuzzleId }) {
  const { tutor, state } = useTutor(snapshotId, puzzle)
  const { session, opening } = state
  const { look, Notation, describeSticker } = viewOf(session.puzzle)
  // The address bar shows the Puzzle's own address, so the in-tutor switch
  // keeps it honest (the page stays mounted, so this doesn't reload it).
  useSnapshotAddress(state.snapshotId, pathOf(session.puzzle))
  const solved = session.isSolved()
  // Moves, Solve and Share wait for the Scramble and for a share link's Snapshot.
  const waiting = state.scrambling || opening !== undefined

  // Switching Puzzle starts a fresh Session of it and points the address bar at
  // its route; staying on the same Puzzle is just a new Scramble.
  function switchPuzzle(next: PuzzleId) {
    tutor.newPuzzle(next)
    if (next !== session.puzzle) navigate(pathOf(next))
  }

  return (
    <main className="tutor">
      <header className="tutor-header">
        <Link className="brand" to="/">
          Cubular
        </Link>
        <h1>Tutor</h1>
        <div className="tutor-tools">
          <PuzzleSwitch puzzle={session.puzzle} disabled={waiting} onSwitch={switchPuzzle} />
          <Share
            sharing={state.sharing}
            disabled={waiting}
            onShare={() => void tutor.share()}
            onClose={() => tutor.closeShare()}
          />
          <NotationSheet>
            <Notation />
          </NotationSheet>
          <ThemeControl />
        </div>
      </header>

      {opening === 'not-found' || opening === 'failed' ? (
        <SnapshotMissing
          opening={opening}
          onRetry={() => state.snapshotId !== undefined && void tutor.openSnapshot(state.snapshotId)}
          onNewSession={() => tutor.newScramble()}
        />
      ) : (
        <div className="tutor-body">
          <div className="tutor-stage">
            <PuzzleView
              // A fresh PuzzleView per Puzzle, so its model is built from the
              // Puzzle's own Look: the queue holds that Puzzle's States, which
              // another Puzzle's model refuses to draw.
              key={session.puzzle}
              look={look}
              queue={tutor.queue}
              selected={state.selection}
              // Alt + a click grows the selection to the Sticker on a Puzzle
              // that grows selections, and selects it as a click does on any other.
              onSelect={(sticker, alt) => (alt ? tutor.extendSelection(sticker) : tutor.select(sticker))}
              selectable={(sticker) => controlsOf(session.puzzle).isSelectable(sticker)}
              snapRotations={(orientation) => controlsOf(session.puzzle).snapRotations(orientation)}
              onRotate={(rotations) => tutor.recordDrag(rotations)}
              // The Pieces of the Stage Playback is in, until the Cube is solved.
              highlighted={solved ? undefined : session.teaching?.stage.pieces}
              label="The Cube, seen from the front, top and right"
            />
            <div className="tutor-status">
              <p role="status">{solved && opening === undefined && <span className="solved">Solved</span>}</p>
              <p role="status">
                {state.scrambling && <span className="scrambling">Scrambling…</span>}
                {opening === 'loading' && <span className="scrambling">Opening the Snapshot…</span>}
              </p>
              <p role="status" className="hint">
                {state.hint === 'select-sticker' &&
                  'Select a Sticker first: click one on the front, top or right face, or press W, A, S or D.'}
              </p>
            </div>
          </div>

          <div className="tutor-panel">
            <ScramblePanel
              scramble={session.scramble}
              confirming={state.confirming === 'new-scramble'}
              movesMade={session.movesMade}
              onNewScramble={() => tutor.newScramble()}
              onConfirm={() => tutor.confirmNewScramble()}
              onCancel={() => tutor.cancelNewScramble()}
            />
            <SolutionPanel
              session={session}
              status={state.solveStatus}
              disabled={waiting}
              onSolve={() => void tutor.solve()}
              onClose={() => tutor.closeSolution()}
              playback={tutor}
            />
            <TurnControls
              puzzle={session.puzzle}
              describeSticker={describeSticker}
              selection={state.selection}
              disabled={waiting}
              onTurn={(direction) => tutor.turn(direction)}
            />
            <RotateControls puzzle={session.puzzle} disabled={waiting} onRotate={(direction) => tutor.rotate(direction)} />
            <MoveHistory
              moves={session.history}
              canUndo={session.canUndo && !waiting}
              canRedo={session.canRedo && !waiting}
              solutionPlayable={session.playable}
              onUndo={() => tutor.undo()}
              onRedo={() => tutor.redo()}
            />
          </div>
        </div>
      )}
    </main>
  )
}
