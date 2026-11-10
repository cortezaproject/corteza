import { TIER_KINDS, TIERS } from '../config/resourceGraph'

// The dependency map's layout: one column per tier that has nodes, left to
// right in TIERS order; within a column, kinds stack in TIER_KINDS order and
// each kind's nodes are ordered to sit level with what they link to, so lines
// cross less. The same nodes and links always give the same places.

export const NODE_WIDTH = 210
export const COLUMN_GAP = 96
export const ROW_GAP = 12

// A node's height for its name, which wraps beside a 32px tile.
export const nodeHeight = (name = '') =>
  Math.max(44, 20 + Math.ceil(Math.max(1, name.length * 7) / (NODE_WIDTH - 60)) * 17)

const SWEEPS = 4

const kindRank = (tier, kind) => {
  const at = TIER_KINDS[tier]?.indexOf(kind)
  return at === undefined || at < 0 ? 99 : at
}

const byNameThenId = (a, b) =>
  (a.all ? 0 : 1) - (b.all ? 0 : 1) || a.label.localeCompare(b.label) || a.id.localeCompare(b.id)

// `nodes` carry { id, kind, tier, all? }, `label(node)` the text its height is
// measured by. Returns { positions: { [id]: { x, y } }, columns: [{ tier, x }],
// width, height }.
export function layOut(nodes, edges, { label = n => n.name || '' } = {}) {
  const tiers = TIERS.filter(t => nodes.some(n => n.tier === t))
  const items = nodes.map(n => ({ ...n, label: label(n) }))
  const columns = tiers.map(tier =>
    items
      .filter(n => n.tier === tier)
      .sort((a, b) => kindRank(tier, a.kind) - kindRank(tier, b.kind) || byNameThenId(a, b)),
  )

  const links = new Map(items.map(n => [n.id, []]))
  for (const e of edges) {
    if (!links.has(e.source) || !links.has(e.target)) continue
    links.get(e.source).push(e.target)
    links.get(e.target).push(e.source)
  }

  // A node's place in its column as a fraction, so columns of different
  // lengths compare.
  const place = new Map()
  const measure = () =>
    columns.forEach(col => col.forEach((n, i) => place.set(n.id, (i + 0.5) / col.length)))
  measure()

  const reorder = col => {
    const tier = col[0]?.tier
    const bary = new Map(
      col.map(n => {
        const others = links.get(n.id).filter(id => !col.some(m => m.id === id))
        const at = others.length
          ? others.reduce((sum, id) => sum + place.get(id), 0) / others.length
          : place.get(n.id)
        return [n.id, at]
      }),
    )
    col.sort(
      (a, b) =>
        kindRank(tier, a.kind) - kindRank(tier, b.kind) ||
        bary.get(a.id) - bary.get(b.id) ||
        byNameThenId(a, b),
    )
    col.forEach((n, i) => place.set(n.id, (i + 0.5) / col.length))
  }

  for (let sweep = 0; sweep < SWEEPS; sweep++) {
    const order = sweep % 2 ? [...columns].reverse() : columns
    order.forEach(reorder)
  }

  const positions = {}
  let height = 0
  columns.forEach((col, c) => {
    let y = 0
    for (const n of col) {
      positions[n.id] = { x: c * (NODE_WIDTH + COLUMN_GAP), y }
      y += nodeHeight(n.label) + ROW_GAP
    }
    height = Math.max(height, y - ROW_GAP)
  })

  return {
    positions,
    columns: tiers.map((tier, c) => ({ tier, x: c * (NODE_WIDTH + COLUMN_GAP) })),
    width: tiers.length * (NODE_WIDTH + COLUMN_GAP) - COLUMN_GAP,
    height,
  }
}
