import { describe, it, expect, vi, beforeAll } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createRouter, createMemoryHistory } from 'vue-router'
import PrimeVue from 'primevue/config'
import CTopbar from './CTopbar.vue'

// A profile-menu item the app adds may carry a count, shown as a pill after its
// label; the built-in items keep their icon, label and link.

beforeAll(() => {
  // PrimeVue overlays bind a matchMedia listener on mount; jsdom has none.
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

async function mountTopbar(customProfileItems: unknown[]) {
  const pinia = createPinia()
  setActivePinia(pinia)

  const wrapper = mount(CTopbar, {
    attachTo: document.body,
    props: {
      settings: { hideAgentSidebar: true, hideNotifications: true },
      customProfileItems,
      labels: {
        userSettingsProfile: 'Profile',
        userSettingsChangePassword: 'Change password',
        userSettingsLogout: 'Logout',
        userSettingsTheme: 'Theme',
        lightTheme: 'Light',
        darkTheme: 'Dark',
        version: 'Version:',
      },
    },
    global: {
      plugins: [pinia, router, PrimeVue],
      provide: {
        $SystemAPI: { baseURL: '' },
        $Settings: { get: (_k: string, d?: unknown) => d },
        $Auth: {
          user: { name: 'Dev Agent', email: 'agent@local.dev', meta: {} },
          authURL: 'https://auth.example',
          logout: vi.fn(),
        },
      },
    },
  })
  await flushPromises()
  await wrapper.find('[data-test-id="dropdown-profile"]').trigger('click')
  await flushPromises()
  return wrapper
}

const item = (label: string) =>
  Array.from(document.body.querySelectorAll('[data-pc-section="itemlink"]')).find(
    a => a.querySelector('[data-pc-section="itemlabel"]')?.textContent?.trim() === label,
  ) as HTMLElement | undefined

describe('CTopbar profile menu items', () => {
  it("shows an item's count as a pill after its label", async () => {
    const wrapper = await mountTopbar([{ label: 'Reminders', icon: 'pi pi-clock', badge: 3 }])
    const reminders = item('Reminders')!
    expect(reminders.querySelector('[data-profile-item-badge]')?.textContent?.trim()).toBe('3')
    expect(reminders.querySelector('.pi-clock')).not.toBeNull()
    wrapper.unmount()
  })

  it('shows no pill without a count, and keeps the built-in links', async () => {
    const wrapper = await mountTopbar([{ label: 'Reminders', icon: 'pi pi-clock' }])
    expect(item('Reminders')!.querySelector('[data-profile-item-badge]')).toBeNull()
    expect(item('Profile')!.getAttribute('href')).toBe('https://auth.example')
    expect(item('Profile')!.getAttribute('target')).toBe('_blank')
    expect(item('Theme')!.querySelector('[data-pc-section="submenuicon"]')).not.toBeNull()
    wrapper.unmount()
  })
})
