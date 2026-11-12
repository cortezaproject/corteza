import { describe, expect, it } from 'vitest'
import {
  dependencyGraph,
  drawnGraph,
  linkCounts,
  neighbours,
  openNode,
  problemCount,
  openTarget,
  sectionKinds,
  sectionShowsAccess,
} from './resourceGraph'

describe('dependencyGraph', () => {
  it('keeps the kinds it can draw and the links between them', () => {
    const g = dependencyGraph({
      nodes: [
        { id: 1, kind: 'module', name: 'Notifications' },
        { id: 2, kind: 'user', name: 'Niall' },
        { id: 3, kind: 'template', name: 'mail' },
      ],
      edges: [
        { sourceID: 2, targetID: 1, reason: 'role-rbac' },
        { sourceID: 3, targetID: 1, reason: 'step-argument' },
      ],
    })
    expect(g.nodes.map(n => [n.id, n.kind, n.hue, n.tier])).toEqual([
      ['1', 'module', 'indigo', 'data'],
      ['2', 'user', 'emerald', 'access'],
    ])
    expect(g.edges).toEqual([{ source: '2', target: '1', reasons: ['role-rbac'], wildcard: false }])
  })

  it('reads an empty graph as empty', () => {
    expect(dependencyGraph(null)).toEqual({ nodes: [], edges: [] })
  })

  it('keeps every reason, the wildcard mark, and drops a link to itself', () => {
    const g = dependencyGraph({
      nodes: [
        { id: 1, kind: 'module', name: 'Ticket' },
        { id: 5, kind: 'automation', name: 'Draft' },
      ],
      edges: [
        {
          sourceID: 5,
          targetID: 1,
          reason: 'trigger-module',
          reasons: ['trigger-module', 'step-argument'],
        },
        { sourceID: 1, targetID: 1, reason: 'module-field-ref', reasons: ['module-field-ref'] },
        { sourceID: 1, targetID: 5, reason: 'x', reasons: ['x'], wildcard: true },
      ],
    })
    expect(g.edges).toEqual([
      { source: '5', target: '1', reasons: ['trigger-module', 'step-argument'], wildcard: false },
      { source: '1', target: '5', reasons: ['x'], wildcard: true },
    ])
  })

  it('hangs broken and run-time links on the node that holds them', () => {
    const g = dependencyGraph({
      nodes: [{ id: 5, kind: 'automation', name: 'Draft' }],
      missing: [
        {
          sourceID: 5,
          kind: 'corteza::compose:module',
          targetIdent: 'ghost',
          reason: 'trigger-module',
        },
      ],
      warnings: [{ sourceID: 5, kind: 'corteza::system:agent', reason: 'step-argument' }],
    })
    expect(g.nodes[0].problems).toEqual([
      {
        type: 'missing',
        kind: 'corteza::compose:module',
        target: 'ghost',
        reason: 'trigger-module',
      },
      { type: 'runtime', kind: 'corteza::system:agent', reason: 'step-argument' },
    ])
  })
})

const GRAPH = dependencyGraph({
  nodes: [
    { id: 1, kind: 'module', name: 'Ticket' },
    { id: 2, kind: 'module', name: 'Customer' },
    { id: 3, kind: 'page', name: 'Tickets' },
    { id: 4, kind: 'agent', name: 'Triage' },
    { id: 10, kind: 'role', name: 'Support agent' },
    { id: 20, kind: 'user', name: 'Sam' },
  ],
  edges: [
    { sourceID: 3, targetID: 1, reasons: ['page-module'] },
    { sourceID: 1, targetID: 2, reasons: ['module-field-ref'] },
    { sourceID: 4, targetID: 1, reasons: ['agent-namespace'], wildcard: true },
    { sourceID: 4, targetID: 2, reasons: ['agent-namespace'], wildcard: true },
    { sourceID: 10, targetID: 1, reasons: ['role-rbac'], wildcard: true },
    { sourceID: 20, targetID: 10, reasons: ['user-role'] },
  ],
})

describe('neighbours', () => {
  it('lists what a node uses and what uses it, by name, with reasons', () => {
    const { uses, usedBy } = neighbours(GRAPH, '1')
    expect(uses.map(u => [u.node.name, u.reasons])).toEqual([['Customer', ['module-field-ref']]])
    expect(usedBy.map(u => [u.node.name, u.reasons, u.wildcard])).toEqual([
      ['Support agent', ['role-rbac'], true],
      ['Tickets', ['page-module'], false],
      ['Triage', ['agent-namespace'], true],
    ])
  })
})

describe('drawnGraph', () => {
  it('leaves the access layer out unless it is on', () => {
    expect(drawnGraph(GRAPH).nodes.map(n => n.kind)).not.toContain('role')
    expect(drawnGraph(GRAPH).edges.some(e => e.source === '10' || e.target === '10')).toBe(false)
    expect(drawnGraph(GRAPH, { access: true }).nodes.map(n => n.id)).toEqual(
      expect.arrayContaining(['10', '20']),
    )
  })

  it('draws a wildcard fan to two or more nodes of a kind as one link to "all"', () => {
    const { nodes, edges } = drawnGraph(GRAPH, { access: true })
    expect(nodes.filter(n => n.all).map(n => [n.id, n.kind])).toEqual([['all:module', 'module']])
    expect(edges.filter(e => e.source === '4')).toEqual([
      { source: '4', target: 'all:module', reasons: ['agent-namespace'], wildcard: true },
    ])
    // a single wildcard link stays a link to its node
    expect(edges.filter(e => e.source === '10')).toEqual([
      { source: '10', target: '1', reasons: ['role-rbac'], wildcard: true },
    ])
  })
})

describe('problemCount', () => {
  it("counts every node's problems, an empty graph none", () => {
    const g = dependencyGraph({
      nodes: [
        { id: '1', kind: 'module', name: 'Ticket' },
        { id: '2', kind: 'role', name: 'Agent' },
      ],
      missing: [
        { sourceID: '1', kind: 'module', targetID: '9', reason: 'module-field-ref' },
        { sourceID: '2', kind: 'page', targetID: '8', reason: 'role-rbac' },
      ],
      warnings: [{ sourceID: '1', kind: 'connection', reason: 'runtime' }],
    })
    expect(problemCount(g)).toBe(3)
    expect(problemCount({ nodes: [] })).toBe(0)
    expect(problemCount(null)).toBe(0)
  })
})

describe('sections and opening', () => {
  it('picks out the kinds a section is about, and the access layer for access sections', () => {
    expect(sectionKinds('dataLayer')).toEqual(['module'])
    expect(sectionKinds('clients')).toEqual([])
    expect(sectionShowsAccess('users')).toBe(true)
    expect(sectionShowsAccess('dataLayer')).toBe(false)
  })

  it('finds the node of the resource open in a section', () => {
    expect(openNode('dataLayer', { panel: '5' })).toBe('5')
    expect(openNode('pages', { page: '7' })).toBe('7')
    expect(openNode('pages', { panel: '7' })).toBe(null)
    expect(openNode('connections', { panel: '3' })).toBe(null)
    expect(openNode('dataLayer', {})).toBe(null)
  })

  it('opens a node in its section panel or its own editor', () => {
    expect(openTarget({ kind: 'module', id: '1' }, 9).to).toEqual({
      name: 'project.stage',
      params: { projectId: '9', stage: 'build', section: 'dataLayer' },
      query: { panel: '1' },
    })
    expect(openTarget({ kind: 'page', id: '3' }, 9).to.query).toEqual({ page: '3' })
    expect(openTarget({ kind: 'connection', id: '7' }, 9).to.query).toEqual({})
    expect(openTarget({ kind: 'automation', id: '5' }, 9)).toEqual({
      to: { name: 'taq.builder-edit', params: { id: '5' } },
    })
    expect(openTarget({ kind: 'agent', id: '4' }, 9).newTab).toBe(true)
  })
})

describe('linkCounts', () => {
  it('counts each node’s links out and in', () => {
    const counts = linkCounts([
      { source: 'page', target: 'chart' },
      { source: 'page', target: 'module' },
      { source: 'chart', target: 'module' },
    ])
    expect(counts.get('page')).toEqual({ uses: 2, usedBy: 0 })
    expect(counts.get('chart')).toEqual({ uses: 1, usedBy: 1 })
    expect(counts.get('module')).toEqual({ uses: 0, usedBy: 2 })
  })

  it('leaves out nodes without links', () => {
    expect(linkCounts([{ source: 'a', target: 'b' }]).has('c')).toBe(false)
    expect(linkCounts([]).size).toBe(0)
  })
})
