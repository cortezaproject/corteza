import { describe, it, expect, beforeAll } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import CInputUserGroup from './CInputUserGroup.vue'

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

// The list carries fields a single read does not, as the API's do
const LISTED = [
  { userGroupID: '1', meta: { short: 'Root' }, memberCount: 4 },
  { userGroupID: '2', meta: { short: 'Sales' }, memberCount: 2 },
]

const api = {
  userGroupListCancellable: () => ({
    response: async () => ({ set: LISTED }),
    cancel: () => {},
  }),
  userGroupRead: async ({ userGroupID }: { userGroupID: string }) => {
    const { memberCount, ...read } = LISTED.find(g => g.userGroupID === userGroupID)!
    return read
  },
}

describe('CInputUserGroup selected group', () => {
  it('shows the group it is given by ID', async () => {
    const w = mount(CInputUserGroup, {
      props: { modelValue: '2' },
      global: { provide: { $SystemAPI: api } },
    })
    await flushPromises()

    const select = w.findComponent({ name: 'Select' }).vm as unknown as { label: string }
    expect(select.label).toBe('Sales')
  })
})
