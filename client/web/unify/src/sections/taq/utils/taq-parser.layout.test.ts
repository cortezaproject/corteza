import { describe, expect, it } from 'vitest'
import type { Edge, Node } from '@vue-flow/core'

import { NODE_DIMENSIONS } from './flow-constants'
import { applyDagreLayout } from './taq-parser'

// Ranks are spaced by each node's rendered height, so a node whose name wraps
// onto more lines never crowds the one below it.

const node = (id: string, type = 'step'): Node => ({ id, type, position: { x: 0, y: 0 }, data: {} })

const chain = {
  nodes: [node('trigger_1', 'trigger'), node('step_2'), node('step_3')],
  edges: [
    { id: 'a', source: 'trigger_1', target: 'step_2' },
    { id: 'b', source: 'step_2', target: 'step_3' },
  ] as Edge[],
}

const top = (state: ReturnType<typeof applyDagreLayout>, id: string) =>
  state.nodes.find(n => n.id === id)!.position.y

describe('applyDagreLayout', () => {
  it('keeps the default gap between ranks when no height was measured', () => {
    const laid = applyDagreLayout(chain)
    const gap = top(laid, 'step_3') - (top(laid, 'step_2') + NODE_DIMENSIONS.HEIGHT)
    expect(gap).toBe(NODE_DIMENSIONS.VERTICAL_SEP)
  })

  it('keeps that gap below a node taller than the default', () => {
    const laid = applyDagreLayout(chain, { step_2: 180 })
    const gap = top(laid, 'step_3') - (top(laid, 'step_2') + 180)
    expect(gap).toBe(NODE_DIMENSIONS.VERTICAL_SEP)
  })
})

// A branch's or iterator's edges drop below it before they turn; from the turn
// to each child is the same gap as between two steps.

const fork = (type: string) => ({
  nodes: [node('trigger_1', 'trigger'), node('fork_2', type), node('step_3'), node('end_4', 'end')],
  edges: [
    { id: 'a', source: 'trigger_1', target: 'fork_2' },
    { id: 'b', source: 'fork_2', target: 'step_3' },
    { id: 'c', source: 'fork_2', target: 'end_4' },
  ] as Edge[],
})

describe('applyDagreLayout below a fork', () => {
  for (const type of ['branch', 'iterator']) {
    it(`keeps a step's gap from the ${type}'s turn to each child`, () => {
      const laid = applyDagreLayout(fork(type))
      const turn = top(laid, 'fork_2') + NODE_DIMENSIONS.HEIGHT + NODE_DIMENSIONS.FORK_DROP
      expect(top(laid, 'step_3') - turn).toBe(NODE_DIMENSIONS.VERTICAL_SEP)
      expect(top(laid, 'end_4') - turn).toBe(NODE_DIMENSIONS.VERTICAL_SEP)
    })
  }

  it('keeps that gap below a fork taller than the default', () => {
    const laid = applyDagreLayout(fork('branch'), { fork_2: 160 })
    const turn = top(laid, 'fork_2') + 160 + NODE_DIMENSIONS.FORK_DROP
    expect(top(laid, 'step_3') - turn).toBe(NODE_DIMENSIONS.VERTICAL_SEP)
    expect(top(laid, 'end_4') - turn).toBe(NODE_DIMENSIONS.VERTICAL_SEP)
  })

  it("keeps the gap above the fork a step's gap", () => {
    const laid = applyDagreLayout(fork('branch'))
    const gap = top(laid, 'fork_2') - (top(laid, 'trigger_1') + NODE_DIMENSIONS.HEIGHT)
    expect(gap).toBe(NODE_DIMENSIONS.VERTICAL_SEP)
  })
})

// Where several triggers' lanes meet, the join and its + sit in a drop of their
// own: the node they lead into, and everything after it, moves down by it.

describe('applyDagreLayout with several triggers', () => {
  const joined = {
    nodes: [
      node('trigger_1', 'trigger'),
      node('trigger_4', 'trigger'),
      node('step_2'),
      node('step_3'),
    ],
    edges: [
      { id: 'a', source: 'trigger_1', target: 'step_2' },
      { id: 'b', source: 'trigger_4', target: 'step_2' },
      { id: 'c', source: 'step_2', target: 'step_3' },
    ] as Edge[],
  }

  it('leaves room for the join above the node the lanes lead into', () => {
    const laid = applyDagreLayout(joined)
    const gap = top(laid, 'step_2') - (top(laid, 'trigger_1') + NODE_DIMENSIONS.HEIGHT)
    expect(gap).toBe(NODE_DIMENSIONS.VERTICAL_SEP + NODE_DIMENSIONS.JOIN_DROP)
  })

  it('keeps the usual gap below the join', () => {
    const laid = applyDagreLayout(joined)
    const gap = top(laid, 'step_3') - (top(laid, 'step_2') + NODE_DIMENSIONS.HEIGHT)
    expect(gap).toBe(NODE_DIMENSIONS.VERTICAL_SEP)
  })
})

describe('applyDagreLayout with a step for one trigger', () => {
  it('keeps every trigger in the top row', () => {
    const laid = applyDagreLayout({
      nodes: [
        node('trigger_1', 'trigger'),
        node('trigger_4', 'trigger'),
        node('step_5'),
        node('step_2'),
      ],
      edges: [
        { id: 'a', source: 'trigger_1', target: 'step_2' },
        { id: 'b', source: 'trigger_4', target: 'step_5' },
        { id: 'c', source: 'step_5', target: 'step_2' },
      ] as Edge[],
    })
    expect(top(laid, 'trigger_1')).toBe(top(laid, 'trigger_4'))
  })
})
