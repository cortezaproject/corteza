import { afterEach, describe, expect, it } from 'vitest'
import {
  activityOf,
  COMPLIANCE,
  coverOf,
  deadlinesOf,
  gapsOf,
  rememberDeskMode,
  rememberedDeskMode,
  ringParts,
  ringStops,
  todoCount,
  totalsOf,
} from './compliance'

const NOW = Date.parse('2026-11-06T12:00:00Z')

const sub = (id, status, extra = {}) => ({
  id,
  status,
  coverage: { total: 10, filled: 10 },
  dueAt: null,
  createdAt: '2026-11-01T10:00:00Z',
  createdBy: '7',
  submittedAt: null,
  acknowledgedAt: null,
  ...extra,
})

describe('a regime ring', () => {
  const subs = [
    sub('a', 'ack'),
    sub('s', 'submitted'),
    sub('d', 'draft'),
    sub('u', 'auto'),
    sub('o', 'overdue'),
  ]

  it('counts the records by part, drafted holding auto and draft, empty parts left out', () => {
    expect(ringParts(subs).map(p => [p.key, p.count])).toEqual([
      ['ack', 1],
      ['submitted', 1],
      ['drafted', 2],
      ['overdue', 1],
    ])
  })

  it('splits the circle by share, in the parts’ order', () => {
    const stops = ringStops(subs).split(', ')
    expect(stops).toHaveLength(4)
    expect(stops[0]).toMatch(/ 0\.0deg 72\.0deg$/)
    expect(stops[2]).toMatch(/ 144\.0deg 288\.0deg$/)
    expect(stops[3]).toMatch(/ 288\.0deg 360\.0deg$/)
  })

  it('draws an empty regime as one neutral ring', () => {
    expect(ringStops([])).toMatch(/0deg 360deg$/)
  })

  it('has as its to-do the auto, draft and overdue records', () => {
    expect(todoCount(subs)).toBe(3)
    expect(todoCount([sub('r', 'review'), sub('a', 'ack')])).toBe(0)
  })
})

describe('coverage', () => {
  it('reads a record’s items, sourced and needing a person', () => {
    expect(coverOf(sub('x', 'draft', { coverage: { total: 11, filled: 5 } }))).toEqual({
      total: 11,
      filled: 5,
      gaps: 6,
      pct: 45,
    })
  })

  it('reads a record with no items as fully sourced', () => {
    expect(coverOf(sub('x', 'draft', { coverage: { total: 0, filled: 0 } })).pct).toBe(100)
  })

  it('totals records, items sourced and items needing a person', () => {
    const subs = [
      sub('a', 'submitted', { coverage: { total: 25, filled: 15 } }),
      sub('b', 'draft', { coverage: { total: 11, filled: 5 } }),
      sub('c', 'submitted', { coverage: { total: 7, filled: 5 } }),
    ]
    expect(totalsOf(subs)).toEqual({ records: 3, items: 43, sourced: 25, human: 18 })
  })

  it('lists the records with gaps, the most first', () => {
    const subs = [
      sub('two', 'draft', { coverage: { total: 10, filled: 8 } }),
      sub('none', 'draft'),
      sub('six', 'draft', { coverage: { total: 10, filled: 4 } }),
    ]
    expect(gapsOf(subs).map(s => s.id)).toEqual(['six', 'two'])
  })
})

describe('deadlines', () => {
  const subs = [
    sub('later', 'draft', { dueAt: '2026-12-01T00:00:00Z' }),
    sub('late-new', 'overdue', { dueAt: '2026-11-05T00:00:00Z' }),
    sub('soon', 'review', { dueAt: '2026-11-08T00:00:00Z' }),
    sub('late-old', 'overdue', { dueAt: '2026-10-01T00:00:00Z' }),
    sub('sent', 'submitted', { dueAt: '2026-11-07T00:00:00Z' }),
    sub('undated', 'draft'),
  ]

  it('puts the overdue first, longest overdue first, then what is owed, soonest first', () => {
    expect(deadlinesOf(subs, NOW).map(s => s.id)).toEqual(['late-old', 'late-new', 'soon', 'later'])
  })

  it('leaves out what went to the regulator and what carries no date', () => {
    const ids = deadlinesOf(subs, NOW).map(s => s.id)
    expect(ids).not.toContain('sent')
    expect(ids).not.toContain('undated')
  })
})

describe('activity', () => {
  it('lists each record generated, submitted and acknowledged, newest first', () => {
    const subs = [
      sub('a', 'ack', {
        createdAt: '2026-10-01T10:00:00Z',
        submittedAt: '2026-10-02T10:00:00Z',
        acknowledgedAt: '2026-10-05T10:00:00Z',
      }),
      sub('b', 'draft', { createdAt: '2026-10-04T10:00:00Z', createdBy: '9' }),
    ]
    expect(activityOf(subs).map(e => [e.sub.id, e.kind, e.actorID])).toEqual([
      ['a', 'ack', ''],
      ['b', 'generated', '9'],
      ['a', 'submitted', ''],
      ['a', 'generated', '7'],
    ])
  })

  it('keeps the newest few', () => {
    const subs = Array.from({ length: 10 }, (_, i) =>
      sub(String(i), 'draft', { createdAt: `2026-10-${String(i + 10)}T10:00:00Z` }),
    )
    expect(activityOf(subs, 3).map(e => e.sub.id)).toEqual(['9', '8', '7'])
  })
})

describe('the menu', () => {
  it('opens on the overview, then the regimes, then the insights', () => {
    expect(COMPLIANCE.sections.map(s => `${s.group}.${s.key}`)).toEqual([
      'compliance.overview',
      'regimes.euAiAct',
      'regimes.iso42001',
      'regimes.uk',
      'regimes.gdpr',
      'insights.deadlines',
      'insights.gaps',
    ])
  })
})

describe('the remembered desk mode', () => {
  afterEach(() => window.localStorage.clear())

  it('is the Service desk until another is picked', () => {
    expect(rememberedDeskMode()).toBe('service')
  })

  it('is the last one picked', () => {
    rememberDeskMode('compliance')
    expect(rememberedDeskMode()).toBe('compliance')
    rememberDeskMode('service')
    expect(rememberedDeskMode()).toBe('service')
  })

  it('ignores a mode the desk does not have', () => {
    rememberDeskMode('compliance')
    rememberDeskMode('bogus')
    expect(rememberedDeskMode()).toBe('compliance')
  })
})
