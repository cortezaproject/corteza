import { describe, it, expect, vi, beforeAll } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createRouter, createMemoryHistory } from 'vue-router'
import PrimeVue from 'primevue/config'
import ToastService from 'primevue/toastservice'
import CTopbar from './CTopbar.vue'
import CAppListSidebar from './CAppListSidebar.vue'
import CNotificationButton from '../notifications/CNotificationButton.vue'
import CNotificationsPanel from '../notifications/CNotificationsPanel.vue'
import { useRightSidebarStore } from '../../stores/useRightSidebarStore'

// A topbar button shows the glyph of the drawer it opens: the same glyph as
// that drawer's header tile.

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

const global = (pinia: ReturnType<typeof createPinia>) => ({
  plugins: [
    pinia,
    createRouter({
      history: createMemoryHistory(),
      routes: [{ path: '/:p(.*)*', component: { template: '<div />' } }],
    }),
    PrimeVue,
    ToastService,
  ],
  directives: { tooltip },
  provide: {
    // Any call answers with an empty list.
    $SystemAPI: new Proxy(
      { baseURL: '' },
      {
        get: (t, k) =>
          k in t ? t[k as 'baseURL'] : () => Promise.resolve({ set: [], filter: {} }),
      },
    ),
    $Settings: { get: (_k: string, d?: unknown) => d },
    $Auth: { user: { name: 'Dev', email: 'dev@local', meta: {} }, authURL: '', logout: vi.fn() },
  },
})

// The `pi-*` glyph a button draws.
const glyphOf = (el: { classes: () => string[] }) => el.classes().find(c => /^pi-/.test(c))

// The `pi-*` glyph of the drawer header's tile.
const tileGlyph = (wrapper: VueWrapper) => {
  const tile = wrapper.findComponent({ name: 'CIconTile' })
  expect(tile.exists()).toBe(true)
  return String(tile.props('icon'))
    .split(' ')
    .find(c => /^pi-/.test(c))
}

describe('topbar buttons and the drawers they open', () => {
  it("shows the Menu drawer's glyph on the app menu button", async () => {
    const pinia = createPinia()
    setActivePinia(pinia)
    const topbar = mount(CTopbar, {
      props: {
        settings: { hideAgentSidebar: true, hideNotifications: true },
        labels: { appMenu: 'Menu' },
      },
      global: global(pinia),
    })
    useRightSidebarStore().open('app-list')
    const drawer = mount(CAppListSidebar, {
      props: { labels: { title: 'Menu', search: 'Search', noApps: '', noResults: '' } },
      global: global(pinia),
    })
    await flushPromises()
    const button = glyphOf(topbar.find('[data-test-id="app-selector"] [data-pc-section="icon"]'))
    expect(button).toBeTruthy()
    expect(button).toBe(tileGlyph(drawer))
    topbar.unmount()
    drawer.unmount()
  })

  it("shows the Notifications panel's glyph on the bell", async () => {
    const pinia = createPinia()
    setActivePinia(pinia)
    const bell = mount(CNotificationButton, { global: global(pinia) })
    const panel = mount(CNotificationsPanel, { global: global(pinia) })
    await flushPromises()
    const button = glyphOf(bell.find('[data-testid="notification-bell"] [data-pc-section="icon"]'))
    expect(button).toBeTruthy()
    expect(button).toBe(tileGlyph(panel))
    bell.unmount()
    panel.unmount()
  })
})
