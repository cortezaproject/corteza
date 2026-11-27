import { afterEach, describe, expect, it, vi } from 'vitest'
import { createErrorReporting } from './errorReporting'

const DSN = 'https://key@sentry.example.com/1'

const makeApp = () => ({ config: {} })

// The reporting library, and a loader that hands it over when told to.
function makeLibrary() {
  const sentry = { init: vi.fn(), captureException: vi.fn() }
  let release
  const loaded = new Promise((resolve, reject) => (release = { resolve, reject }))
  const load = vi.fn(() => loaded)
  return {
    sentry,
    load,
    arrive: () => release.resolve(sentry),
    fail: () => release.reject(new Error('blocked')),
  }
}

describe('error reporting', () => {
  afterEach(() => vi.restoreAllMocks())

  it('loads nothing and leaves the app alone without an address', async () => {
    const { load } = makeLibrary()
    const app = makeApp()
    const { setup, reportError } = createErrorReporting()

    expect(await setup(app, { dsn: '', load, target: new EventTarget() })).toBe(false)
    expect(load).not.toHaveBeenCalled()
    expect(app.config.errorHandler).toBeUndefined()
    expect(() => reportError(new Error('x'))).not.toThrow()
  })

  it('starts the library with the address and release, errors only', async () => {
    const { sentry, load, arrive } = makeLibrary()
    const { setup } = createErrorReporting()

    const ready = setup(makeApp(), {
      dsn: DSN,
      release: '2026.9.1',
      load,
      target: new EventTarget(),
    })
    arrive()

    expect(await ready).toBe(true)
    expect(sentry.init).toHaveBeenCalledTimes(1)
    const config = sentry.init.mock.calls[0][0]
    expect(config).toMatchObject({ dsn: DSN, release: '2026.9.1', sendDefaultPii: false })
    expect(Object.keys(config).sort()).toEqual(['dsn', 'integrations', 'release', 'sendDefaultPii'])

    // Page views are not reported as sessions; the rest of the defaults stay.
    const defaults = [
      { name: 'GlobalHandlers' },
      { name: 'BrowserSession' },
      { name: 'Breadcrumbs' },
    ]
    expect(config.integrations(defaults).map(it => it.name)).toEqual([
      'GlobalHandlers',
      'Breadcrumbs',
    ])
  })

  it('keeps errors seen while the library loads and sends them once it is in', async () => {
    const { sentry, load, arrive } = makeLibrary()
    const target = new EventTarget()
    const { setup, reportError } = createErrorReporting()
    const ready = setup(makeApp(), { dsn: DSN, load, target })

    const thrown = new Error('thrown early')
    const rejected = new Error('rejected early')
    const reported = new Error('reported early')
    target.dispatchEvent(Object.assign(new Event('error'), { error: thrown }))
    target.dispatchEvent(Object.assign(new Event('unhandledrejection'), { reason: rejected }))
    reportError(reported, { info: 'setup' })
    expect(sentry.captureException).not.toHaveBeenCalled()

    arrive()
    await ready

    expect(sentry.captureException.mock.calls).toEqual([
      [thrown, undefined],
      [rejected, undefined],
      [reported, { extra: { info: 'setup' } }],
    ])

    // From here the library listens to the window itself.
    target.dispatchEvent(Object.assign(new Event('error'), { error: new Error('later') }))
    expect(sentry.captureException).toHaveBeenCalledTimes(3)
  })

  it('keeps no more than twenty errors while loading', async () => {
    const { sentry, load, arrive } = makeLibrary()
    const { setup, reportError } = createErrorReporting()
    const ready = setup(makeApp(), { dsn: DSN, load, target: new EventTarget() })

    for (let i = 0; i < 50; i++) reportError(new Error(`e${i}`))
    arrive()
    await ready

    expect(sentry.captureException).toHaveBeenCalledTimes(20)
  })

  it('reports an error a component throws and still logs it', async () => {
    const log = vi.spyOn(console, 'error').mockImplementation(() => {})
    const { sentry, load, arrive } = makeLibrary()
    const app = makeApp()
    const { setup } = createErrorReporting()
    const ready = setup(app, { dsn: DSN, load, target: new EventTarget() })
    arrive()
    await ready

    const err = new Error('render failed')
    app.config.errorHandler(err, null, 'render function')

    expect(sentry.captureException).toHaveBeenCalledWith(err, {
      extra: { info: 'render function' },
    })
    expect(log).toHaveBeenCalledWith(err)
  })

  it('runs on without reporting when the library cannot be loaded', async () => {
    const { load, fail } = makeLibrary()
    const target = new EventTarget()
    const { setup, reportError } = createErrorReporting()
    const ready = setup(makeApp(), { dsn: DSN, load, target })

    reportError(new Error('before'))
    fail()

    expect(await ready).toBe(false)
    expect(() => reportError(new Error('after'))).not.toThrow()
    expect(() => target.dispatchEvent(new Event('error'))).not.toThrow()
  })
})
