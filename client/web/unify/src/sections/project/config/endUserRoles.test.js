import { describe, expect, it } from 'vitest'
import {
  endUserRoleNameTaken,
  heldBy,
  holderCount,
  newEndUserRolePayload,
  nextEndUserRoleNumber,
  sortEndUserRoles,
  toEndUserRole,
  updatedEndUserRolePayload,
} from './endUserRoles'

const raw = (extra = {}) => ({
  roleID: '10',
  name: 'End user',
  handle: 'proj_5_end_user',
  meta: { description: ' People who use the app ', context: { expr: '' } },
  labels: { a: '1' },
  createdAt: '2026-10-01T10:00:00Z',
  updatedAt: '2026-10-01T11:00:00Z',
  canUpdateRole: true,
  canDeleteRole: false,
  canManageMembersOnRole: true,
  ...extra,
})

describe('end-user roles', () => {
  it('reads a role payload with its holders and permission flags', () => {
    expect(toEndUserRole(raw(), [7, '8'])).toEqual({
      roleID: '10',
      name: 'End user',
      handle: 'proj_5_end_user',
      description: 'People who use the app',
      icon: '',
      color: '',
      meta: raw().meta,
      labels: { a: '1' },
      createdAt: '2026-10-01T10:00:00Z',
      updatedAt: '2026-10-01T11:00:00Z',
      canUpdate: true,
      canDelete: false,
      canManageMembers: true,
      userIDs: ['7', '8'],
      groupIDs: [],
    })
  })

  it('reads the groups holding a role apart from its people', () => {
    expect(toEndUserRole(raw({ memberGroupIDs: [30] }), [7]).groupIDs).toEqual(['30'])
  })

  it('orders roles by when they were made, then by ID', () => {
    const roles = [
      raw({ roleID: '3', createdAt: '2026-10-02T00:00:00Z' }),
      raw({ roleID: '2', createdAt: '2026-10-01T00:00:00Z' }),
      raw({ roleID: '1', createdAt: '2026-10-02T00:00:00Z' }),
    ]
    expect(sortEndUserRoles(roles).map(r => r.roleID)).toEqual(['2', '1', '3'])
  })

  it('numbers a new role past the names already taken, ignoring case', () => {
    const nameOf = n => `Role ${n}`
    expect(nextEndUserRoleNumber([], nameOf)).toBe(1)
    const roles = [raw({ roleID: '1', name: 'role 1' }), raw({ roleID: '2', name: 'Role 2' })]
    expect(nextEndUserRoleNumber(roles, nameOf)).toBe(3)
    expect(endUserRoleNameTaken(' ROLE 2 ', roles)).toBe(true)
    expect(endUserRoleNameTaken('Role 2', roles, '2')).toBe(false)
  })

  it('creates with a name and description only, leaving the handle to the server', () => {
    expect(
      newEndUserRolePayload({ projectID: 5, name: ' Auditor ', description: ' Reads ' }),
    ).toEqual({ projectID: '5', name: 'Auditor', meta: { description: 'Reads' } })
    expect(
      newEndUserRolePayload({ projectID: 5, name: 'Auditor', labels: { gdpr: '' } }).labels,
    ).toEqual({ gdpr: '' })
  })

  it('updates name and description and sends the rest back as it was', () => {
    const role = toEndUserRole(raw())
    expect(updatedEndUserRolePayload(role, { name: 'Customer ', description: 'Buys' })).toEqual({
      roleID: '10',
      name: 'Customer',
      handle: 'proj_5_end_user',
      meta: { description: 'Buys', context: { expr: '' } },
      labels: { a: '1' },
      updatedAt: '2026-10-01T11:00:00Z',
    })
  })

  it('stamps a never-updated role with its creation and an overwrite with nothing', () => {
    const fresh = toEndUserRole(raw({ updatedAt: undefined }))
    expect(updatedEndUserRolePayload(fresh, { name: 'A' }).updatedAt).toBe('2026-10-01T10:00:00Z')
    const role = toEndUserRole(raw())
    expect(updatedEndUserRolePayload(role, { name: 'A' }, { overwrite: true }).updatedAt).toBe(
      undefined,
    )
  })

  it('keeps a picked tile in the meta and drops a cleared one', () => {
    expect(
      newEndUserRolePayload({ projectID: 5, name: 'A', icon: 'pi pi-users', color: 'rose' }).meta,
    ).toEqual({ description: '', icon: 'pi pi-users', color: 'rose' })

    const role = toEndUserRole(
      raw({ meta: { description: '', icon: 'pi pi-users', color: 'rose' } }),
    )
    expect(role.icon).toBe('pi pi-users')
    expect(role.color).toBe('rose')
    const sent = JSON.parse(
      JSON.stringify(
        updatedEndUserRolePayload(role, { name: 'A', icon: 'pi pi-users', color: '' }),
      ),
    )
    expect(sent.meta).toEqual({ description: '', icon: 'pi pi-users' })
  })

  it('sends the labels picked in place of the stored ones', () => {
    const role = toEndUserRole(raw())
    expect(
      updatedEndUserRolePayload(role, { name: 'End user', labels: { gdpr: '', a: '1' } }).labels,
    ).toEqual({ gdpr: '', a: '1' })
  })

  it('words who holds a role', () => {
    expect(heldBy([])).toEqual({ key: 'nobody', values: {} })
    expect(heldBy(['Ana'])).toEqual({ key: 'heldByOne', values: { a: 'Ana' } })
    expect(heldBy(['Ana', 'Bo'])).toEqual({ key: 'heldByTwo', values: { a: 'Ana', b: 'Bo' } })
    expect(heldBy(['Ana', 'Bo', 'Cy', 'Di'])).toEqual({
      key: 'heldByMore',
      values: { a: 'Ana', b: 'Bo', count: 2 },
    })
  })

  it('counts each person once across roles', () => {
    expect(holderCount([{ userIDs: ['1', '2'] }, { userIDs: ['2', '3'] }, {}])).toBe(3)
  })
})
