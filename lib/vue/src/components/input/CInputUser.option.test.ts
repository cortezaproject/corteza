import { describe, it, expect, beforeAll } from 'vitest'
import { h } from 'vue'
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

const api = {
  userListCancellable: () => ({
    response: async () => ({ set: [{ userID: '2', name: 'User 2' }], filter: {} }),
    cancel: () => {},
  }),
  userRead: async ({ userID }: { userID: string }) => ({ userID, name: `User ${userID}` }),
}

function mountInput(multiple: boolean, slots = {}, props = {}) {
  return mount(CInputUser, {
    props: { multiple, ...props },
    slots,
    global: { plugins: [createPinia()], provide: { $SystemAPI: api } },
  })
}

describe('CInputUser option slot', () => {
  for (const [mode, name] of [
    [false, 'Select'],
    [true, 'MultiSelect'],
  ] as const) {
    it(`hands the option slot to ${name}`, async () => {
      const w = mountInput(mode, {
        option: ({ option }: { option: { name: string } }) => h('i', option.name),
      })
      await flushPromises()

      const slot = w.findComponent({ name }).vm.$slots.option
      expect(slot).toBeTypeOf('function')
      expect(slot!({ option: { name: 'User 2' } })[0].children).toEqual([
        expect.objectContaining({ children: 'User 2' }),
      ])
    })

    it(`renders ${name}'s options as avatar and name without one`, async () => {
      const w = mountInput(mode)
      await flushPromises()

      const slot = w.findComponent({ name }).vm.$slots.option
      expect(slot).toBeTypeOf('function')
      const [node] = slot!({ option: { userID: '2', name: 'User 2' } })
      expect((node.type as { name?: string }).name).toBe('CUserAvatar')
      // A static `with-name` reaches the vnode as the attribute, normalised on mount
      expect(node.props).toMatchObject({ user: { userID: '2', name: 'User 2' }, 'with-name': '' })
    })

    it(`leaves ${name} its own option rendering when avatars are off`, async () => {
      const w = mountInput(mode, {}, { showAvatar: false })
      await flushPromises()

      expect(w.findComponent({ name }).vm.$slots.option).toBeUndefined()
    })
  }

  it("keeps Select's picked user to one line, its avatar at the size used elsewhere", async () => {
    const w = mountInput(false, {}, { modelValue: '2' })
    await flushPromises()

    expect(w.find('[data-user-avatar-part="row"]').classes()).toEqual(
      expect.arrayContaining(['h-[1lh]', 'align-top']),
    )
    expect(w.find('[data-user-avatar]').classes()).toContain('w-7')
  })
})
