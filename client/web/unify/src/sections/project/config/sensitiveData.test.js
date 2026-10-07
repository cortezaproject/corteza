import { describe, expect, it } from 'vitest'
import {
  blankEntry,
  blankLocation,
  categoryIcon,
  locationKindIcon,
  sensitiveDataFromApi,
  sensitiveDataMatches,
  sensitiveDataPayload,
  SD_STATUSES,
  sdTransitions,
  withValue,
} from './sensitiveData'

const raw = {
  projectSensitiveDataID: '4',
  name: 'Customer email',
  category: 'personal',
  level: 'confidential',
  status: 'active',
  ownerID: '8',
  updatedAt: '2026-09-01T10:00:00Z',
  meta: {
    subject: 'Customers',
    reviewedAt: '2026-09-02T00:00:00Z',
    locations: [
      { id: 'a', kind: 'database-field', place: 'Contact', field: 'email', region: 'eu-west-1' },
      { kind: 'Spreadsheet', place: 'Export' },
    ],
    roles: ['Support'],
    countries: ['IE'],
    deletion: 'anonymise',
  },
}

describe('sensitive data register', () => {
  // Meta fields travel flat in the request body; nothing is lost on the way.
  it('round-trips a row through the entry into the request body', () => {
    const entry = sensitiveDataFromApi(raw)
    const body = sensitiveDataPayload(entry)

    expect(body).toMatchObject({
      name: 'Customer email',
      level: 'confidential',
      ownerID: '8',
      subject: 'Customers',
      reviewedAt: '2026-09-02T00:00:00Z',
      roles: ['Support'],
      countries: ['IE'],
      deletion: 'anonymise',
      updatedAt: '2026-09-01T10:00:00Z',
    })
    expect(body.locations[0]).toEqual({
      id: 'a',
      kind: 'database-field',
      place: 'Contact',
      field: 'email',
      region: 'eu-west-1',
      persistence: '',
    })
    // A location written without an id gets one so rows stay addressable.
    expect(body.locations[1].id).toMatch(/^loc-/)
    expect(body.locations[1].kind).toBe('Spreadsheet')
  })

  it('sends a new entry without an owner, review date or updatedAt', () => {
    const body = sensitiveDataPayload({ ...blankEntry(), name: '  Card number ' })
    expect(body.name).toBe('Card number')
    expect(body.ownerID).toBe('0')
    expect(body).not.toHaveProperty('reviewedAt')
    expect(body).not.toHaveProperty('updatedAt')
  })

  it('keeps a stored value that is outside the vocabulary selectable', () => {
    expect(withValue(['a', 'b'], 'c')).toEqual(['a', 'b', 'c'])
    expect(withValue(['a', 'b'], 'a')).toEqual(['a', 'b'])
    expect(withValue(['a'], '')).toEqual(['a'])
  })

  it('starts a location with fresh ids', () => {
    expect(blankLocation().id).not.toBe(blankLocation().id)
  })
})

describe('sensitiveDataMatches', () => {
  const e = sensitiveDataFromApi(raw)

  it('filters by category, status and level together', () => {
    expect(sensitiveDataMatches(e)).toBe(true)
    expect(
      sensitiveDataMatches(e, { category: 'personal', status: 'active', level: 'confidential' }),
    ).toBe(true)
    expect(sensitiveDataMatches(e, { category: 'financial' })).toBe(false)
    expect(sensitiveDataMatches(e, { status: 'retired' })).toBe(false)
    expect(sensitiveDataMatches(e, { level: 'restricted' })).toBe(false)
  })

  it('searches the entry and every location place and field', () => {
    expect(sensitiveDataMatches(e, {}, 'customers')).toBe(true)
    expect(sensitiveDataMatches(e, {}, 'export')).toBe(true)
    expect(sensitiveDataMatches(e, {}, 'EMAIL')).toBe(true)
    expect(sensitiveDataMatches(e, {}, 'payroll')).toBe(false)
  })
})

describe('icons', () => {
  it('gives each category its icon, and an unknown one the register icon', () => {
    expect(categoryIcon('personal')).toBe('pi pi-user')
    expect(categoryIcon('Payroll')).toBe('pi pi-eye-slash')
    expect(categoryIcon('')).toBe('pi pi-eye-slash')
  })

  it('finds a location kind by key or by its label, else the marker', () => {
    expect(locationKindIcon('prompt')).toBe('pi pi-comment')
    expect(locationKindIcon('Prompt', k => (k === 'prompt' ? 'Prompt' : ''))).toBe('pi pi-comment')
    expect(locationKindIcon('Spreadsheet')).toBe('pi pi-map-marker')
  })
})

describe('sdTransitions', () => {
  it('moves forward one step from each status, the step first', () => {
    expect(sdTransitions('draft').map(t => t.to)).toEqual(['under-review'])
    expect(sdTransitions('under-review').map(t => t.to)).toEqual(['active', 'draft'])
    expect(sdTransitions('active').map(t => t.to)).toEqual(['retired', 'draft'])
    expect(sdTransitions('retired').map(t => t.to)).toEqual(['draft'])
  })

  it('only ever moves to a known status, never to the one it is in', () => {
    for (const s of SD_STATUSES)
      for (const t of sdTransitions(s)) {
        expect(SD_STATUSES).toContain(t.to)
        expect(t.to).not.toBe(s)
      }
  })

  it('treats an unknown status as a draft', () => {
    expect(sdTransitions('')).toEqual(sdTransitions('draft'))
  })
})
