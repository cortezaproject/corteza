import { describe, expect, it } from 'vitest'
import {
  blankEntry,
  blankLocation,
  sensitiveDataFromApi,
  sensitiveDataPayload,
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
