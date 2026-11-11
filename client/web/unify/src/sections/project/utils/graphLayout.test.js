import { describe, expect, it } from 'vitest'
import { layOut, nodeHeight, routeKey } from './graphLayout'

const node = (id, kind, tier, name) => ({ id, kind, tier, name })

const NODES = [
  node('m1', 'module', 'data', 'Ticket'),
  node('m2', 'module', 'data', 'Customer'),
  node('p1', 'page', 'interfaces', 'Customers'),
  node('p2', 'page', 'interfaces', 'Tickets'),
  node('c1', 'chatbot', 'interfaces', 'Help chat'),
  node('a1', 'agent', 'logic', 'Triage'),
  node('t1', 'automation', 'logic', 'Draft a reply for each new ticket that comes in'),
]
const EDGES = [
  { source: 'p1', target: 'm2' },
  { source: 'p2', target: 'm1' },
  { source: 'm1', target: 'm2' },
  { source: 'c1', target: 'a1' },
  { source: 't1', target: 'm1' },
]

describe('layOut', () => {
  it('puts each tier in its own column, data first and interfaces last', () => {
    const { positions, columns } = layOut(NODES, EDGES)
    expect(columns.map(c => c.tier)).toEqual(['data', 'logic', 'interfaces'])
    expect(positions.m1.x).toBeLessThan(positions.a1.x)
    expect(positions.a1.x).toBeLessThan(positions.p1.x)
    expect(positions.m1.x).toBe(positions.m2.x)
  })

  it('gives the same places for the same graph in any input order', () => {
    const a = layOut(NODES, EDGES)
    const b = layOut([...NODES].reverse(), [...EDGES].reverse())
    expect(b.positions).toEqual(a.positions)
  })

  it('stacks a column without overlap, kinds in tier order', () => {
    const { positions } = layOut(NODES, EDGES)
    const col = NODES.filter(n => n.tier === 'interfaces').sort(
      (a, b) => positions[a.id].y - positions[b.id].y,
    )
    expect(col.map(n => n.kind)).toEqual(['page', 'page', 'chatbot'])
    for (let i = 1; i < col.length; i++)
      expect(positions[col[i].id].y).toBeGreaterThanOrEqual(
        positions[col[i - 1].id].y + nodeHeight(col[i - 1].name),
      )
  })

  it('orders a column to sit level with what it links to, against name order', () => {
    // By name the pages run Alpha, Zulu and the modules Apple, Zebra, which
    // would cross both links; linked pairs end up level instead.
    const nodes = [
      node('pa', 'page', 'interfaces', 'Alpha view'),
      node('pz', 'page', 'interfaces', 'Zulu view'),
      node('ma', 'module', 'data', 'Apple'),
      node('mz', 'module', 'data', 'Zebra'),
    ]
    const edges = [
      { source: 'pa', target: 'mz' },
      { source: 'pz', target: 'ma' },
    ]
    const { positions } = layOut(nodes, edges)
    expect(positions.pa.y < positions.pz.y).toBe(positions.mz.y < positions.ma.y)
  })

  it('makes a long name taller', () => {
    expect(nodeHeight('Draft a reply for each new ticket that comes in')).toBeGreaterThan(
      nodeHeight('Ticket'),
    )
  })

  it('routes a link that skips a column through a gap, never across a node', () => {
    // Tickets → Ticket skips the middle column, where three resources stand.
    const nodes = [
      node('p1', 'page', 'interfaces', 'Tickets'),
      node('p2', 'page', 'interfaces', 'Support dashboard'),
      node('a1', 'agent', 'logic', 'Support assistant'),
      node('t1', 'automation', 'logic', 'Draft a reply'),
      node('c1', 'chart', 'logic', 'Tickets by status'),
      node('m1', 'module', 'data', 'Ticket'),
    ]
    const edges = [
      { source: 'p1', target: 'm1' },
      { source: 'p2', target: 'c1' },
      { source: 'c1', target: 'm1' },
      { source: 't1', target: 'm1' },
    ]
    const { positions, routes } = layOut(nodes, edges)
    const route = routes[routeKey({ source: 'p1', target: 'm1' })]
    expect(route).toHaveLength(1)
    expect(route[0].x1).toBe(positions.a1.x)
    for (const n of nodes.filter(n => n.tier === 'logic')) {
      const top = positions[n.id].y
      const bottom = top + nodeHeight(n.name)
      expect(route[0].y < top || route[0].y > bottom).toBe(true)
    }
    // a link between neighbouring columns has no route
    expect(routes[routeKey({ source: 'c1', target: 'm1' })]).toBeUndefined()
  })

  it('keeps routed places the same in any input order', () => {
    const nodes = [
      node('p1', 'page', 'interfaces', 'Tickets'),
      node('a1', 'agent', 'logic', 'Support assistant'),
      node('m1', 'module', 'data', 'Ticket'),
      node('m2', 'module', 'data', 'Customer'),
    ]
    const edges = [
      { source: 'p1', target: 'm1' },
      { source: 'p1', target: 'm2' },
      { source: 'a1', target: 'm2' },
    ]
    const a = layOut(nodes, edges)
    const b = layOut([...nodes].reverse(), [...edges].reverse())
    expect(b.positions).toEqual(a.positions)
    expect(b.routes).toEqual(a.routes)
  })

  it('gives links within a column their own lane where they overlap, shorter inside', () => {
    // Support Desk's Data column: Ticket → Customer, Ticket message → Ticket.
    const nodes = [
      node('m1', 'module', 'data', 'Ticket'),
      node('m2', 'module', 'data', 'Customer'),
      node('m3', 'module', 'data', 'Knowledge base article'),
      node('m4', 'module', 'data', 'Ticket message'),
      node('p1', 'page', 'interfaces', 'Tickets'),
    ]
    const edges = [
      { source: 'm1', target: 'm2' },
      { source: 'm4', target: 'm1' },
      { source: 'p1', target: 'm1' },
    ]
    const { positions, lanes } = layOut(nodes, edges)
    const span = e => Math.abs(positions[e.source].y - positions[e.target].y)
    const [short, long] = edges.slice(0, 2).sort((a, b) => span(a) - span(b))
    expect(lanes[routeKey(short)]).toBe(0)
    expect(lanes[routeKey(long)]).toBe(1)
    // a link between columns takes no lane
    expect(lanes[routeKey(edges[2])]).toBeUndefined()
    // the same graph in any order gives the same lanes
    expect(layOut([...nodes].reverse(), [...edges].reverse()).lanes).toEqual(lanes)
  })

  it('reuses a lane for links within a column that do not overlap', () => {
    // nothing links out of the column, so it stays in name order: a, b, c, d
    const nodes = ['d', 'c', 'b', 'a'].map(id => node(id, 'module', 'data', id))
    const edges = [
      { source: 'a', target: 'b' },
      { source: 'c', target: 'd' },
    ]
    const { positions, lanes } = layOut(nodes, edges)
    expect(['a', 'b', 'c', 'd'].map(id => positions[id].y)).toEqual(
      ['a', 'b', 'c', 'd'].map(id => positions[id].y).sort((x, y) => x - y),
    )
    expect(lanes).toEqual({ [routeKey(edges[0])]: 0, [routeKey(edges[1])]: 0 })
  })
})
