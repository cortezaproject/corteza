import { describe, expect, it } from 'vitest'
import {
  allDecided,
  automaticDecisions,
  changeSummary,
  groupChanges,
  lostData,
  mappingsFor,
  needsCare,
  newFieldsOf,
  otherConfigChanges,
  waitingOn,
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

  it('counts the configuration changes the plan does not compare', () => {
    const log = [
      { resource: 'corteza::compose:module/1/2', action: 'update' },
      { resource: 'corteza::system:project-policy/3', action: 'update' },
      { resource: 'corteza::system:project/4', action: 'updateGates' },
      { resource: 'corteza::system:project/4', action: 'raiseGateRequest' },
      { resource: 'corteza::system:project/4', action: 'createRevision' },
    ]
    expect(otherConfigChanges(log).map(e => e.action)).toEqual(['update', 'updateGates'])
  })

  it('counts the changes of a draft with its configuration changes', () => {
    const log = [
      { resource: 'corteza::system:project-policy/3', action: 'update' },
      { resource: 'corteza::system:project/4', action: 'raiseGateRequest' },
    ]
    expect(changeSummary(plan, log)).toEqual({ first: false, count: 7, atLeast: false })
    expect(changeSummary({ changes: [] }, log)).toMatchObject({ count: 1 })
    expect(changeSummary(plan, log, { page: 2 })).toMatchObject({ count: 7, atLeast: true })
    expect(changeSummary(plan, log, { first: true })).toEqual({
      first: true,
      count: 0,
      atLeast: false,
    })
  })

  it('says what going live waits on, the right to publish first', () => {
    const gates = [{ state: 'signed' }, { state: 'sent-back' }, { state: 'not-requested' }]
    const base = { canPublish: true, decided: true, ready: false, gates }
    expect(waitingOn(base)).toEqual({ reason: 'gates', count: 2 })
    expect(waitingOn({ ...base, gatesHidden: true })).toEqual({ reason: 'approval', count: 0 })
    expect(waitingOn({ ...base, decided: false })).toEqual({ reason: 'data', count: 0 })
    expect(waitingOn({ ...base, canPublish: false, decided: false })).toEqual({
      reason: 'noRight',
      count: 0,
    })
    expect(waitingOn({ ...base, ready: true })).toEqual({ reason: '', count: 0 })
  })
})
