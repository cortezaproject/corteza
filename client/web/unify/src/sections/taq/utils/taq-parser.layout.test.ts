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
