import { describe, it, expect } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia } from 'pinia'
import CInputUser from './CInputUser.vue'

// A picker limited to some users — a project's members — offers exactly them,
// read one by one: a member may read the people they work with, but the server
// refuses them a search of everyone.
const mountUser = (props = {}) => {
  const searches: Record<string, unknown>[] = []
  const reads: string[] = []
  const api = {
    userListCancellable: (params: Record<string, unknown>) => {
      searches.push(params)
      const set = ['1', '2', '3'].map(userID => ({ userID, name: `User ${userID}` }))
      return { response: async () => ({ set, filter: {} }), cancel: () => {} }
    },
    userRead: async ({ userID }: { userID: string }) => {
      reads.push(userID)
      return { userID, name: `User ${userID}` }
    },
  }
  const w = mount(CInputUser, {
    props,
    global: { plugins: [createPinia()], provide: { $SystemAPI: api } },
  })
  return { w, searches, reads }
}

const select = (w: ReturnType<typeof mountUser>['w']) => w.findComponent({ name: 'Select' })
const optionIDs = (w: ReturnType<typeof mountUser>['w']) =>
  (select(w).props('options') as { userID: string }[]).map(o => o.userID)

describe('CInputUser users', () => {
  it('offers only the given users, read without a search', async () => {
    const { w, searches, reads } = mountUser({ users: ['2', '3'] })
    await flushPromises()
    expect(searches).toHaveLength(0)
    expect(reads).toEqual(expect.arrayContaining(['2', '3']))
    expect(optionIDs(w)).toEqual(['2', '3'])
  })

  it('does not search as the person types', async () => {
    const { w, searches } = mountUser({ users: ['2'] })
    await flushPromises()
    select(w).vm.$emit('filter', { value: 'User' })
    await new Promise(r => setTimeout(r, 350))
    await flushPromises()
    expect(searches).toHaveLength(0)
  })

  it('offers nobody for an empty list, keeping the picked user', async () => {
    const { w, searches } = mountUser({ users: [], modelValue: '7' })
    await flushPromises()
    expect(searches).toHaveLength(0)
    expect(optionIDs(w)).toEqual(['7'])
  })

  it('searches everyone when not given', async () => {
    const { w, searches } = mountUser()
    await flushPromises()
    expect(searches.length).toBeGreaterThan(0)
    expect(optionIDs(w)).toEqual(['1', '2', '3'])
  })
})
