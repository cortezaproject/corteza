import { describe, it, expect, vi, beforeAll, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createRouter, createMemoryHistory } from 'vue-router'
import PrimeVue from 'primevue/config'

const theme = vi.hoisted(() => ({ followTheme: vi.fn() }))
vi.mock('../../composables/useThemeSetting', () => ({
  followTheme: theme.followTheme,
  resolveTheme: (s?: string) => (s === 'dark' ? 'dark' : 'light'),
}))

const { default: CTopbar } = await import('./CTopbar.vue')
const { topbarToolsShown } = await import('./topbarTools')

// Theme, Language and Text direction each sit in a submenu of the profile
// menu: the row shows the value in force, System names what it resolves to,
// the choice in force carries a check, and picking one saves only that setting:
// a patch of the person's own settings, never the session's copy of the user.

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

afterEach(() => {
  document.body.innerHTML = ''
  document.documentElement.removeAttribute('dir')
})

const router = createRouter({
  history: createMemoryHistory(),
  routes: [{ path: '/:p(.*)*', component: { template: '<div />' } }],
})

async function mountTopbar(meta: Record<string, string>) {
  const pinia = createPinia()
  setActivePinia(pinia)
  const userUpdate = vi.fn(() => Promise.resolve({}))
  const userPartialUpdate = vi.fn(() => Promise.resolve({}))

  const wrapper = mount(CTopbar, {
    attachTo: document.body,
    props: {
      settings: { hideAgentSidebar: true, hideNotifications: true },
      labels: {
        userSettingsProfile: 'Profile',
        userSettingsChangePassword: 'Change password',
        userSettingsLogout: 'Logout',
        userSettingsTheme: 'Theme',
        userSettingsLanguage: 'Language',
        userSettingsDirection: 'Text direction',
        systemSetting: 'System',
        lightTheme: 'Light',
        darkTheme: 'Dark',
        leftToRight: 'Left to right',
        rightToLeft: 'Right to left',
        version: 'Version:',
      },
    },
    global: {
      plugins: [pinia, router, PrimeVue],
      provide: {
        $SystemAPI: {
          baseURL: '',
          userUpdate,
          userPartialUpdate,
          localeList: () =>
            Promise.resolve({
              set: [
                { tag: 'en', name: 'English', localizedName: 'English' },
                { tag: 'sl', name: 'slovenščina', localizedName: 'Slovenian' },
              ],
            }),
        },
        $Settings: { get: (_k: string, d?: unknown) => d },
        $Auth: {
          user: {
            userID: '1',
            email: 'agent@local.dev',
            name: 'Dev Agent',
            meta: { preferredLanguage: 'en', ...meta },
          },
          authURL: 'https://auth.example',
          logout: vi.fn(),
        },
      },
    },
  })
  await flushPromises()
  await wrapper.find('[data-test-id="dropdown-profile"]').trigger('click')
  await flushPromises()
  const saved = (path: string, value: string) => {
    expect(userUpdate).not.toHaveBeenCalled()
    expect(userPartialUpdate).toHaveBeenCalledWith(
      { userID: '1' },
      { data: [{ op: 'replace', path, value }] },
    )
  }
  return { wrapper, saved }
}

const row = (label: string) =>
  Array.from(document.body.querySelectorAll('[data-pc-section="itemlink"]')).find(
    a => a.querySelector('[data-pc-section="itemlabel"]')?.textContent?.trim() === label,
  ) as HTMLElement

async function open(label: string) {
  row(label).click()
  await flushPromises()
}

const checked = (label: string) => !!row(label)?.querySelector('.pi-check')

describe('CTopbar display settings', () => {
  it('keeps the rows plain, and names what System gives in each submenu', async () => {
    const { wrapper } = await mountTopbar({
      theme: 'dark',
      languageSetting: '',
      textDirection: 'rtl',
    })
    expect(row('Theme')?.textContent?.trim()).toBe('Theme')

    await open('Theme')
    expect(row('System (Light)')).toBeTruthy()
    expect(checked('Dark')).toBe(true)

    await open('Language')
    expect(checked('System (English)')).toBe(true)

    await open('Text direction')
    expect(row('System (Left to right)')).toBeTruthy()
    expect(checked('Right to left')).toBe(true)
    wrapper.unmount()
  })

  it('checks the choice in force', async () => {
    const { wrapper } = await mountTopbar({ theme: '', textDirection: 'rtl' })
    await open('Text direction')
    expect(checked('Right to left')).toBe(true)
    expect(checked('Left to right')).toBe(false)
    wrapper.unmount()
  })

  it('applies a picked direction at once and saves only it', async () => {
    const { wrapper, saved } = await mountTopbar({ textDirection: '' })
    await open('Text direction')
    row('Right to left').click()
    await flushPromises()

    expect(document.documentElement.dir).toBe('rtl')
    saved('/meta/textDirection', 'rtl')
    wrapper.unmount()
  })

  it("puts the theme back to the system's and saves only it", async () => {
    const { wrapper, saved } = await mountTopbar({ theme: 'dark' })
    await open('Theme')
    row('System (Light)').click()
    await flushPromises()

    expect(theme.followTheme).toHaveBeenLastCalledWith('')
    saved('/meta/theme', '')
    wrapper.unmount()
  })

  it('lists the languages on offer, and saves a picked one before reloading', async () => {
    const reload = vi.fn()
    vi.stubGlobal('location', { ...window.location, reload })
    const { wrapper, saved } = await mountTopbar({ languageSetting: 'en' })
    await open('Language')
    expect(checked('English')).toBe(true)
    row('Slovenian (slovenščina)').click()
    await flushPromises()

    saved('/meta/preferredLanguage', 'sl')
    expect(reload).toHaveBeenCalled()
    vi.unstubAllGlobals()
    vi.stubGlobal('VERSION', '2026.9.0-test')
    wrapper.unmount()
  })
})

describe('CTopbar tools area', () => {
  // TL;DR: the bar says whether its tools area is drawn, so a screen whose
  // way to something sits there can offer another while it is not.
  // Example: narrowed until the area is left out, the bar says so; unmounted,
  // there is no area at all.
  it('says whether its tools area is drawn, and that none is once it is gone', async () => {
    const heard: Array<() => void> = []
    const before = globalThis.ResizeObserver
    globalThis.ResizeObserver = class {
      constructor(cb: () => void) {
        heard.push(cb)
      }
      observe() {}
      unobserve() {}
      disconnect() {}
    } as unknown as typeof ResizeObserver
    try {
      const { wrapper } = await mountTopbar({})
      expect(topbarToolsShown.value).toBe(true)

      const tools = document.getElementById('topbar-tools') as HTMLElement
      tools.style.display = 'none'
      heard.forEach(cb => cb())
      expect(topbarToolsShown.value).toBe(false)

      tools.style.display = ''
      heard.forEach(cb => cb())
      expect(topbarToolsShown.value).toBe(true)

      wrapper.unmount()
      expect(topbarToolsShown.value).toBe(false)
    } finally {
      globalThis.ResizeObserver = before
    }
  })
})
