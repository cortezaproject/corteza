import { describe, it, expect, beforeAll, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia } from 'pinia'
import CInputUser from './CInputUser.vue'

beforeAll(() => {
  // @ts-expect-error assigning a stub over a property jsdom does not define
  window.matchMedia = (q: string) => ({
    matches: false,
    media: q,
    onchange: null,
    addEventListener() {},
    removeEventListener() {},
    addListener() {},
    removeListener() {},
    dispatchEvent: () => false,
  })
})

// TL;DR: opening the picker never throws away what the person typed.
// Example: in a companion the overlay reported itself shown just after the
// search for "test_user" went out; its show fetch asked for everyone, cancelled
// the search, and left the first page of fifteen under "test_user" — "No
// results found" for someone who exists.
describe('CInputUser search', () => {
  it('a late show fetches for the query already typed', async () => {
    vi.useFakeTimers()
    const queries: string[] = []
    const api = {
      userListCancellable: ({ query }: { query: string }) => {
        queries.push(query)
        return { response: async () => ({ set: [], filter: {} }), cancel: () => {} }
      },
      userRead: async ({ userID }: { userID: string }) => ({ userID }),
    }
    const w = mount(CInputUser, {
      global: { plugins: [createPinia()], provide: { $SystemAPI: api } },
    })
    const select = w.findComponent({ name: 'Select' })

    select.vm.$emit('filter', { value: 'test_user' })
    vi.advanceTimersByTime(300)
    select.vm.$emit('show')
    await flushPromises()

    expect(queries.at(-1)).toBe('test_user')
    vi.useRealTimers()
  })
})
