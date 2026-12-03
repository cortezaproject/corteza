import { describe, it, expect } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia } from 'pinia'
import CInputUser from './CInputUser.vue'

// A picked user the reader may not read shows as "Someone you cannot see"
// (general.hiddenPerson; the test bundle has no messages, so the key), never
// as their ID.
const HIDDEN = '525303349674049537'

const mountUser = (props = {}) => {
  const api = {
    userListCancellable: () => ({
      response: async () => ({ set: [{ userID: '1', name: 'User 1' }], filter: {} }),
      cancel: () => {},
    }),
    userRead: async ({ userID }: { userID: string }) => {
      if (userID === HIDDEN) throw new Error('not allowed to read this user')
      return { userID, name: `User ${userID}` }
    },
    userList: async () => {
      throw new Error('not allowed to list or search users')
    },
  }
  return mount(CInputUser, {
    props,
    global: { plugins: [createPinia()], provide: { $SystemAPI: api } },
  })
}

const options = (w: ReturnType<typeof mountUser>, name: string) =>
  w.findComponent({ name }).props('options') as {
    userID: string
    label: string
    hidden?: boolean
  }[]

describe('CInputUser with a picked user the reader may not read', () => {
  it('names them as hidden in a given list, not by ID', async () => {
    const w = mountUser({ users: ['1'], modelValue: HIDDEN })
    await flushPromises()
    const picked = options(w, 'Select').find(o => o.userID === HIDDEN)
    expect(picked).toMatchObject({ label: 'general.hiddenPerson', hidden: true })
    expect(w.text()).not.toContain(HIDDEN)
    expect(w.text()).toContain('general.hiddenPerson')
  })

  it('names them as hidden when everyone is searched', async () => {
    const w = mountUser({ modelValue: HIDDEN })
    await flushPromises()
    expect(options(w, 'Select').find(o => o.userID === HIDDEN)?.hidden).toBe(true)
    expect(w.text()).not.toContain(HIDDEN)
  })

  it('names them as hidden among several picked', async () => {
    const w = mountUser({ multiple: true, modelValue: ['1', HIDDEN] })
    await flushPromises()
    const opts = options(w, 'MultiSelect')
    expect(opts.find(o => o.userID === HIDDEN)?.hidden).toBe(true)
    expect(opts.find(o => o.userID === '1')?.hidden).toBeUndefined()
    expect(w.text()).not.toContain(HIDDEN)
  })
})
