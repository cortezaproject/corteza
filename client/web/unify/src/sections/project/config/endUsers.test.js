import { describe, expect, it } from 'vitest'
import {
  acceptedByUser,
  addFormReady,
  endUsersOf,
  isEmail,
  newEndUserPayload,
  roleChanges,
} from './endUsers'

const roles = [
  { roleID: '1', name: 'End user', userIDs: ['7', '8'] },
  { roleID: '2', name: 'Field agent', userIDs: ['8'] },
  { roleID: '3', name: 'Nobody', userIDs: [] },
]

const users = {
  7: { name: 'zoe', email: 'zoe@x.io' },
  8: { name: 'Ada', email: 'ada@x.io' },
}

describe('end-users', () => {
  it('lists each holder once, by name, with the roles they hold and their acceptance', () => {
    const got = endUsersOf(
      roles,
      id => users[id],
      id => (id === '8' ? '2026-10-01T10:00:00Z' : ''),
    )
    expect(got).toEqual([
      {
        id: '8',
        name: 'Ada',
        email: 'ada@x.io',
        roles: [
          { roleID: '1', name: 'End user' },
          { roleID: '2', name: 'Field agent' },
        ],
        acceptedAt: '2026-10-01T10:00:00Z',
      },
      {
        id: '7',
        name: 'zoe',
        email: 'zoe@x.io',
        roles: [{ roleID: '1', name: 'End user' }],
        acceptedAt: '',
      },
    ])
  })

  it('names an unknown holder by ID', () => {
    expect(endUsersOf([{ roleID: '1', name: 'R', userIDs: [9] }], () => null)[0]).toMatchObject({
      id: '9',
      name: '9',
      email: '',
    })
  })

  it('works out the roles to give and take away', () => {
    expect(roleChanges(['1', '2'], ['2', '3'])).toEqual({ add: ['3'], remove: ['1'] })
    expect(roleChanges(['1'], ['1'])).toEqual({ add: [], remove: [] })
    expect(roleChanges(['1', 2], [])).toEqual({ add: [], remove: ['1', '2'] })
  })

  it('knows an email address', () => {
    expect(isEmail(' ada@company.com ')).toBe(true)
    expect(isEmail('ada@company')).toBe(false)
    expect(isEmail('ada company.com')).toBe(false)
    expect(isEmail('')).toBe(false)
  })

  it('is ready to add once someone is picked or named, with a role', () => {
    expect(addFormReady({ tab: 'existing', user: { id: '1' }, roleIDs: ['1'] })).toBe(true)
    expect(addFormReady({ tab: 'existing', user: null, roleIDs: ['1'] })).toBe(false)
    expect(addFormReady({ tab: 'existing', user: { id: '1' }, roleIDs: [] })).toBe(false)
    expect(addFormReady({ tab: 'new', name: 'Ada', email: 'a@b.co', roleIDs: ['1'] })).toBe(true)
    expect(addFormReady({ tab: 'new', name: ' ', email: 'a@b.co', roleIDs: ['1'] })).toBe(false)
    expect(addFormReady({ tab: 'new', name: 'Ada', email: 'a@b', roleIDs: ['1'] })).toBe(false)
  })

  it('sends a new user trimmed, with string role IDs', () => {
    expect(
      newEndUserPayload(5, {
        name: ' Ada ',
        email: ' ada@x.io ',
        roleIDs: [1, '2'],
        privacyAccepted: 1,
      }),
    ).toEqual({
      projectID: '5',
      name: 'Ada',
      email: 'ada@x.io',
      roleIDs: ['1', '2'],
      privacyNoticeAccepted: true,
    })
  })

  it('keys accepted notices by user, leaving cleared ones out', () => {
    expect(
      acceptedByUser([
        { userID: 7, acceptedAt: '2026-10-01T10:00:00Z' },
        { userID: 8, acceptedAt: null },
      ]),
    ).toEqual({ 7: '2026-10-01T10:00:00Z' })
  })
})
