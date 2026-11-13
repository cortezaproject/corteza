import { describe, expect, it, vi } from 'vitest'
import { nextTick } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { createPinia } from 'pinia'
import PrimeVue from 'primevue/config'
import CPresencePill from './CPresencePill.vue'
import CAvatarStack from '../avatar/CAvatarStack.vue'
import { usePresenceStore } from '../../stores/usePresenceStore'

const i18n = createI18n({
  legacy: false,
  locale: 'en',
  messages: {
    en: {
      general: {
        editor: {
          conflict: { subject: { module: 'module', record: 'record', namespace: 'namespace' } },
        },
        liveChange: { resource: 'resource' },
        presence: {
          alsoHere: '{name} is on this page',
          editingHere: '{name} is editing this {subject}',
        },
      },
    },
  },
})

function mountPill(userList = vi.fn().mockResolvedValue({ set: [] })) {
  const pinia = createPinia()
  const w = mount(CPresencePill, {
    global: {
      plugins: [i18n, pinia, PrimeVue],
      directives: { tooltip: {} },
      provide: {
        $SystemAPI: { baseURL: 'http://api', userList },
      },
    },
  })
  const store = usePresenceStore(pinia)
  store.connect(() => true)
  return { w, store }
}

const shown = (w: ReturnType<typeof mountPill>['w']) =>
  w
    .findComponent(CAvatarStack)
    .props('people')
    .map((p: any) => [p.name, p.tooltip])

describe('CPresencePill', () => {
  it('shows nothing while the user is alone', () => {
    const { w } = mountPill()
    expect(w.find('[data-test-id="presence-pill"]').exists()).toBe(false)
  })

  it('shows everyone on this page, and says who is editing what it has open', async () => {
    const { w, store } = mountPill()
    store.register('a', ['corteza::compose:record/1/2/3'])
    store.handleRealtime({
      '@type': 'presence',
      '@value': {
        people: [
          { id: '1', name: 'Ana', activity: 'viewing' },
          { id: '2', name: 'Bo', activity: 'editing' },
        ],
      },
    })
    await nextTick()

    expect(shown(w)).toEqual([
      ['Ana', 'Ana is on this page'],
      ['Bo', 'Bo is editing this record'],
    ])
  })

  it('says "resource" for an editor on a page with nothing typed open', async () => {
    const { w, store } = mountPill()
    store.handleRealtime({
      '@type': 'presence',
      '@value': { people: [{ id: '2', name: 'Bo', activity: 'editing' }] },
    })
    await nextTick()
    expect(shown(w)[0][1]).toBe('Bo is editing this resource')
  })

  it('names a person the server named when the user cannot look them up', async () => {
    const { w, store } = mountPill()
    store.handleRealtime({
      '@type': 'presence',
      '@value': { people: [{ id: '9' }] },
    })
    await nextTick()
    expect(shown(w)).toEqual([['9', '9 is on this page']])

    store.handleRealtime({
      '@type': 'presence',
      '@value': { people: [{ id: '9', name: 'Ina' }] },
    })
    await nextTick()
    expect(shown(w)[0][0]).toBe('Ina')
  })

  it('still shows who is here to someone who may not look users up', async () => {
    const refused = vi.fn().mockRejectedValue(new Error('not allowed to list or search users'))
    const { w, store } = mountPill(refused)
    store.register('a', ['corteza::compose:record/1/2/3'])
    store.handleRealtime({
      '@type': 'presence',
      '@value': { people: [{ id: '1', name: 'Ana', activity: 'viewing' }] },
    })
    await flushPromises()

    expect(refused).toHaveBeenCalled()
    expect(w.find('[data-test-id="presence-pill"]').exists()).toBe(true)
  })
})
