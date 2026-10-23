import { describe, expect, it, vi } from 'vitest'
import { nextTick } from 'vue'
import { mount } from '@vue/test-utils'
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
          viewing: '{name} is viewing {subject} {label}',
          editing: '{name} is editing {subject} {label}',
          viewingUntyped: '{name} is viewing {label}',
          editingUntyped: '{name} is editing {label}',
          inContainer: '{name} is elsewhere in this {container}',
          inSection: '{name} is elsewhere in {section}',
          inConsole: '{name} is elsewhere in this part of the console',
        },
      },
    },
  },
})

function mountPill(section = 'Compose') {
  const pinia = createPinia()
  const w = mount(CPresencePill, {
    props: { section },
    global: {
      plugins: [i18n, pinia, PrimeVue],
      directives: { tooltip: {} },
      provide: {
        $SystemAPI: { baseURL: 'http://api', userList: vi.fn().mockResolvedValue({ set: [] }) },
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
    .map((p: any) => [p.name, p.opacity, !!p.highlight, p.tooltip])

describe('CPresencePill', () => {
  it('shows nothing while the user is alone', () => {
    const { w } = mountPill()
    expect(w.find('[data-test-id="presence-pill"]').exists()).toBe(false)
  })

  it('shows each person by how close they are, borders those on this page, and says where they are', async () => {
    const { w, store } = mountPill()
    store.setPlace({ section: 'compose', container: 'corteza::compose:namespace/1' })
    store.handleRealtime({
      '@type': 'presence',
      '@value': {
        people: [
          {
            id: '1',
            name: 'Ana',
            level: 'resource',
            resource: 'corteza::compose:module/1/2',
            activity: 'viewing',
          },
          {
            id: '2',
            name: 'Bo',
            level: 'resource',
            resource: 'corteza::compose:record/1/2/3',
            activity: 'editing',
          },
          {
            id: '3',
            name: 'Cy',
            level: 'container',
            resource: 'corteza::compose:module/1/5',
            label: 'Ticket',
            activity: 'viewing',
          },
          {
            id: '4',
            name: 'Di',
            level: 'container',
            resource: 'corteza::compose:record/1/5/9',
            label: 'Fix login bug',
            activity: 'editing',
          },
          { id: '5', name: 'Ed', level: 'container' },
          { id: '6', name: 'Fa', level: 'section' },
          {
            id: '7',
            name: 'Gu',
            level: 'section',
            resource: 'x',
            label: 'Somewhere',
            activity: 'viewing',
          },
        ],
      },
    })
    await nextTick()

    expect(shown(w)).toEqual([
      ['Ana', 1, true, 'Ana is on this page'],
      ['Bo', 1, true, 'Bo is editing this record'],
      ['Cy', 0.6, false, 'Cy is viewing module Ticket'],
      ['Di', 0.6, false, 'Di is editing record Fix login bug'],
      ['Ed', 0.6, false, 'Ed is elsewhere in this namespace'],
      ['Gu', 0.35, false, 'Gu is viewing Somewhere'],
    ])
  })

  it('names a person the server named when the user cannot look them up', async () => {
    const { w, store } = mountPill('')
    store.handleRealtime({
      '@type': 'presence',
      '@value': { people: [{ id: '9', level: 'container' }] },
    })
    await nextTick()
    expect(shown(w)).toEqual([['9', 0.6, false, '9 is elsewhere in this part of the console']])

    store.handleRealtime({
      '@type': 'presence',
      '@value': { people: [{ id: '9', name: 'Ina', level: 'container' }] },
    })
    await nextTick()
    expect(shown(w)[0][0]).toBe('Ina')
  })

  it('leaves out someone only in the same section who has nothing named open', async () => {
    const { w, store } = mountPill()
    store.handleRealtime({
      '@type': 'presence',
      '@value': { people: [{ id: '6', name: 'Fa', level: 'section' }] },
    })
    await nextTick()
    expect(w.find('[data-test-id="presence-pill"]').exists()).toBe(false)
  })
})
