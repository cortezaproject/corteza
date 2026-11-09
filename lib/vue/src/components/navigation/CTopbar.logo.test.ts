import { describe, it, expect, vi, beforeAll } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createRouter, createMemoryHistory } from 'vue-router'
import PrimeVue from 'primevue/config'
import CTopbar from './CTopbar.vue'

// Where a route has no sidebar, the topbar carries the wordmark logo the
// sidebar would, ruled off from the page title while one is shown; elsewhere
// it carries the sidebar toggle.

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

const router = createRouter({
  history: createMemoryHistory(),
  routes: [{ path: '/:p(.*)*', component: { template: '<div />' } }],
})

const logos: Record<string, string> = {
  'ui.mainLogo': '/main.svg',
  'ui.iconLogo': '/icon.svg',
}

async function mountTopbar(sidebarDisabled: boolean) {
  const pinia = createPinia()
  setActivePinia(pinia)

  const wrapper = mount(CTopbar, {
    attachTo: document.body,
    props: {
      sidebarDisabled,
      settings: { hideAgentSidebar: true, hideNotifications: true },
      labels: {},
    },
    global: {
      plugins: [pinia, router, PrimeVue],
      provide: {
        $SystemAPI: { baseURL: '' },
        $Settings: {
          get: (_k: string, d?: unknown) => d,
          attachment: (k: string) => logos[k],
        },
        $Auth: {
          user: { name: 'Dev Agent', email: 'agent@local.dev', meta: {} },
          authURL: '',
          logout: vi.fn(),
        },
      },
    },
  })
  await flushPromises()
  return wrapper
}

describe('CTopbar logo', () => {
  it('shows the main logo where the sidebar is disabled', async () => {
    const wrapper = await mountTopbar(true)
    expect(wrapper.find('[data-testid="topbar-logo"]').attributes('src')).toBe('/main.svg')
    expect(wrapper.find('[data-test-id="button-sidebar-toggle"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('shows the sidebar toggle and no logo where the sidebar is available', async () => {
    const wrapper = await mountTopbar(false)
    expect(wrapper.find('[data-testid="topbar-logo"]').exists()).toBe(false)
    expect(wrapper.find('[data-test-id="button-sidebar-toggle"]').exists()).toBe(true)
    wrapper.unmount()
  })

  it('rules the logo off from the title only while a title is shown', async () => {
    const wrapper = await mountTopbar(true)
    const separator = () => wrapper.find('[data-testid="topbar-logo-separator"]').exists()
    const title = wrapper.find('#topbar-title').element

    // the empty text anchors Teleport leaves behind are no title
    title.appendChild(document.createTextNode(''))
    await flushPromises()
    expect(separator()).toBe(false)

    const heading = document.createElement('span')
    heading.textContent = 'List of Workflows'
    title.appendChild(heading)
    await flushPromises()
    expect(separator()).toBe(true)

    heading.remove()
    await flushPromises()
    expect(separator()).toBe(false)
    wrapper.unmount()
  })

  it('draws no separator where the sidebar is available', async () => {
    const wrapper = await mountTopbar(false)
    const heading = document.createElement('span')
    heading.textContent = 'Dashboard'
    wrapper.find('#topbar-title').element.appendChild(heading)
    await flushPromises()
    expect(wrapper.find('[data-testid="topbar-logo-separator"]').exists()).toBe(false)
    wrapper.unmount()
  })
})
