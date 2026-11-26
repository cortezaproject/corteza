import { describe, expect, it, vi } from 'vitest'
import { readRoles, readUsers } from './readByIDs'

const user = id => ({ userID: id, name: `User ${id}` })

describe('readUsers', () => {
  it('reads many people in one list request, in the order asked', async () => {
    const userList = vi.fn(async ({ userID }) => ({ set: [...userID].reverse().map(user) }))
    const userRead = vi.fn()

    const out = await readUsers({ userList, userRead }, ['3', '1', '2', '1'])

    expect(out.map(u => u.userID)).toEqual(['3', '1', '2'])
    expect(userList).toHaveBeenCalledTimes(1)
    expect(userList).toHaveBeenCalledWith({
      userID: ['3', '1', '2'],
      incSuspended: true,
      incDeleted: true,
      limit: 3,
    })
    expect(userRead).not.toHaveBeenCalled()
  })

  it('reads by ID the people the list leaves out, and drops the ones nobody may read', async () => {
    const userList = vi.fn(async () => ({ set: [user('1')] }))
    const userRead = vi.fn(async ({ userID }) => {
      if (userID === '3') throw new Error('not allowed')
      return user(userID)
    })

    const out = await readUsers({ userList, userRead }, ['1', '2', '3'])

    expect(out.map(u => u.userID)).toEqual(['1', '2'])
    expect(userRead.mock.calls.map(c => c[0].userID)).toEqual(['2', '3'])
  })

  it('falls back to reading each person when the list is refused', async () => {
    const userList = vi.fn(async () => {
      throw new Error('not allowed to search users')
    })
    const userRead = vi.fn(async ({ userID }) => user(userID))

    const out = await readUsers({ userList, userRead }, ['1', '2'])

    expect(out.map(u => u.userID)).toEqual(['1', '2'])
  })

  it('asks in hundreds and for nothing when there is nobody', async () => {
    const userList = vi.fn(async ({ userID }) => ({ set: userID.map(user) }))
    const ids = Array.from({ length: 250 }, (_, i) => String(i + 1))

    expect(await readUsers({ userList }, ids)).toHaveLength(250)
    expect(userList.mock.calls.map(c => c[0].userID.length)).toEqual([100, 100, 50])

    userList.mockClear()
    expect(await readUsers({ userList }, ['', '0'])).toEqual([])
    expect(userList).not.toHaveBeenCalled()
  })
})

describe('readRoles', () => {
  it('reads roles in one list request, archived and deleted ones included', async () => {
    const roleList = vi.fn(async ({ roleID }) => ({ set: roleID.map(id => ({ roleID: id })) }))

    const out = await readRoles({ roleList, roleRead: vi.fn() }, ['7', '8'])

    expect(out.map(r => r.roleID)).toEqual(['7', '8'])
    expect(roleList).toHaveBeenCalledWith({ roleID: ['7', '8'], deleted: 1, archived: 1, limit: 2 })
  })
})
