import { describe, it, expect } from 'vitest'
import { namesRead, triggerReads } from './trigger-reads'

// The Run dialog requires a trigger value only when a step reads it

const trigger = (id: string, ref: string) => ({ id, type: 'trigger', data: { ref, label: ref } })
const step = (id: string, label: string, args: any[]) => ({
  id,
  type: 'step',
  data: { ref: id, label, arguments: args },
})

describe('namesRead', () => {
  it('reads top-level names and skips string literals and member names', () => {
    expect([...namesRead('record.values.status == "oldRecord" && module.name')]).toEqual([
      'record',
      'module',
    ])
    expect([...namesRead('{"status": "triaged"}')]).toEqual([])
    expect([...namesRead('')]).toEqual([])
  })
})

describe('triggerReads', () => {
  const nodes = [
    trigger('t1', 'trigger_1'),
    trigger('t2', 'trigger_2'),
    step('s1', 'Update record', [
      { argumentName: 'record', expr: 'record.recordID' },
      { argumentName: 'values', expr: '{"note": "oldRecord changed"}' },
    ]),
    step('s2', 'Send email', [
      { argumentName: 'to', scope: 'global', source: 'oldRecord' },
      { argumentName: 'subject', scope: 'step_9', expr: 'module.name' },
    ]),
    step('s3', 'Other lane', [{ argumentName: 'x', scope: 'trigger_2', expr: 'namespace' }]),
  ]
  const edges = [
    { source: 't1', target: 's1' },
    { source: 's1', target: 's2', data: { condition: { args: [{ symbol: 'module.handle' }] } } },
    { source: 't2', target: 's3' },
  ]

  it('lists what the steps on a trigger lane read, by step label', () => {
    const reads = triggerReads(nodes, edges, 'trigger_1')
    expect(reads.get('record')).toEqual(['Update record'])
    expect(reads.get('oldRecord')).toEqual(['Send email'])
    expect(reads.get('module')).toEqual(['Update record'])
  })

  it('leaves out reads from another scope and from another trigger lane', () => {
    const reads = triggerReads(nodes, edges, 'trigger_1')
    expect(reads.has('namespace')).toBe(false)
    expect(triggerReads(nodes, edges, 'trigger_2').get('namespace')).toEqual(['Other lane'])
  })

  it('reads nothing for an unknown trigger', () => {
    expect(triggerReads(nodes, edges, 'nope').size).toBe(0)
  })
})
