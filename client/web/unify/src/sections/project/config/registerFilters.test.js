import { describe, expect, it } from 'vitest'
import {
  blankFilter,
  clearKeys,
  dayOf,
  filterChips,
  statusFilter,
  textMatches,
} from './registerFilters'

const specs = [
  {
    key: 'kind',
    label: 'Format',
    options: [
      { value: 'text', label: 'Text' },
      { value: 'pdf', label: 'PDF' },
    ],
  },
  {
    key: 'severity',
    label: 'Rating',
    multiple: true,
    options: [
      { value: 'harm-high', label: 'High', count: 2 },
      { value: 'benefit-medium', label: 'Moderate', count: 1 },
    ],
  },
]

describe('register filters', () => {
  it('starts every filter unset', () => {
    expect(blankFilter(specs)).toEqual({ kind: '', severity: [] })
  })

  it('makes a chip per set filter, labelled by its options', () => {
    expect(filterChips(specs, { kind: '', severity: [] })).toEqual([])
    expect(filterChips(specs, { kind: 'pdf', severity: ['harm-high', 'benefit-medium'] })).toEqual([
      { key: 'kind', label: 'Format', value: 'PDF' },
      { key: 'severity', label: 'Rating', value: 'High, Moderate' },
    ])
  })

  it('shows a value no option holds as it is', () => {
    expect(filterChips(specs, { kind: 'docx', severity: [] })[0].value).toBe('docx')
  })

  it('chips a date spec through its format', () => {
    const dates = [{ key: 'from', label: 'Sent from', date: true, format: v => `on ${v}` }]
    expect(filterChips(dates, { from: '2026-10-01' })).toEqual([
      { key: 'from', label: 'Sent from', value: 'on 2026-10-01' },
    ])
    expect(dayOf(new Date(2026, 0, 5, 23, 30))).toBe('2026-01-05')
  })

  it('clears only the named keys', () => {
    const filter = { kind: 'pdf', severity: ['harm-high'] }
    expect(clearKeys(specs, filter, ['severity'])).toEqual({ kind: 'pdf', severity: [] })
    expect(clearKeys(specs, filter, ['kind', 'severity'])).toEqual(blankFilter(specs))
  })
})

describe('textMatches', () => {
  it('matches any part, ignoring case and blanks', () => {
    expect(textMatches('grant', 'Grants help', '')).toBe(true)
    expect(textMatches('  HELP ', null, 'grants help')).toBe(true)
    expect(textMatches('review', 'Grants help', 'Answers questions')).toBe(false)
  })

  it('matches everything on a blank query', () => {
    expect(textMatches('', 'anything')).toBe(true)
    expect(textMatches('   ')).toBe(true)
  })
})

describe('statusFilter', () => {
  const items = [{ s: 'inactive' }, { s: 'active' }, { s: 'active' }]
  const spec = statusFilter({
    label: 'Status',
    all: 'All statuses',
    items,
    statusOf: i => i.s,
    labelOf: s => s.toUpperCase(),
    order: ['active', 'inactive'],
  })

  it('offers each held status once, counted, in the given order', () => {
    expect(spec).toEqual({
      key: 'status',
      label: 'Status',
      all: 'All statuses',
      options: [
        { value: 'active', label: 'ACTIVE', count: 2 },
        { value: 'inactive', label: 'INACTIVE', count: 1 },
      ],
    })
  })

  it('offers nothing for an empty register', () => {
    expect(
      statusFilter({ label: '', all: '', items: [], statusOf: i => i, labelOf: s => s }).options,
    ).toEqual([])
  })
})
