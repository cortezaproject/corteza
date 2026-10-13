import { describe, expect, it, vi } from 'vitest'
import { groupLabel, useGroupNames } from './groupNames'

const group = (userGroupID, short) => ({ userGroupID, meta: { short } })

describe('useGroupNames', () => {
  it('fetches only the groups it does not know, once, deleted ones included', async () => {
    const api = { userGroupList: vi.fn(async () => ({ set: [group('2', 'Two')] })) }
    const { names, remember, resolve } = useGroupNames(api)

    remember([group('1', 'One')])
    await resolve(['1', '2', '2', '0', ''])
    await resolve(['2'])

    expect(api.userGroupList).toHaveBeenCalledTimes(1)
    expect(api.userGroupList).toHaveBeenCalledWith({ userGroupID: ['2'], deleted: '1', limit: 1 })
    expect({ ...names }).toEqual({ 1: 'One', 2: 'Two' })
  })

  it('names a group by short name, then handle, then ID', () => {
    expect(groupLabel({ userGroupID: '1', meta: { short: 'S' }, handle: 'h' })).toBe('S')
    expect(groupLabel({ userGroupID: '1', handle: 'h' })).toBe('h')
    expect(groupLabel({ userGroupID: '1' })).toBe('1')
  })
})
