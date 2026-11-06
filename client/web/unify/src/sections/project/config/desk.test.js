import { describe, expect, it } from 'vitest'
import { deskQuery, deskTabs, inTab, monthLabel, monthsFrom, personQuery, viewQuery } from './desk'

describe('deskQuery', () => {
  it('filters to the version shown, a type and whose work it is when given', () => {
    expect(deskQuery({ projectID: '7', type: 'incident' })).toEqual({
      projectID: '7',
      versionID: '7',
      type: 'incident',
    })
    expect(deskQuery({ projectID: '7', person: personQuery('my', 'U1') })).toEqual({
      projectID: '7',
      versionID: '7',
      workerID: 'U1',
    })
  })
})

describe('personQuery', () => {
  it('lists what one watches in Watching and what one works everywhere else', () => {
    expect(personQuery('watching', 'U1')).toEqual({ watcherID: 'U1' })
    expect(personQuery('my', 'U1')).toEqual({ workerID: 'U1' })
    expect(personQuery('my', '')).toEqual({})
  })
})

describe('desk tabs', () => {
  const open = { status: 'new', assigneeID: '' }
  const taken = { status: 'in_progress', assigneeID: 'U1' }
  const done = { status: 'resolved', assigneeID: 'U1' }

  it('shows unassigned ones in a category, never in a work view', () => {
    expect(deskTabs(false)).toEqual(['open', 'unassigned', 'resolved'])
    expect(deskTabs(true)).toEqual(['open', 'resolved'])
  })

  it('puts each request in the tabs it belongs to', () => {
    expect([open, taken, done].filter(r => inTab('open', r))).toEqual([open, taken])
    expect([open, taken, done].filter(r => inTab('unassigned', r))).toEqual([open])
    expect([open, taken, done].filter(r => inTab('resolved', r))).toEqual([done])
  })
})

describe('queue review months', () => {
  it('runs from the current month across a year end', () => {
    expect(monthsFrom(new Date(2026, 10, 28), 3)).toEqual(['2026-11', '2026-12', '2027-01'])
  })

  it('words a stored month and nothing for none', () => {
    expect(monthLabel('2026-12', 'en-GB')).toBe('Dec 2026')
    expect(monthLabel('', 'en-GB')).toBe('')
  })
})

describe('the About to breach view', () => {
  it("lists everybody's open requests near their breach, with no resolved tab", () => {
    expect(personQuery('nearBreach', '7')).toEqual({})
    expect(personQuery('board', '7')).toEqual({})
    expect(viewQuery('nearBreach')).toMatchObject({ slaHot: true })
    expect(viewQuery('my')).toEqual({})
    expect(deskTabs(false, true)).toEqual(['open', 'unassigned'])
  })
})

describe('the Triage view', () => {
  it("lists everybody's open requests awaiting triage", () => {
    expect(personQuery('triage', '7')).toEqual({})
    expect(viewQuery('triage')).toEqual({
      untriaged: true,
      status: ['new', 'assigned', 'in_progress', 'waiting_customer', 'waiting_third_party'],
    })
  })
})
