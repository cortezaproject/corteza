import { describe, expect, it } from 'vitest'
import { dependencyGraph } from './resourceGraph'

describe('dependencyGraph', () => {
  it('keeps the kinds it can draw and the links between them', () => {
    const g = dependencyGraph({
      nodes: [
        { id: 1, kind: 'module', name: 'Notifications' },
        { id: 2, kind: 'user', name: 'Niall' },
        { id: 3, kind: 'template', name: 'mail' },
      ],
      edges: [
        { sourceID: 2, targetID: 1 },
        { sourceID: 3, targetID: 1 },
      ],
    })
    expect(g.nodes.map(n => [n.id, n.kind, n.hue])).toEqual([
      ['1', 'module', 'indigo'],
      ['2', 'user', 'emerald'],
    ])
    expect(g.edges).toEqual([{ source: '2', target: '1' }])
  })

  it('reads an empty graph as empty', () => {
    expect(dependencyGraph(null)).toEqual({ nodes: [], edges: [] })
  })
})
