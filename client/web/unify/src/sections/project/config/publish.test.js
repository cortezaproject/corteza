import { describe, expect, it } from 'vitest'
import {
  allDecided,
  automaticDecisions,
  groupChanges,
  lostData,
  mappingsFor,
  needsCare,
  newFieldsOf,
} from './publish'

const plan = {
  risk: 'dangerous',
  changes: [
    { op: 'added', kind: 'page', name: 'Tickets' },
    {
      op: 'removed',
      kind: 'field',
      module: 'ticket',
      name: 'phone',
      risk: 'dangerous',
      records: 3,
    },
    { op: 'added', kind: 'field', module: 'ticket', name: 'phoneNumber', risk: 'safe' },
    {
      op: 'changed',
      kind: 'field',
      module: 'ticket',
      name: 'due',
      detail: 'String → DateTime',
      risk: 'dangerous',
    },
    { op: 'removed', kind: 'module', name: 'Old', risk: 'dangerous', records: 2 },
    { op: 'added', kind: 'agent', name: 'Helper' },
  ],
  suggestedMappings: [
    {
      module: 'ticket',
      fields: [
        { sourceField: 'title', targetField: 'title', op: 'copy' },
        { sourceField: 'due', targetField: 'due', op: 'cast', onError: 'null' },
        { targetField: 'phoneNumber', op: 'default', value: '' },
      ],
    },
  ],
}

describe('publish plan', () => {
  it('groups changes by console section', () => {
    expect(groupChanges(plan.changes).map(g => [g.key, g.changes.length])).toEqual([
      ['build.pages', 1],
      ['build.dataLayer', 4],
      ['build.agents', 1],
    ])
    expect(needsCare(plan.changes)).toHaveLength(3)
  })

  it('asks only about data whose destination is gone', () => {
    expect(lostData(plan.changes).map(c => c.name)).toEqual(['phone', 'Old'])
    expect(newFieldsOf(plan, 'ticket')).toEqual(['phoneNumber'])
    expect(automaticDecisions(plan).map(d => d.op)).toEqual(['copy', 'cast', 'default'])
  })

  it('is decided once every lost field and module has an answer', () => {
    expect(allDecided(plan, {})).toBe(false)
    expect(allDecided(plan, { 'ticket.phone': 'phoneNumber' })).toBe(false)
    expect(allDecided(plan, { 'ticket.phone': 'phoneNumber', Old: 'drop' })).toBe(true)
    expect(allDecided(plan, { 'ticket.phone': 'drop', Old: 'drop' })).toBe(true)
  })

  it('carries a removed field into the new one it was given', () => {
    const [m] = mappingsFor(plan, { 'ticket.phone': 'phoneNumber', Old: 'drop' })
    expect(m.fields.find(f => f.targetField === 'phoneNumber')).toEqual({
      sourceField: 'phone',
      targetField: 'phoneNumber',
      op: 'copy',
    })
    expect(m.fields.find(f => f.targetField === 'due').op).toBe('cast')

    const [kept] = mappingsFor(plan, { 'ticket.phone': 'drop' })
    expect(kept.fields.find(f => f.targetField === 'phoneNumber').op).toBe('default')
  })
})
