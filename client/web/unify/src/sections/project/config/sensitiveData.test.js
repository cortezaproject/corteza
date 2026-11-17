import { describe, expect, it } from 'vitest'
import {
  blankEntry,
  blankLocation,
  categoryIcon,
  entriesInSystem,
  fieldSensitivity,
  isFieldLocation,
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
      moduleID: '',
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

  it('finds a location kind by key or by its label, else the unknown glyph', () => {
    expect(locationKindIcon('prompt')).toBe('pi pi-pencil')
    expect(locationKindIcon('Prompt', k => (k === 'prompt' ? 'Prompt' : ''))).toBe('pi pi-pencil')
    expect(locationKindIcon('Spreadsheet')).toBe('pi pi-question-circle')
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

describe('fieldSensitivity', () => {
  const module = { name: 'Student', handle: 'student' }
  const field = { name: 'dateOfBirth', label: 'Date of birth' }
  const at = (place, path, kind = 'database-field') => ({ kind, place, field: path })
  const entry = (id, level, ...locations) => ({ ...blankEntry(), id, level, locations })

  it('matches a database field by module name or handle and the path leaf', () => {
    expect(isFieldLocation(at('Student', 'student.dateOfBirth'), module, field)).toBe(true)
    expect(isFieldLocation(at('student', 'date_of_birth'), module, field)).toBe(true)
    expect(isFieldLocation(at('Student', 'Date of birth', 'Database field'), module, field)).toBe(
      true,
    )
    expect(isFieldLocation(at('Teacher', 'dateOfBirth'), module, field)).toBe(false)
    expect(isFieldLocation(at('Student', 'email'), module, field)).toBe(false)
    expect(isFieldLocation(at('Student', 'dateOfBirth', 'log'), module, field)).toBe(false)
    expect(isFieldLocation(at('', ''), module, field)).toBe(false)
    expect(isFieldLocation(at('Student module', 'dateOfBirth'), module, field)).toBe(true)
    expect(isFieldLocation(at('Student', 'name / date_of_birth'), module, field)).toBe(true)
    expect(isFieldLocation(at('Student', 'name, email'), module, field)).toBe(false)
  })

  it('matches a picked field by module id and field name, whatever the names say', () => {
    const picked = {
      kind: 'database-field',
      place: 'Old name',
      moduleID: '42',
      field: 'dateOfBirth',
    }
    const renamed = { name: 'Pupil', handle: 'pupil', moduleID: '42' }
    expect(isFieldLocation(picked, renamed, field)).toBe(true)
    expect(isFieldLocation(picked, { ...renamed, moduleID: '43' }, field)).toBe(false)
    expect(isFieldLocation(picked, { id: '42', name: 'Pupil' }, field)).toBe(true)
    expect(isFieldLocation(picked, renamed, { name: 'email', label: 'Date of birth' })).toBe(false)
  })

  it('takes the most sensitive entry listing the field, or none', () => {
    const entries = [
      entry('1', 'internal', at('Student', 'dateOfBirth')),
      entry('2', 'restricted', at('Student', 'student.dateOfBirth')),
      entry('3', 'confidential', at('Student', 'dateOfBirth')),
      entry('4', 'restricted', at('Student', 'email')),
    ]
    expect(fieldSensitivity(entries, module, field).id).toBe('2')
    expect(fieldSensitivity(entries, module, { name: 'name', label: 'Name' })).toBe(null)
  })
})

describe('entriesInSystem', () => {
  const at = (kind, place, extra = {}) => ({ kind, place, field: '', ...extra })
  const entry = (id, ...locations) => ({ ...blankEntry(), id, locations })
  const entries = [
    entry('picked', at('database-field', 'Old name', { moduleID: '7', field: 'email' })),
    entry('typed', at('database-field', 'Ticket module', { field: 'body' })),
    entry('prompt', at('prompt', 'Triage assistant')),
    entry('elsewhere', at('database-field', 'Invoice', { moduleID: '9' }), at('log', 'Nginx')),
  ]

  it('keeps the entries located in the system modules, agents and connections', () => {
    const system = {
      modules: [
        { id: '7', name: 'Customer', handle: 'customer' },
        { id: '8', name: 'Ticket', handle: 'ticket' },
      ],
      names: ['Triage assistant'],
    }
    expect(entriesInSystem(entries, system).map(e => e.id)).toEqual(['picked', 'typed', 'prompt'])
  })

  it('keeps none for a system with no components', () => {
    expect(entriesInSystem(entries)).toEqual([])
  })
})
