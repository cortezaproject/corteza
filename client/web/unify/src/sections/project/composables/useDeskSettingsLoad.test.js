import { beforeEach, describe, expect, it, vi } from 'vitest'

const toast = { toastErrorHandler: vi.fn(() => vi.fn()) }
const store = { deskSettingsLoaded: false, loadDeskSettings: vi.fn() }

vi.mock('vue', async importOriginal => ({ ...(await importOriginal()), inject: () => toast }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: key => key }) }))
vi.mock('../stores/console', () => ({ useConsoleStore: () => store }))

const { useDeskSettingsLoad } = await import('./useDeskSettingsLoad')

describe('useDeskSettingsLoad', () => {
  beforeEach(() => {
    toast.toastErrorHandler.mockClear()
    store.loadDeskSettings.mockReset()
    store.deskSettingsLoaded = false
  })

  it('says once that a shared load failed, however many screens asked', async () => {
    // Each caller gets its own promise, as from a Pinia action, failing with
    // the one shared request's error.
    const refused = new Error('refused')
    store.loadDeskSettings.mockImplementation(() => Promise.reject(refused))

    await Promise.all([useDeskSettingsLoad()(), useDeskSettingsLoad()()])
    expect(toast.toastErrorHandler).toHaveBeenCalledTimes(1)
    expect(toast.toastErrorHandler).toHaveBeenCalledWith('project.console.desk.settingsLoadFailed')
  })

  it('says nothing when the settings load', async () => {
    store.loadDeskSettings.mockResolvedValue({})
    await useDeskSettingsLoad()()
    expect(toast.toastErrorHandler).not.toHaveBeenCalled()
  })

  it('reuses loaded settings unless asked for fresh ones', async () => {
    store.deskSettingsLoaded = true
    store.loadDeskSettings.mockResolvedValue({})
    const load = useDeskSettingsLoad()

    await load()
    expect(store.loadDeskSettings).not.toHaveBeenCalled()
    await load({ fresh: true })
    expect(store.loadDeskSettings).toHaveBeenCalledTimes(1)
  })
})
