import { describe, it, expect, beforeAll } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia } from 'pinia'
import PrimeVue from 'primevue/config'
import Select from 'primevue/select'
import CInputModule from './CInputModule.vue'

beforeAll(() => {
  // @ts-expect-error assigning a stub over a property jsdom does not define
  window.matchMedia = (q: string) => ({
    matches: false,
    media: q,
    addEventListener() {},
    removeEventListener() {},
    addListener() {},
    removeListener() {},
    dispatchEvent: () => false,
  })
})

describe('CInputModule', () => {
  it('keeps showing the chosen module while a search filters it out', async () => {
    const w = mount(CInputModule, {
      props: { namespaceID: '' },
      global: { plugins: [createPinia(), [PrimeVue, { unstyled: true }]], components: { Select } },
    })
    const state = (w.vm as any).$.setupState
    state.selectedModule = { moduleID: '5', name: 'Leads' }
    await flushPromises()

    const select = w.findComponent(Select)
    ;(select.vm as any).filterValue = 'nothing matches this'
    await flushPromises()

    expect(w.text()).toContain('Leads')
  })
})
