import { describe, expect, it } from 'vitest'
import {
  groupOfUser,
  newUserGroupPayload,
  nextUserGroupNumber,
  roleHolderIDs,
  rolesGivenBy,
  sortUserGroups,
  toUserGroup,
  updatedUserGroupPayload,
} from './userGroups'
import { holderCount } from './endUserRoles'

const raw = (extra = {}) => ({
  userGroupID: 30,
  handle: 'pg_hiring',
  meta: { short: 'Hiring team', description: ' Recruiters ' },
  config: { path: [{ selfID: '1' }] },
  labels: { a: '1' },
  createdAt: '2026-10-01T10:00:00Z',
  updatedAt: '2026-10-01T11:00:00Z',
  canUpdateUserGroup: true,
  canDeleteUserGroup: false,
  canManageMembersOnUserGroup: true,
  ...extra,
})

describe('user groups', () => {
  it('reads a group payload with its members and permission flags', () => {
    expect(toUserGroup(raw(), [7, '8'])).toMatchObject({
      userGroupID: '30',
      name: 'Hiring team',
      description: 'Recruiters',
      canUpdate: true,
      canDelete: false,
      canManageMembers: true,
      memberIDs: ['7', '8'],
    })
  })

  it('names a group by its handle when it has no name', () => {
    expect(toUserGroup(raw({ meta: {} })).name).toBe('pg_hiring')
  })

  it('orders groups by when they were made', () => {
    const gg = [raw({ userGroupID: 2, createdAt: '2026-10-02' }), raw({ userGroupID: 1 })]
    expect(sortUserGroups(gg).map(g => g.userGroupID)).toEqual([1, 2])
  })

  it('sends a new group with its project, name and description', () => {
    expect(newUserGroupPayload({ projectID: 5, name: ' Team ', description: ' d ' })).toEqual({
      projectID: '5',
      meta: { short: 'Team', description: 'd' },
    })
  })

  it('sends an edit back with the handle and its place in the org tree untouched', () => {
    const g = toUserGroup(raw())
    expect(updatedUserGroupPayload(g, { name: 'Renamed', description: '' })).toEqual({
      userGroupID: '30',
      handle: 'pg_hiring',
      config: { path: [{ selfID: '1' }] },
      meta: { short: 'Renamed', description: '' },
      labels: { a: '1' },
      updatedAt: '2026-10-01T11:00:00Z',
    })
  })

  it('numbers a new group past the names taken', () => {
    const gg = [toUserGroup(raw({ meta: { short: 'New group 1' } }))]
    expect(nextUserGroupNumber(gg, n => `New group ${n}`)).toBe(2)
  })

  describe('with roles', () => {
    const groups = [
      { userGroupID: 'g1', memberIDs: ['7', '9'] },
      { userGroupID: 'g2', memberIDs: ['4'] },
    ]
    const roles = [
      { roleID: 'r1', userIDs: ['7', '3'], groupIDs: ['g1'] },
      { roleID: 'r2', userIDs: [], groupIDs: [] },
    ]

    it('lists the roles a group gives', () => {
      expect(rolesGivenBy(roles, 'g1').map(r => r.roleID)).toEqual(['r1'])
      expect(rolesGivenBy(roles, 'g2')).toEqual([])
    })

    it('finds the group a person is in', () => {
      expect(groupOfUser(groups, 4).userGroupID).toBe('g2')
      expect(groupOfUser(groups, 5)).toBeNull()
    })

    it('counts a role held through a group once per person', () => {
      expect(roleHolderIDs(roles[0], groups).sort()).toEqual(['3', '7', '9'])
      expect(holderCount(roles, groups)).toBe(3)
      expect(holderCount(roles)).toBe(2)
    })
  })
})
