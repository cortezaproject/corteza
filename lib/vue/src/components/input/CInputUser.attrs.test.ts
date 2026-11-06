import { describe, it, expect, beforeAll } from 'vitest'
import { h } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia } from 'pinia'
import CInputUser from './CInputUser.vue'
import CFormGroup from './CFormGroup.vue'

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
    response: async () => ({ set: [], filter: {} }),
    cancel: () => {},
  }),
  userRead: async ({ userID }: { userID: string }) => ({ userID, name: `User ${userID}` }),
}

// A user picker in a form group is named by the group's label, not by its
// placeholder: the combobox points at the label, which carries its id.
describe('CInputUser accessible name', () => {
  for (const multiple of [false, true]) {
    it(`names the ${multiple ? 'multi' : 'single'} picker by its form group's label`, async () => {
      const w = mount(
        {
          render: () =>
            h(CFormGroup, { label: 'Run as', inputId: 'run-as' }, () =>
              h(CInputUser, {
                multiple,
                inputId: 'run-as',
                'aria-labelledby': 'run-as-label',
                placeholder: 'Default (invoker)',
              }),
            ),
        },
        { global: { plugins: [createPinia()], provide: { $SystemAPI: api } } },
      )
      await flushPromises()

      const label = w.find('label')
      expect(label.attributes('id')).toBe('run-as-label')
      expect(label.text()).toBe('Run as')

      const combobox = w.find('[role=combobox]')
      expect(combobox.exists()).toBe(true)
      expect(combobox.attributes('aria-labelledby')).toBe('run-as-label')
    })
  }
})

// An empty picker with no placeholder still holds a line, so the input keeps
// its height.
describe('CInputUser empty', () => {
  it('shows a no-break space when nothing is picked and nothing is placeheld', async () => {
    const w = mount(CInputUser, {
      global: { plugins: [createPinia()], provide: { $SystemAPI: api } },
    })
    await flushPromises()

    const label = w.find('[data-pc-section="label"]')
    expect(label.exists()).toBe(true)
    expect(label.element.textContent).toContain('\u00a0')
  })
})
