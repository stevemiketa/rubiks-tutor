import { useRef, type ReactNode } from 'react'

/**
 * The notation cheat sheet: a button that opens a dialog explaining every
 * part of the notation the tutor uses, and the keys. What it says is the
 * Puzzle's own, from its web module (children), written with N, Terms and
 * Key. It is a native modal dialog, so Esc closes it and keys inside it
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

/** One entry in a list of keys (a dl with className "terms keys"): the keys, and what they do. */
export function Key({ keys, children }: { keys: string; children: ReactNode }) {
  return (
    <div>
      <dt>
        <kbd>{keys}</kbd>
      </dt>
      <dd>{children}</dd>
    </div>
  )
}
