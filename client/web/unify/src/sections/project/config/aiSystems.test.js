import { describe, expect, it } from 'vitest'
import {
  aiSystemFromApi,
  aiSystemMatches,
  aiSystemPayload,
  aiSystemSnapshot,
  aiSystemStage,
  blankAiSystem,
  componentCount,
  entryChanges,
  entryKeys,
  entryRef,
  hasAgent,
  knowledgeBaseFromApi,
  knowledgeBasesOf,
  parseEntry,
  pickableNodes,
  systemsUsingModules,
} from './aiSystems'

const row = {
  projectAiSystemID: '11',
  handle: 'reply',
  riskClass: 'limited',
  meta: {
    icon: 'pi pi-shield',
    color: 'teal',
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
      icon: 'pi pi-shield',
      color: 'teal',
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

  it('offers only the kinds a system can hold, and counts only those as components', () => {
    const nodes = pickableNodes({
      nodes: [
        { id: '20', kind: 'module', name: 'Ticket' },
        { id: '30', kind: 'agent', name: 'Triage' },
        { id: '40', kind: 'role', name: 'Agent role' },
        { id: '50', kind: 'connection', name: 'Gmail', external: true },
        { id: '70', kind: 'knowledge-base', name: 'Help' },
      ],
    })
    expect(nodes.map(n => n.kind)).toEqual(['module', 'agent'])
    expect(
      componentCount([
        'corteza::system:agent/30',
        'corteza::compose:module/9/20',
        'corteza::system:knowledge-base/70',
        'x',
      ]),
    ).toBe(2)
  })

  it('derives the knowledge bases from the modules a system includes', () => {
    const help = knowledgeBaseFromApi({
      knowledgeBaseID: '70',
      title: 'Help centre',
      context: { namespaces: [{ namespaceID: '9', moduleIDs: ['20', '21'] }] },
    })
    const desk = knowledgeBaseFromApi({ knowledgeBaseID: '71', handle: 'desk', context: null })
    expect(help).toEqual({ id: '70', name: 'Help centre', moduleIDs: ['20', '21'] })
    expect(desk).toEqual({ id: '71', name: 'desk', moduleIDs: [] })
    const entries = ['corteza::compose:module/9/20', 'corteza::system:knowledge-base/71']
    expect(knowledgeBasesOf(entries, [help, desk])).toEqual([{ ...help, modules: ['20'] }])
    expect(knowledgeBasesOf(['corteza::system:agent/30'], [help, desk])).toEqual([])
  })
})

describe('systemsUsingModules', () => {
  it('finds the systems built on any of the modules', () => {
    const triage = {
      id: '1',
      entries: ['corteza::compose:module/9/20', 'corteza::system:agent/30'],
    }
    const desk = { id: '2', entries: ['corteza::compose:module/21'] }
    const bare = { id: '3', entries: ['corteza::system:agent/30'] }
    expect(systemsUsingModules([triage, desk, bare], ['20', '21']).map(s => s.id)).toEqual([
      '1',
      '2',
    ])
    expect(systemsUsingModules([triage, desk, bare], ['22'])).toEqual([])
    expect(systemsUsingModules([triage], [])).toEqual([])
  })
})
