// The engine's checks of a definition, which reaches the web as JSON. The Go
// engine checked the same Puzzle before writing it (internal/engine/check.go
// and puzzle.go), so these find a definition that is out of date, edited by
// hand or truncated, before the engine misbehaves on it.
import type { Definition, MoveDef, Vec } from './definition.ts'

/** Throws an Error naming the first way def is not a Puzzle the engine can work with. */
export function check(def: Definition): void {
  if (def.id === '') throw new Error('engine: the definition has no id')
  checkColors(def)
  checkFaces(def)
  checkStickers(def)
  checkPieces(def)
  checkLayers(def)
  checkMoves(def)
  checkReorderings(def)
}

function checkColors(def: Definition): void {
  if (def.colors.length === 0) throw new Error('engine: the definition has no colors')
  const names = new Set<string>()
  const letters = new Set<string>()
  for (const c of def.colors) {
    if (c.name === '' || names.has(c.name)) throw new Error(`engine: color name "${c.name}" is empty or repeated`)
    if (c.letter.length !== 1 || !isToken(c.letter) || letters.has(c.letter)) {
      throw new Error(`engine: color letter "${c.letter}" is not one character, or is repeated`)
    }
    names.add(c.name)
    letters.add(c.letter)
  }
}

function checkFaces(def: Definition): void {
  if (def.faces.length === 0) throw new Error('engine: the definition has no faces')
  const names = new Set<string>()
  for (const f of def.faces) {
    if (f.name === '' || names.has(f.name)) throw new Error(`engine: face name "${f.name}" is empty or repeated`)
    names.add(f.name)
    if (!isUnit(f.normal)) throw new Error(`engine: face "${f.name}"'s normal ${f.normal} is not a unit vector`)
    if (!def.colors.some((c) => c.name === f.color)) throw new Error(`engine: face "${f.name}" is unknown color "${f.color}"`)
  }
}

// checkStickers checks every Sticker is on a known face, in face order, so a
// printed state can list the faces one after another.
function checkStickers(def: Definition): void {
  const count = def.faces.map(() => 0)
  let last = 0
  def.stickers.forEach((st, s) => {
    const f = def.faces.findIndex((face) => face.name === st.face)
    if (f < 0) throw new Error(`engine: Sticker ${s} is on unknown face "${st.face}"`)
    if (f < last) throw new Error(`engine: Sticker ${s} on face "${st.face}" is out of face order`)
    last = f
    count[f] = (count[f] ?? 0) + 1
    if (!isVec(st.position)) throw new Error(`engine: Sticker ${s}'s position ${st.position} is not three numbers`)
    if (!isUnit(st.normal)) throw new Error(`engine: Sticker ${s}'s normal ${st.normal} is not a unit vector`)
  })
  count.forEach((n, f) => {
    if (n === 0) throw new Error(`engine: face "${def.faces[f]?.name}" has no Stickers`)
  })
}

// checkPieces checks every Sticker is on exactly one Piece.
function checkPieces(def: Definition): void {
  const names = new Set<string>()
  const pieceOf = def.stickers.map(() => -1)
  def.pieces.forEach((piece, i) => {
    if (piece.name === '' || names.has(piece.name)) {
      throw new Error(`engine: Piece name "${piece.name}" is empty or repeated`)
    }
    names.add(piece.name)
    if (!isVec(piece.position)) {
      throw new Error(`engine: Piece "${piece.name}"'s position ${piece.position} is not three numbers`)
    }
    if (piece.stickers.length === 0) throw new Error(`engine: Piece "${piece.name}" has no Stickers`)
    for (const s of piece.stickers) {
      const other = pieceOf[s]
      if (other === undefined) throw new Error(`engine: Piece "${piece.name}" has unknown Sticker ${s}`)
      if (other >= 0) {
        throw new Error(`engine: Sticker ${s} is in Pieces "${def.pieces[other]?.name}" and "${piece.name}"`)
      }
      pieceOf[s] = i
    }
  })
  const loose = pieceOf.indexOf(-1)
  if (loose >= 0) throw new Error(`engine: Sticker ${loose} is in no Piece`)
}

// checkLayers checks the Layers and Puzzle rotations, short of how they move
// the Stickers.
function checkLayers(def: Definition): void {
  const names = new Set<string>()
  for (const l of def.layers) {
    if (l.name === '' || names.has(l.name)) throw new Error(`engine: Layer name "${l.name}" is empty or repeated`)
    names.add(l.name)
    checkTurning('Layer', l.name, l.axis, l.angles)
    if (l.pieces.length === 0) throw new Error(`engine: Layer "${l.name}" has no Pieces`)
    l.pieces.forEach((p, i) => {
      if (def.pieces[p] === undefined || l.pieces.indexOf(p) !== i) {
        throw new Error(`engine: Layer "${l.name}" has unknown or repeated Piece ${p}`)
      }
    })
  }
  names.clear()
  for (const r of def.rotations) {
    if (r.name === '' || names.has(r.name)) {
      throw new Error(`engine: Puzzle rotation name "${r.name}" is empty or repeated`)
    }
    names.add(r.name)
    checkTurning('Puzzle rotation', r.name, r.axis, r.angles)
  }
}

// checkTurning checks the axis and angles of a Layer or Puzzle rotation.
function checkTurning(kind: string, name: string, axis: Vec, angles: readonly number[]): void {
  if (!isUnit(axis)) throw new Error(`engine: ${kind} "${name}"'s axis ${axis} is not a unit vector`)
  if (angles.length === 0) throw new Error(`engine: ${kind} "${name}" has no angles`)
  angles.forEach((a, i) => {
    if (!Number.isInteger(a) || a % 360 === 0) {
      throw new Error(`engine: ${kind} "${name}" turns by ${a}°, which is no whole-degree turn`)
    }
    const same = angles.slice(0, i).find((b) => (a - b) % 360 === 0)
    if (same !== undefined) throw new Error(`engine: ${kind} "${name}" has angles ${same}° and ${a}°, which are the same`)
  })
}

// checkMoves checks every Move has a name that can be parsed and turns a
// known Layer or Puzzle rotation by an angle it allows, and that each such
// angle has exactly one Move.
function checkMoves(def: Definition): void {
  const names = new Set<string>()
  // The name of the Move for each angle of each Layer and rotation.
  const named = new Map<string, string>()
  const key = (layer: string | undefined, rotation: string | undefined, angle: number): string =>
    JSON.stringify([layer, rotation, angle])
  for (const m of def.moves) {
    if (!isToken(m.name) || names.has(m.name)) {
      throw new Error(`engine: Move name "${m.name}" is not printable ASCII without spaces, or is repeated`)
    }
    names.add(m.name)
    let angles: readonly number[]
    if (m.layer !== undefined && m.rotation !== undefined) {
      throw new Error(`engine: Move "${m.name}" names both Layer "${m.layer}" and Puzzle rotation "${m.rotation}"`)
    } else if (m.layer !== undefined) {
      const layer = def.layers.find((l) => l.name === m.layer)
      if (layer === undefined) throw new Error(`engine: Move "${m.name}" turns unknown Layer "${m.layer}"`)
      angles = layer.angles
    } else if (m.rotation !== undefined) {
      const rotation = def.rotations.find((r) => r.name === m.rotation)
      if (rotation === undefined) throw new Error(`engine: Move "${m.name}" makes unknown Puzzle rotation "${m.rotation}"`)
      angles = rotation.angles
    } else {
      throw new Error(`engine: Move "${m.name}" turns no Layer and makes no Puzzle rotation`)
    }
    const target = m.layer ?? m.rotation
    if (!angles.includes(m.angle)) {
      throw new Error(`engine: Move "${m.name}" turns "${target}" by ${m.angle}°, which it does not allow`)
    }
    const other = named.get(key(m.layer, m.rotation, m.angle))
    if (other !== undefined) {
      throw new Error(`engine: Moves "${other}" and "${m.name}" both turn "${target}" by ${m.angle}°`)
    }
    named.set(key(m.layer, m.rotation, m.angle), m.name)
    if (!isReordering(m.perm, def.stickers.length)) {
      throw new Error(`engine: Move "${m.name}"'s perm is not a reordering of the ${def.stickers.length} Stickers`)
    }
  }
  for (const l of def.layers) {
    for (const a of l.angles) {
      if (!named.has(key(l.name, undefined, a))) throw new Error(`engine: no Move turns Layer "${l.name}" by ${a}°`)
    }
  }
  for (const r of def.rotations) {
    for (const a of r.angles) {
      if (!named.has(key(undefined, r.name, a))) {
        throw new Error(`engine: no Move makes Puzzle rotation "${r.name}" by ${a}°`)
      }
    }
  }
}

// checkReorderings checks how the Moves reorder the Stickers: each has an
// inverse that undoes it, no two reorder them alike, and a Turn moves only
// its Layer's Stickers.
function checkReorderings(def: Definition): void {
  const byName = new Map(def.moves.map((m) => [m.name, m]))
  for (const m of def.moves) {
    const inverse = byName.get(m.inverse)
    if (inverse === undefined) throw new Error(`engine: Move "${m.name}"'s inverse "${m.inverse}" is not a Move`)
    if (!undoes(inverse, m)) throw new Error(`engine: "${m.inverse}" does not undo "${m.name}"`)
  }
  const byPerm = new Map<string, string>()
  for (const m of def.moves) {
    const other = byPerm.get(m.perm.join(','))
    if (other !== undefined) throw new Error(`engine: Moves "${other}" and "${m.name}" reorder the Stickers alike`)
    byPerm.set(m.perm.join(','), m.name)
  }
  for (const m of def.moves) {
    const layer = def.layers.find((l) => l.name === m.layer)
    if (layer === undefined) continue
    const inLayer = new Set(layer.pieces.flatMap((p) => def.pieces[p]?.stickers ?? []))
    // A Sticker that moves lands where another that moves was, so checking
    // the ones that move checks where they land too.
    const outside = m.perm.findIndex((to, s) => to !== s && !inLayer.has(s))
    if (outside >= 0) throw new Error(`engine: Move "${m.name}" moves Sticker ${outside}, which is not in Layer "${layer.name}"`)
  }
}

// isToken reports whether s can be a Move name or color letter: printable
// ASCII and no spaces, so notation splits around it and every character
// offset is a byte offset.
function isToken(s: string): boolean {
  return /^[!-~]+$/.test(s)
}

// isVec reports whether v is a point: three finite numbers.
function isVec(v: Vec): boolean {
  return v.length === 3 && v.every(Number.isFinite)
}

// isUnit reports whether v is a unit vector, to within the 12 decimal places
// the JSON keeps.
function isUnit(v: Vec): boolean {
  return isVec(v) && Math.abs(v.reduce((sum, x) => sum + x * x, 0) - 1) < 1e-6
}

// isReordering reports whether perm sends each of n Stickers to a different
// one of them.
function isReordering(perm: readonly number[], n: number): boolean {
  if (perm.length !== n) return false
  const seen = new Set<number>()
  for (const to of perm) {
    if (!Number.isInteger(to) || to < 0 || to >= n || seen.has(to)) return false
    seen.add(to)
  }
  return true
}

// undoes reports whether making m then inverse leaves every Sticker where it
// was.
function undoes(inverse: MoveDef, m: MoveDef): boolean {
  return m.perm.every((to, from) => inverse.perm[to] === from)
}
