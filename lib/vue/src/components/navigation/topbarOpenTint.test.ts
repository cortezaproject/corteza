import { describe, it, expect, vi, beforeAll } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createRouter, createMemoryHistory } from 'vue-router'
import PrimeVue from 'primevue/config'
import CTopbar from './CTopbar.vue'
import CNotificationButton from '../notifications/CNotificationButton.vue'
import CAgentSidebarButton from '../agent/CAgentSidebarButton.vue'
import { useRightSidebarStore } from '../../stores/useRightSidebarStore'
import { useAgentChatStore } from '../../stores/useAgentChatStore'
import { HUES } from '../../utils/hues'
import { openTint } from '../../utils/resourceKinds'

// A topbar button whose panel is open takes the soft tint of what the panel
// holds; closed, it is a plain grey glyph again.

beforeAll(() => {
  window.matchMedia = (q: string) =>
    ({
      matches: false,
      media: q,
      addEventListener: () => {},
      removeEventListener: () => {},
      addListener: () => {},
      removeListener: () => {},
    }) as unknown as MediaQueryList
  vi.stubGlobal('VERSION', '2026.9.0-test')
})

const tooltip = { mounted: () => {}, updated: () => {} }

describe('openTint', () => {
  it('is the soft tile of the kind the button opens', () => {
    expect(openTint('system:notification')).toBe(HUES.amber.tint)
    expect(openTint('system:agent')).toBe(HUES.violet.tint)
    expect(openTint('system:application')).toBe(HUES.teal.tint)
    expect(openTint('console:search')).toBe(HUES.slate.tint)
  })
})

const tinted = (el: { classes: () => string[] }, hueName: keyof typeof HUES) =>
  HUES[hueName].tint.split(' ').every(c => el.classes().includes(c))

async function toggle(panel: string, check: () => boolean) {
  const sidebar = useRightSidebarStore()
  expect(check()).toBe(false)
  sidebar.open(panel)
  await flushPromises()
  expect(check()).toBe(true)
  sidebar.open('elsewhere')
  await flushPromises()
  expect(check()).toBe(false)
}

describe('topbar buttons while their panel is open', () => {
  it('tints the bell amber while Notifications is open', async () => {
    const pinia = createPinia()
    setActivePinia(pinia)
    const wrapper = mount(CNotificationButton, {
      global: {
        plugins: [pinia, PrimeVue],
        provide: { $SystemAPI: {} },
        directives: { tooltip },
      },
    })
    const bell = () => wrapper.find('[data-testid="notification-bell"]')
    await toggle('notifications', () => tinted(bell(), 'amber'))
    wrapper.unmount()
  })

  it('tints the assistant button violet while the Assistant is open', async () => {
    const pinia = createPinia()
    setActivePinia(pinia)
    useAgentChatStore().setAvailableAgents([{ agentID: '1', name: '@Human Assistant' }])
    const wrapper = mount(CAgentSidebarButton, {
      global: {
        plugins: [pinia, PrimeVue],
        provide: { $SystemAPI: {}, $Auth: { user: {} } },
        directives: { tooltip },
      },
    })
    const button = () => wrapper.find('button')
    await toggle('agent', () => tinted(button(), 'violet'))
    wrapper.unmount()
  })

  it('tints the app menu button teal while the Menu is open', async () => {
    const pinia = createPinia()
    setActivePinia(pinia)
    const router = createRouter({
      history: createMemoryHistory(),
      routes: [{ path: '/:p(.*)*', component: { template: '<div />' } }],
    })
    const wrapper = mount(CTopbar, {
      props: {
        settings: { hideAgentSidebar: true, hideNotifications: true },
        labels: { appMenu: 'Menu' },
      },
      global: {
        plugins: [pinia, router, PrimeVue],
        directives: { tooltip },
        provide: {
          $SystemAPI: { baseURL: '' },
          $Settings: { get: (_k: string, d?: unknown) => d },
          $Auth: {
            user: { name: 'Dev', email: 'dev@local', meta: {} },
            authURL: '',
            logout: vi.fn(),
          },
        },
      },
    })
    await flushPromises()
    const menu = () => wrapper.find('[data-test-id="app-selector"]')
    await toggle('app-list', () => tinted(menu(), 'teal'))
    wrapper.unmount()
  })
})
