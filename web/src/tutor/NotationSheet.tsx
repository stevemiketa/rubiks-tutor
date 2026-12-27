import { useRef, type ReactNode } from 'react'

/**
 * The notation cheat sheet: a button that opens a dialog explaining every
 * part of the notation the tutor uses, and the keys. What it says is the
 * Puzzle's own, from its web module (children), written with N, Terms and
 * Keys. It is a native modal dialog, so Esc closes it and keys inside it
 * never reach the Puzzle.
 */
export function NotationSheet({ children }: { children: ReactNode }) {
  const dialog = useRef<HTMLDialogElement>(null)

  return (
    <>
      <button type="button" className="action-button" aria-haspopup="dialog" onClick={() => dialog.current?.showModal()}>
        Notation cheat sheet
      </button>
      <dialog
        ref={dialog}
        className="sheet"
        aria-labelledby="notation-heading"
        // A click on the backdrop lands on the dialog itself.
        onClick={(event) => {
          if (event.target === event.currentTarget) event.currentTarget.close()
        }}
      >
        <div className="sheet-body">
          <div className="panel-heading">
            <h2 id="notation-heading">Notation</h2>
            <button type="button" className="action-button" onClick={() => dialog.current?.close()}>
              Close
            </button>
          </div>
          {children}
        </div>
      </dialog>
    </>
  )
}

/** Notation in running text, such as a Move sequence. */
export function N({ children }: { children: ReactNode }) {
  return <code className="notation">{children}</code>
}

/** A list of notation, each with what it means. */
export function Terms({ rows }: { rows: readonly (readonly [string, string])[] }) {
  return (
    <dl className="terms">
      {rows.map(([term, meaning]) => (
        <div key={term}>
          <dt className="notation">{term}</dt>
          <dd>{meaning}</dd>
        </div>
      ))}
    </dl>
  )
}

/**
 * The keys section every Puzzle's sheet ends with: what each key does in the
 * tutor, which is the same for every Puzzle. firstSelection says which
 * Sticker the first W, A, S or D press selects, such as "the front face’s
 * center", and rotations names the Moves Shift and the arrows make, which
 * are the Puzzle's own. grows says the Puzzle grows selections with Alt
 * (Controls.growSelection), and names a Move a grown selection can make,
 * such as "Rw". README.md's key table says the same, so change them
 * together.
 */
export function Keys({
  firstSelection,
  rotations,
  grows,
}: {
  firstSelection: string
  rotations: { readonly left: string; readonly right: string; readonly up: string; readonly down: string }
  grows?: { readonly example: string }
}) {
  return (
    <>
      <h3>Keys</h3>
      <dl className="terms keys">
        <Key keys="← → ↑ ↓">Turn the Layers through the selected Sticker, the way the arrow points.</Key>
        <Key keys="W A S D">
          Select a Sticker without a mouse: the first press selects {firstSelection}, and then each moves the
          selection up, left, down or right, across the front, top and right faces.
        </Key>
        {grows && (
          <>
            <Key keys="Alt + W A S D">
              Grow the selection by a row or column that way, up to three of each (⌥ Option on a Mac). The arrows then
              turn every slab it covers at once, as one Move, such as <N>{grows.example}</N>.
            </Key>
            <Key keys="Alt + click">
              Grow the selection to the clicked Sticker, on the same face, up to three rows and columns.
            </Key>
          </>
        )}
        <Key keys="Esc">
          {grows ? 'Shrink a grown selection back to one Sticker, or clear it.' : 'Clear the selection.'}
        </Key>
        <Key keys="Shift + ← →">
          Rotate the Cube left (<N>{rotations.left}</N>) or right (<N>{rotations.right}</N>).
        </Key>
        <Key keys="Shift + ↑ ↓">
          Rotate the Cube up (<N>{rotations.up}</N>) or down (<N>{rotations.down}</N>).
        </Key>
        <Key keys="Ctrl+Z or ⌘Z">Undo the last Move, or Step back while a Solution is loaded.</Key>
        <Key keys="Shift+Ctrl+Z or Shift+⌘Z">Redo it, or Step forward while a Solution is loaded.</Key>
        <Key keys="Space">Play or pause the loaded Solution.</Key>
      </dl>
      <p>Holding a key down makes one Move, not a stream of them: press it again for each Move.</p>
    </>
  )
}

/** One entry in a list of keys (a dl with className "terms keys"): the keys, and what they do. */
function Key({ keys, children }: { keys: string; children: ReactNode }) {
  return (
    <div>
      <dt>
        <kbd>{keys}</kbd>
      </dt>
      <dd>{children}</dd>
    </div>
  )
}
