import { describe, expect, it } from 'vitest'
import {
  aiSystemFromApi,
  aiSystemMatches,
  aiSystemPayload,
  aiSystemSnapshot,
  aiSystemStage,
  blankAiSystem,
  entryChanges,
  entryKeys,
  entryRef,
  hasAgent,
  knowledgeBaseIDs,
  orphanEntries,
  parseEntry,
  pickableNodes,
} from './aiSystems'

const row = {
  projectAiSystemID: '11',
  handle: 'reply',
  riskClass: 'limited',
  meta: {
    short: 'Ticket reply assistant',
    description: 'd',
    intendedPurpose: 'Drafts replies for an agent to review.',
    expectedEndUsers: 'Support agents',
  },
  entries: [
    { resourceRef: 'corteza::system:agent/30' },
    { resourceRef: 'corteza::compose:module/9/20' },
  ],
}

describe('AI system records', () => {
  it('round-trips a row through the record and back to a payload', () => {
    const s = aiSystemFromApi(row)
    expect(s).toMatchObject({
      id: '11',
      name: 'Ticket reply assistant',
      intendedPurpose: 'Drafts replies for an agent to review.',
      expectedEndUsers: 'Support agents',
      riskClass: 'limited',
      entries: ['corteza::system:agent/30', 'corteza::compose:module/9/20'],
    })
    expect(aiSystemPayload(s)).toEqual({
      handle: 'reply',
      name: 'Ticket reply assistant',
      description: 'd',
      intendedPurpose: 'Drafts replies for an agent to review.',
      expectedEndUsers: 'Support agents',
      riskClass: 'limited',
    })
  })

  it('sends the oversight and transparency points once one is recorded', () => {
    const s = aiSystemFromApi({ ...row, meta: { ...row.meta, oversight: { who: 'Duty officer' } } })
    expect(s.oversight).toEqual({ who: 'Duty officer' })
    expect(s.transparency).toEqual({})
    expect(aiSystemPayload(s)).toMatchObject({ oversight: { who: 'Duty officer' } })
    expect(aiSystemPayload(s)).not.toHaveProperty('transparency')
    expect(
      aiSystemPayload({ ...s, oversight: { who: ' ' }, transparency: { logs: 'Daily' } }),
    ).toMatchObject({ transparency: { logs: 'Daily' } })
    expect(aiSystemPayload({ ...s, oversight: { who: ' ' } })).not.toHaveProperty('oversight')
  })

  it('is a draft until it has an intended purpose', () => {
    expect(aiSystemStage(blankAiSystem())).toBe('draft')
    expect(aiSystemStage({ ...blankAiSystem(), intendedPurpose: '  ' })).toBe('draft')
    expect(aiSystemStage(aiSystemFromApi(row))).toBe('defined')
  })

  it('knows whether an agent is included', () => {
    expect(hasAgent(aiSystemFromApi(row))).toBe(true)
    expect(hasAgent({ ...blankAiSystem(), entries: ['corteza::compose:module/20'] })).toBe(false)
  })

  it('snapshots entries regardless of their order', () => {
    const s = aiSystemFromApi(row)
    expect(aiSystemSnapshot(s)).toBe(aiSystemSnapshot({ ...s, entries: [...s.entries].reverse() }))
    expect(aiSystemSnapshot(s)).not.toBe(aiSystemSnapshot({ ...s, entries: [] }))
  })

  it('searches name, purpose and end users', () => {
    const s = aiSystemFromApi(row)
    expect(aiSystemMatches(s, 'reply')).toBe(true)
    expect(aiSystemMatches(s, 'support agents')).toBe(true)
    expect(aiSystemMatches(s, 'payroll')).toBe(false)
  })
})

describe('AI system entries', () => {
  it('names a graph node as "<type>/<id>" and reads both spellings back', () => {
    expect(entryRef({ kind: 'module', id: '20' })).toBe('corteza::compose:module/20')
    expect(parseEntry('corteza::compose:module/20')).toEqual({ kind: 'module', id: '20' })
    expect(parseEntry('corteza::compose:module/9/20')).toEqual({ kind: 'module', id: '20' })
    expect(parseEntry('corteza::system:role/5')).toBeNull()
    expect(parseEntry('nonsense')).toBeNull()
  })

  it('keys entries like the graph nodes they name', () => {
    expect([...entryKeys(aiSystemFromApi(row).entries)]).toEqual(['agent:30', 'module:20'])
  })

  it('works out what to add and remove', () => {
    expect(entryChanges(['a', 'b'], ['b', 'c'])).toEqual({ add: ['c'], remove: ['a'] })
  })

  it('offers only the kinds a system can hold, and finds entries the graph lacks', () => {
    const nodes = pickableNodes({
      nodes: [
        { id: '20', kind: 'module', name: 'Ticket' },
        { id: '30', kind: 'agent', name: 'Triage' },
        { id: '40', kind: 'role', name: 'Agent role' },
        { id: '50', kind: 'connection', name: 'Gmail', external: true },
      ],
    })
    expect(nodes.map(n => n.kind)).toEqual(['module', 'agent'])
    expect(
      orphanEntries(
        [
          'corteza::system:agent/30',
          'corteza::system:chatbot/99',
          'corteza::system:knowledge-base/70',
          'x',
        ],
        nodes,
      ),
    ).toEqual(['corteza::system:chatbot/99', 'x'])
  })

  it('lists the knowledge bases apart from the picked resources', () => {
    expect(
      knowledgeBaseIDs(['corteza::system:knowledge-base/70', 'corteza::system:agent/30']),
    ).toEqual(['70'])
    expect(pickableNodes({ nodes: [{ id: '70', kind: 'knowledge-base', name: 'Help' }] })).toEqual(
      [],
    )
  })
})
