import { describe, expect, it } from 'vitest'
import { ALL_VERSIONS, deskQuery, deskTabs, inTab, versionFilter, versionOptions } from './desk'

const v = (id, label, state) => ({ id, label, state })

describe('versionOptions', () => {
  it('lists Current, the draft, the archived versions newest first, then all', () => {
    const versions = [v('3', 'v3', 'draft'), v('2', 'v2', 'active'), v('1', 'v1', 'archive')]
    expect(versionOptions(versions, versions[1])).toEqual([
      { value: '2', kind: 'current', version: 'v2' },
      { value: '3', kind: 'draft', version: 'v3' },
      { value: '1', kind: 'archived', version: 'v1' },
      { value: ALL_VERSIONS, kind: 'all', version: '' },
    ])
  })

  it('names the draft Current while nothing is published', () => {
    const versions = [v('1', 'v1', 'draft')]
    expect(versionOptions(versions, versions[0]).map(o => o.kind)).toEqual(['current', 'all'])
  })
})

describe('deskQuery', () => {
  it('filters by the version picked, or by none for all of them', () => {
    expect(deskQuery({ projectID: '7', version: '2', type: 'incident' })).toEqual({
      projectID: '7',
      versionID: '2',
      type: 'incident',
    })
    expect(deskQuery({ projectID: '7', version: ALL_VERSIONS, assigneeID: 'U1' })).toEqual({
      projectID: '7',
      assigneeID: 'U1',
    })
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

describe('versionFilter', () => {
  it('keeps rows to the version picked, or to none for all of them', () => {
    expect(versionFilter('2')).toBe('2')
    expect(versionFilter(ALL_VERSIONS)).toBe('')
  })
})
