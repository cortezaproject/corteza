// The entries of one trace as a tree of causes: each entry under the one it
// resulted from (parentActionID), in the order they happened. Routine reads
// (Info and quieter, with nothing under them) fold into one row per cause,
// except the entry being looked at and the path to it.

const INFO = 6

const time = e => new Date(e.timestamp).getTime()

const byTime = (a, b) => time(a) - time(b) || (BigInt(a.actionID) < BigInt(b.actionID) ? -1 : 1)

export const isRoutine = e => Number(e.severity) >= INFO

// buildChain returns the rows to draw, depth first:
//   { kind: 'entry', entry, depth, offsetMs, focus, children, cause }
//   { kind: 'folded', key, entries, depth, cause }
// offsetMs is the time since the chain's first entry; cause is the entry a
// row resulted from, or null at the top of the chain.
export function buildChain(entries, focusID) {
  const byID = new Map(entries.map(e => [e.actionID, e]))
  const children = new Map()
  const roots = []

  for (const e of entries) {
    const parent = e.parentActionID && e.parentActionID !== '0' ? e.parentActionID : null
    if (parent && byID.has(parent) && parent !== e.actionID) {
      if (!children.has(parent)) children.set(parent, [])
      children.get(parent).push(e)
    } else {
      roots.push(e)
    }
  }

  // The focus and every entry it descends from are never folded away.
  const onPath = new Set()
  for (let e = byID.get(focusID); e && !onPath.has(e.actionID); e = byID.get(e.parentActionID)) {
    onPath.add(e.actionID)
  }

  roots.sort(byTime)
  const start = roots.length ? time(roots[0]) : 0
  const rows = []

  const walk = (list, depth, parentKey) => {
    const cause = byID.get(parentKey) || null
    let folded = null
    for (const e of [...list].sort(byTime)) {
      const kids = children.get(e.actionID) || []
      if (isRoutine(e) && !kids.length && !onPath.has(e.actionID)) {
        if (!folded) {
          folded = { kind: 'folded', key: `${parentKey}:folded`, entries: [], depth, cause }
          rows.push(folded)
        }
        folded.entries.push(e)
        continue
      }
      rows.push({
        kind: 'entry',
        entry: e,
        depth,
        offsetMs: time(e) - start,
        focus: e.actionID === focusID,
        children: kids.length,
        cause,
      })
      walk(kids, depth + 1, e.actionID)
    }
  }

  walk(roots, 0, 'root')
  return rows
}

// buildTimeline is the chain in the order it happened: buildChain's rows,
// each folded group at the time of its first entry, the groups `unfolded`
// names spelled out entry by entry, and entries the reader cannot see that
// follow one another as one row:
//   { kind: 'hidden', key, entries, depth, offsetMs }
// Rows keep their depth; an entry and what it caused in the same millisecond
// keep cause first.
export function buildTimeline(entries, focusID, unfolded = new Set()) {
  const chain = buildChain(entries, focusID)
  const first = chain.find(r => r.kind === 'entry')
  const start = first ? time(first.entry) - first.offsetMs : 0
  const rows = []
  for (const row of chain) {
    if (row.kind === 'folded' && unfolded.has(row.key)) {
      for (const e of row.entries) {
        rows.push({
          kind: 'entry',
          entry: e,
          depth: row.depth,
          offsetMs: time(e) - start,
          focus: false,
          children: 0,
          cause: row.cause,
        })
      }
    } else {
      rows.push(row)
    }
  }

  const at = row => (row.kind === 'entry' ? time(row.entry) : time(row.entries[0]))
  const ordered = rows
    .map((row, i) => ({ row, i }))
    .sort((a, b) => at(a.row) - at(b.row) || a.i - b.i)
    .map(({ row }) => row)

  const out = []
  for (const row of ordered) {
    if (row.kind !== 'entry' || !row.entry.hidden) {
      out.push(row)
    } else if (out.at(-1)?.kind === 'hidden') {
      out.at(-1).entries.push(row.entry)
    } else {
      out.push({
        kind: 'hidden',
        key: `${row.entry.actionID}:hidden`,
        entries: [row.entry],
        depth: row.depth,
        offsetMs: row.offsetMs,
      })
    }
  }
  return out
}

// formatOffset is an offset the way the tree shows it: "+0.02s", "+3.1s", "+2m 05s".
export function formatOffset(ms) {
  if (ms < 60000) {
    const s = ms / 1000
    return `+${s < 1 ? s.toFixed(2) : s.toFixed(1)}s`
  }
  const m = Math.floor(ms / 60000)
  const s = Math.round((ms % 60000) / 1000)
  return `+${m}m ${String(s).padStart(2, '0')}s`
}
