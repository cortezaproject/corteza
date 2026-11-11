import { TIER_KINDS, TIERS } from '../config/resourceGraph'

// The dependency map's layout: one column per tier that has nodes, left to
// right in TIERS order; within a column, kinds stack in TIER_KINDS order and
// each kind's nodes are ordered to sit level with what they link to, so lines
// cross less. A link that skips a column passes through a gap kept for it in
// every column between, never across a node. A link within one column runs
// out to a lane of its own left of the column and back. The same nodes and
// links always give the same places.

export const NODE_WIDTH = 210
export const COLUMN_GAP = 96
export const ROW_GAP = 12
// The height of the gap a passing link takes in a column, between row gaps.
export const PASS_HEIGHT = 4
// Lanes for links within a column: the first sits LANE_START left of the
// column, each next one LANE_GAP further out.
export const LANE_START = 12
export const LANE_GAP = 10

// A node's height for its name, which wraps beside a 32px tile, and the
// line naming its kind under it (`kind`).
export const nodeHeight = (name = '', kind = true) =>
  Math.max(
    44,
    20 + Math.ceil(Math.max(1, name.length * 7.5) / (NODE_WIDTH - 60)) * 17 + (kind ? 14 : 0),
  )

const SWEEPS = 4

const kindRank = (tier, kind) => {
  const at = TIER_KINDS[tier]?.indexOf(kind)
  return at === undefined || at < 0 ? 99 : at
}

const byNameThenId = (a, b) =>
  (a.all ? 0 : 1) - (b.all ? 0 : 1) || a.label.localeCompare(b.label) || a.id.localeCompare(b.id)

// The key a link's route is kept under.
export const routeKey = e => `${e.source}>${e.target}`

// `nodes` carry { id, kind, tier, all? }, `label(node)` the text its height is
// measured by. Returns { positions: { [id]: { x, y } }, routes: { [routeKey]:
// [{ x1, x2, y }] } — the gaps a link passes through, in order from its
// source — lanes: { [routeKey]: n } for links within a column, columns:
// [{ tier, x }], width, height }.
export function layOut(nodes, edges, { label = n => n.name || '' } = {}) {
  const tiers = TIERS.filter(t => nodes.some(n => n.tier === t))
  const colOf = new Map(nodes.map(n => [n.id, tiers.indexOf(n.tier)]))
  const items = nodes.map(n => ({ ...n, label: label(n) }))

  // A pass per column a link skips, chained from its source to its target.
  const links = new Map(items.map(n => [n.id, []]))
  const link = (a, b) => {
    links.get(a).push(b)
    links.get(b).push(a)
  }
  const passes = []
  const chains = new Map()
  for (const e of edges) {
    if (!links.has(e.source) || !links.has(e.target)) continue
    const from = colOf.get(e.source)
    const to = colOf.get(e.target)
    if (Math.abs(to - from) < 2) {
      link(e.source, e.target)
      continue
    }
    const step = to > from ? 1 : -1
    const chain = []
    let prev = e.source
    for (let c = from + step; c !== to; c += step) {
      const pass = { id: `~${routeKey(e)}~${c}`, pass: true, col: c, label: '' }
      links.set(pass.id, [])
      link(prev, pass.id)
      passes.push(pass)
      chain.push(pass)
      prev = pass.id
    }
    link(prev, e.target)
    chains.set(routeKey(e), chain)
  }

  const columns = tiers.map((tier, c) => ({
    tier,
    nodes: items
      .filter(n => n.tier === tier)
      .sort((a, b) => kindRank(tier, a.kind) - kindRank(tier, b.kind) || byNameThenId(a, b)),
    passes: passes.filter(p => p.col === c).sort((a, b) => a.id.localeCompare(b.id)),
  }))

  // A column in drawing order: its nodes, with each pass slotted in before
  // the first node that sits lower than it.
  const order = col => {
    const out = [...col.nodes]
    for (const p of col.passes) {
      const at = out.findIndex(n => !n.pass && place.get(n.id) > place.get(p.id))
      out.splice(at < 0 ? out.length : at, 0, p)
    }
    return out
  }

  // A node's place in its column as a fraction, so columns of different
  // lengths compare.
  const place = new Map()
  const measure = col => {
    const all = [...col.nodes, ...col.passes]
    all.forEach((n, i) => place.has(n.id) || place.set(n.id, (i + 0.5) / all.length))
    const drawn = order(col)
    drawn.forEach((n, i) => place.set(n.id, (i + 0.5) / drawn.length))
  }
  columns.forEach(measure)

  const reorder = col => {
    const inCol = new Set([...col.nodes, ...col.passes].map(n => n.id))
    const bary = n => {
      const others = links.get(n.id).filter(id => !inCol.has(id))
      return others.length
        ? others.reduce((sum, id) => sum + place.get(id), 0) / others.length
        : place.get(n.id)
    }
    const at = new Map([...col.nodes, ...col.passes].map(n => [n.id, bary(n)]))
    col.nodes.sort(
      (a, b) =>
        kindRank(col.tier, a.kind) - kindRank(col.tier, b.kind) ||
        at.get(a.id) - at.get(b.id) ||
        byNameThenId(a, b),
    )
    col.passes.sort((a, b) => at.get(a.id) - at.get(b.id) || a.id.localeCompare(b.id))
    col.passes.forEach(p => place.set(p.id, at.get(p.id)))
    measure(col)
  }

  for (let sweep = 0; sweep < SWEEPS; sweep++) {
    const sweepOrder = sweep % 2 ? [...columns].reverse() : columns
    sweepOrder.forEach(reorder)
  }

  const positions = {}
  const middle = {}
  const passAt = {}
  let height = 0
  columns.forEach((col, c) => {
    const x = c * (NODE_WIDTH + COLUMN_GAP)
    let y = 0
    for (const n of order(col)) {
      if (n.pass) {
        passAt[n.id] = { x1: x, x2: x + NODE_WIDTH, y: y + PASS_HEIGHT / 2 }
        y += PASS_HEIGHT + ROW_GAP
      } else {
        positions[n.id] = { x, y }
        middle[n.id] = y + nodeHeight(n.label, !n.all) / 2
        y += nodeHeight(n.label, !n.all) + ROW_GAP
      }
    }
    height = Math.max(height, y - ROW_GAP)
  })

  const routes = {}
  for (const [key, chain] of chains) routes[key] = chain.map(p => passAt[p.id])

  // Links within a column whose spans overlap take different lanes, shorter
  // spans nearer the column, so they nest and never share a line.
  const lanes = {}
  const taken = []
  const within = edges
    .filter(
      e =>
        e.source !== e.target && middle[e.source] !== undefined && middle[e.target] !== undefined,
    )
    .filter(e => colOf.get(e.source) === colOf.get(e.target))
    .map(e => {
      const [lo, hi] = [middle[e.source], middle[e.target]].sort((a, b) => a - b)
      return { key: routeKey(e), col: colOf.get(e.source), lo, hi }
    })
    .sort((a, b) => a.hi - a.lo - (b.hi - b.lo) || a.lo - b.lo || a.key.localeCompare(b.key))
  for (const s of within) {
    const blocked = new Set(
      taken.filter(t => t.col === s.col && t.lo <= s.hi && s.lo <= t.hi).map(t => t.lane),
    )
    let lane = 0
    while (blocked.has(lane)) lane++
    taken.push({ ...s, lane })
    lanes[s.key] = lane
  }

  return {
    positions,
    routes,
    lanes,
    columns: tiers.map((tier, c) => ({ tier, x: c * (NODE_WIDTH + COLUMN_GAP) })),
    width: tiers.length * (NODE_WIDTH + COLUMN_GAP) - COLUMN_GAP,
    height,
  }
}
