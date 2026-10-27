import { describe, expect, it, vi, beforeEach } from 'vitest'

/**
 * The bootstrap's two documented contracts (src.intent.md, plugins.intent.md):
 * "nothing renders before auth resolves", and on `Unauthenticated` the auth flow
 * starts and "setup aborts silently" — the promise must never resolve, or main.js
 * mounts an app with none of the success path's plugins installed.
 */

const stubs = vi.hoisted(() => ({
  handle: vi.fn(),
  startAuthenticationFlow: vi.fn(),
  setImpersonationRevoker: vi.fn(),
  settingsInit: vi.fn(() => Promise.resolve()),
  localeGet: vi.fn(() => Promise.resolve({})),
  automationList: vi.fn(() => Promise.resolve({ set: [] })),
  composeAutomationList: vi.fn(() => Promise.resolve({ set: [] })),
  loadClientScripts: vi.fn(() => Promise.resolve([])),
  registerServerScripts: vi.fn(),
  // Reset per test; the signed-in user's language drives both the i18n bundle
  // and PrimeVue's date format.
  userMeta: {},
  // Reset per test; what $Settings.get answers.
  settings: {},
}))

vi.mock('@planetcrust/human-vue', () => {
  const named = name => ({ pluginName: name, install: () => {} })

  return {
    AuthPlugin: {
      pluginName: 'AuthPlugin',
      install: app => {
        app.config.globalProperties.$Auth = {
          handle: stubs.handle,
          startAuthenticationFlow: stubs.startAuthenticationFlow,
          setImpersonationRevoker: stubs.setImpersonationRevoker,
          user: { meta: stubs.userMeta },
        }
      },
    },
    SystemAPIPlugin: {
      pluginName: 'SystemAPIPlugin',
      install: app => {
        app.config.globalProperties.$SystemAPI = {
          localeGet: stubs.localeGet,
          automationList: stubs.automationList,
        }
      },
    },
    SettingsPlugin: {
      pluginName: 'SettingsPlugin',
      install: app => {
        app.config.globalProperties.$Settings = {
          init: stubs.settingsInit,
          get: (key, fallback) => stubs.settings[key] ?? fallback,
        }
      },
    },
    ComposeAPIPlugin: {
      pluginName: 'ComposeAPIPlugin',
      install: app => {
        app.config.globalProperties.$ComposeAPI = { automationList: stubs.composeAutomationList }
      },
    },
    DiscoveryAPIPlugin: named('DiscoveryAPIPlugin'),
    AutomationAPIPlugin: named('AutomationAPIPlugin'),
    FederationAPIPlugin: named('FederationAPIPlugin'),
    EventBusPlugin: named('EventBusPlugin'),
    ScriptBusPlugin: named('ScriptBusPlugin'),
    UIHooksPlugin: named('UIHooksPlugin'),
    ComposeCtx: class ComposeCtx {},
    WebappCtx: class WebappCtx {},
    loadClientScripts: stubs.loadClientScripts,
    registerServerScripts: stubs.registerServerScripts,
    usePageStore: () => ({ set: [] }),
    I18nPlugin: named('I18nPlugin'),
    PrimeVueComponentsPlugin: named('PrimeVueComponentsPlugin'),
    ToastPlugin: named('ToastPlugin'),
    getTheme: () => ({}),
    setThemes: () => {},
    // Echoes the language it was handed so the assertion below can prove the
    // user's locale actually reaches the PrimeVue config rather than a default.
    primeVueLocale: lang => ({ dateFormat: `format-for-${lang}` }),
  }
})

// The router pulls in every section; none of it is under test here.
vi.mock('../router', () => ({
  default: { pluginName: 'router', install: () => {}, beforeEach: g => routerGuards.push(g) },
}))
const routerGuards = []
vi.mock('pinia', () => ({ createPinia: () => ({ pluginName: 'pinia', install: () => {} }) }))
vi.mock('primevue/config', () => ({ default: { pluginName: 'PrimeVue', install: () => {} } }))
vi.mock('primevue/toastservice', () => ({
  default: { pluginName: 'ToastService', install: () => {} },
}))
vi.mock('primevue/confirmationservice', () => ({
  default: { pluginName: 'ConfirmationService', install: () => {} },
}))
vi.mock('primevue/dialogservice', () => ({
  default: { pluginName: 'DialogService', install: () => {} },
}))
vi.mock('primevue/ripple', () => ({ default: {} }))

const { setupAndAuthenticate, leaveFederationRoutes } = await import('./index')

// A stand-in for the Vue app that records which plugins were installed, which
// is the thing that decides whether mounting is safe.
function fakeApp() {
  const installed = []

  // Keyed by plugin name so a test can inspect what a plugin was configured
  // with, not only that it was installed.
  const optionsFor = {}

  const app = {
    installed,
    optionsFor,
    config: { globalProperties: {} },
    directive: () => app,
    use(plugin, options) {
      const name = plugin?.pluginName ?? 'anonymous'
      installed.push(name)
      optionsFor[name] = options
      plugin?.install?.(app, options)
      return app
    },
  }

  return app
}

describe('setupAndAuthenticate', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    routerGuards.length = 0
    stubs.settingsInit.mockResolvedValue()
    stubs.localeGet.mockResolvedValue({})
    Object.keys(stubs.userMeta).forEach(k => delete stubs.userMeta[k])
    Object.keys(stubs.settings).forEach(k => delete stubs.settings[k])
  })

  it('installs no federation client when federation is off', async () => {
    stubs.handle.mockResolvedValue()

    const app = fakeApp()
    await setupAndAuthenticate(app)

    expect(app.installed).not.toContain('FederationAPIPlugin')
    expect(routerGuards).toContain(leaveFederationRoutes)
  })

  it('sends federation screens to the admin dashboard', () => {
    expect(leaveFederationRoutes({ name: 'federation.nodes.edit' })).toEqual({ name: 'dashboard' })
    expect(leaveFederationRoutes({ name: 'federation.permissions' })).toEqual({ name: 'dashboard' })
    expect(leaveFederationRoutes({ name: 'system.users' })).toBe(true)
    expect(leaveFederationRoutes({})).toBe(true)
  })

  it('installs the federation client when federation is on', async () => {
    stubs.settings['federation.enabled'] = true
    stubs.handle.mockResolvedValue()

    const app = fakeApp()
    await setupAndAuthenticate(app)

    expect(app.installed).toContain('FederationAPIPlugin')
    expect(routerGuards).not.toContain(leaveFederationRoutes)
  })

  it("configures PrimeVue with the user's own date format", async () => {
    // Dates used to render US-formatted for everyone because PrimeVue's locale
    // was never configured at all.
    stubs.userMeta.preferredLanguage = 'sl'
    stubs.handle.mockResolvedValue()

    const app = fakeApp()
    await setupAndAuthenticate(app)

    expect(app.optionsFor.PrimeVue.locale).toEqual({ dateFormat: 'format-for-sl' })
  })

  it('leaves dates to the browser when the user has no language set', async () => {
    // The UI has to fall back to English — it is the only bundle there is — but
    // dates must not: an English interface does not mean the reader wants
    // American date order. Passing undefined lets Intl use the browser locale.
    stubs.handle.mockResolvedValue()

    const app = fakeApp()
    await setupAndAuthenticate(app)

    expect(app.optionsFor.PrimeVue.locale).toEqual({ dateFormat: 'format-for-undefined' })
    expect(stubs.localeGet).toHaveBeenCalledWith({ lang: 'en', application: 'human-webapp' })
  })

  it('resolves false and starts the auth flow when unauthenticated', async () => {
    stubs.handle.mockRejectedValue(new Error('Unauthenticated'))

    const app = fakeApp()
    const ready = await setupAndAuthenticate(app)

    expect(ready).toBe(false)
    expect(stubs.startAuthenticationFlow).toHaveBeenCalledOnce()
  })

  it('installs no renderable plugins when it aborts for auth', async () => {
    stubs.handle.mockRejectedValue(new Error('Unauthenticated'))

    const app = fakeApp()
    await setupAndAuthenticate(app)

    // i18n above all: App.vue's setup() calls useI18n() immediately, so mounting
    // without it is the crash this guards against.
    expect(app.installed).not.toContain('I18nPlugin')
    expect(app.installed).not.toContain('router')
    expect(app.installed).not.toContain('PrimeVue')
  })

  it('resolves true once the app is fully configured', async () => {
    stubs.handle.mockResolvedValue()

    const app = fakeApp()
    const ready = await setupAndAuthenticate(app)

    expect(ready).toBe(true)
    expect(app.installed).toContain('I18nPlugin')
    expect(app.installed).toContain('router')
    expect(app.installed).toContain('PrimeVue')
  })

  it('still boots when the locale bundle cannot be fetched', async () => {
    stubs.handle.mockResolvedValue()
    stubs.localeGet.mockRejectedValue(new Error('network'))

    const app = fakeApp()

    // Missing translations fall back to {} and must never block boot.
    await expect(setupAndAuthenticate(app)).resolves.toBe(true)
    expect(app.installed).toContain('I18nPlugin')
  })

  it('registers the Corredor scripts once routing is in place', async () => {
    stubs.handle.mockResolvedValue()

    const app = fakeApp()
    await setupAndAuthenticate(app)

    // Each service's automation list drops the scripts bound to the other's
    // resources, and this webapp is both apps at once
    expect(stubs.composeAutomationList).toHaveBeenCalledOnce()
    expect(stubs.automationList).toHaveBeenCalledOnce()
    expect(stubs.registerServerScripts).toHaveBeenCalledOnce()
    // One bundle per app a script can be written for
    expect(stubs.loadClientScripts.mock.calls.map(([{ bundle }]) => bundle)).toEqual([
      'compose',
      'admin',
      'unify',
    ])
  })

  it('still boots when the Corredor scripts cannot be read', async () => {
    stubs.handle.mockResolvedValue()
    stubs.composeAutomationList.mockRejectedValue(new Error('corredor is down'))
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => {})

    // Automation the user cannot have is a webapp without it, not a broken one.
    await expect(setupAndAuthenticate(fakeApp())).resolves.toBe(true)
    expect(warn).toHaveBeenCalled()
    warn.mockRestore()
  })

  it('keeps the scripts one service can still list when the other refuses', async () => {
    stubs.handle.mockResolvedValue()
    // Listing the system catalogue asks for a permission an ordinary user does
    // not have; their compose scripts must survive that refusal.
    stubs.automationList.mockRejectedValue(
      new Error('not allowed to search or list Corredor scripts'),
    )
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => {})

    await expect(setupAndAuthenticate(fakeApp())).resolves.toBe(true)

    expect(stubs.registerServerScripts).toHaveBeenCalledOnce()
    expect(stubs.loadClientScripts.mock.calls.map(([{ bundle }]) => bundle)).toEqual([
      'compose',
      'admin',
      'unify',
    ])
    warn.mockRestore()
  })

  it('propagates any error that is not an auth challenge', async () => {
    stubs.handle.mockRejectedValue(new Error('boom'))

    await expect(setupAndAuthenticate(fakeApp())).rejects.toThrow('boom')
    expect(stubs.startAuthenticationFlow).not.toHaveBeenCalled()
  })
})
