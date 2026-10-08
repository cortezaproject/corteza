import { describe, it, expect, beforeAll } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import CInputNamespace from './CInputNamespace.vue'
import CInputModule from './CInputModule.vue'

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

// TL;DR: an option the caller says can not be picked is disabled.
// Example: a custom app declares its namespace by slug, so picking one without a
// slug saved nothing and said nothing; the picker now refuses it and says why.
describe('pickers with unavailable options', () => {
  const why = (o: { slug?: string; handle?: string }) =>
    o.slug || o.handle ? '' : 'needs a name to be declared'

  it('a namespace without a slug is disabled, one with a slug is not', () => {
    const pinia = createPinia()
    setActivePinia(pinia)
    const w = mount(CInputNamespace, {
      props: { unavailable: why },
      global: { plugins: [pinia], provide: { $ComposeAPI: {} } },
    })
    const disabled = w.findComponent({ name: 'Select' }).props('optionDisabled') as (
      o: object,
    ) => boolean
    expect(disabled({ namespaceID: '1', slug: '' })).toBe(true)
    expect(disabled({ namespaceID: '2', slug: 'crm' })).toBe(false)
  })

  it('a module without a handle is disabled, in both the single and multiple picker', () => {
    for (const multiple of [false, true]) {
      const pinia = createPinia()
      setActivePinia(pinia)
      const w = mount(CInputModule, {
        props: { unavailable: why, multiple, namespaceID: '1' },
        global: { plugins: [pinia], provide: { $ComposeAPI: {} } },
      })
      const picker = w.findComponent({ name: multiple ? 'MultiSelect' : 'Select' })
      const disabled = picker.props('optionDisabled') as (o: object) => boolean
      expect(disabled({ moduleID: '1', handle: '' }), String(multiple)).toBe(true)
      expect(disabled({ moduleID: '2', handle: 'lead' }), String(multiple)).toBe(false)
    }
  })

  it('without the prop nothing is disabled', () => {
    const pinia = createPinia()
    setActivePinia(pinia)
    const w = mount(CInputNamespace, { global: { plugins: [pinia], provide: { $ComposeAPI: {} } } })
    const disabled = w.findComponent({ name: 'Select' }).props('optionDisabled') as (
      o: object,
    ) => boolean
    expect(disabled({ namespaceID: '1', slug: '' })).toBe(false)
  })
})
