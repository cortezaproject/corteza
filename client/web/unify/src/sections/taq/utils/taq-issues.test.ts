import { describe, expect, it } from 'vitest'

import { placeIssues } from '@/sections/taq/utils/taq-issues'

const nodes = [
  { id: 'n-trigger', type: 'trigger', position: { x: 0, y: 0 }, data: { triggerID: '101' } },
  { id: 'n-step', type: 'step', position: { x: 0, y: 0 }, data: { stepID: '1' } },
  { id: 'n-other', type: 'step', position: { x: 0, y: 0 }, data: { stepID: '2' } },
] as never

const ref = (resource: string, id: string) => ({
  type: 'resourceRef',
  parameters: { resource, id },
})

describe('placeIssues', () => {
  it('puts each issue on the trigger or step it is about', () => {
    const { all, byNode } = placeIssues(
      [
        {
          code: 'trigger.constraintRequired',
          message: 'needs a namespace',
          details: [ref('trigger', '101')],
        },
        {
          code: 'function.unknown',
          message: 'unknown function',
          details: [
            {
              type: 'missingReference',
              parameters: { refKind: 'function', ref: 'x', stepID: '1' },
            },
          ],
        },
        {
          code: 'step.invalid',
          message: 'step could not be prepared',
          details: [ref('step', '1')],
        },
        {
          code: 'graph.cycle',
          message: 'cycle detected',
          details: [{ type: 'cycle', parameters: { stepIDs: ['2', '1'] } }],
        },
      ],
      nodes,
    )

    expect(Object.keys(byNode).sort()).toEqual(['n-other', 'n-step', 'n-trigger'])
    expect(byNode['n-step'].map(i => i.message)).toEqual([
      'unknown function',
      'step could not be prepared',
    ])
    expect(all.map(p => p.nodeId)).toEqual(['n-trigger', 'n-step', 'n-step', 'n-other'])
  })

  it('leaves graph-wide issues and ones naming nothing on the canvas without a node', () => {
    const { all, byNode } = placeIssues(
      [
        { code: 'graph.noEntry', message: 'no entry steps' },
        { code: 'path.empty', message: 'path is empty', details: [ref('path', '0')] },
        {
          code: 'path.unknownChild',
          message: 'unknown child step 9',
          details: [{ type: 'missingReference', parameters: { ref: '9' } }],
        },
        { code: 'trigger.unknown', message: 'unknown trigger', details: [ref('trigger', '999')] },
      ],
      nodes,
    )

    expect(byNode).toEqual({})
    expect(all.map(p => p.nodeId)).toEqual([null, null, null, null])
  })

  it('skips an issue without a message, as the TAQ list does', () => {
    expect(placeIssues([{ code: 'x', message: '' }], nodes).all).toEqual([])
    expect(placeIssues(undefined, nodes).all).toEqual([])
  })
})
