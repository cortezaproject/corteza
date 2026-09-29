import { describe, expect, it } from 'vitest'
import { blankFilter, clearKeys, filterChips } from './registerFilters'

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

  it('clears only the named keys', () => {
    const filter = { kind: 'pdf', severity: ['harm-high'] }
    expect(clearKeys(specs, filter, ['severity'])).toEqual({ kind: 'pdf', severity: [] })
    expect(clearKeys(specs, filter, ['kind', 'severity'])).toEqual(blankFilter(specs))
  })
})
