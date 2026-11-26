import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { Auth } from './auth'

const REFRESH_TOKEN = 'auth.refresh-token'

function storage(): Storage {
  const held: Record<string, string> = {}
  return {
    get length() {
      return Object.keys(held).length
    },
    key: (i: number) => Object.keys(held)[i] ?? null,
    getItem: (k: string) => (k in held ? held[k] : null),
    setItem: (k: string, v: string) => {
      held[k] = String(v)
    },
    removeItem: (k: string) => {
      delete held[k]
    },
    clear: () => Object.keys(held).forEach(k => delete held[k]),
  } as Storage
}

const token = (n: number) => ({
  aud: 'a',
  sub: '42',
  scope: 'profile api',
  access_token: `access-${n}`,
  refresh_token: `refresh-${n}`,
  expires_in: 100,
})

const offline = () => Object.assign(new Error('Network Error'), { code: 'ERR_NETWORK' })
const refusal = () =>
  Object.assign(new Error('Request failed with status code 400'), {
    response: { status: 400, data: { error: 'invalid_grant' } },
  })

function setup(registerEventListener: (..._args: any[]) => void = () => {}) {
  const sessionStorage = storage()
  const location = {
    assign: vi.fn(),
    toString: () => 'http://localhost/compose',
  } as unknown as Location

  const auth = new Auth({
    app: 'unify',
    verbose: false,
    authURL: 'http://localhost/auth',
    callbackURL: 'http://localhost/auth/callback',
    entrypointURL: 'http://localhost/compose',
    location,
    sessionStorage,
    refreshFactor: 0.75,
    registerEventListener: registerEventListener as any,
  })

  const exchange = vi.fn()
  ;(auth as any).oauth2token = exchange
  // signed in, with the token's own refresh due after 75 of its 100 seconds
  ;(auth as any).procTokenResponse(token(1))

  return { auth, exchange, location, sessionStorage }
}

describe('Auth scheduled refresh', () => {
  beforeEach(() => {
    vi.useFakeTimers()
  })

  afterEach(() => {
    vi.clearAllTimers()
    vi.useRealTimers()
  })

  it('takes a new token when it is due', async () => {
    const { auth, exchange, location, sessionStorage } = setup()
    exchange.mockResolvedValue(token(2))

    await vi.advanceTimersByTimeAsync(75000)

    expect(exchange).toHaveBeenCalledWith({ refresh_token: 'refresh-1' })
    expect(auth.accessToken).toBe('access-2')
    expect(sessionStorage.getItem(REFRESH_TOKEN)).toBe('refresh-2')
    expect(location.assign).not.toHaveBeenCalled()
  })

  it('keeps the person on the page when the server cannot be reached', async () => {
    const { auth, exchange, location, sessionStorage } = setup()
    exchange.mockRejectedValue(offline())

    await vi.advanceTimersByTimeAsync(75000)

    expect(exchange).toHaveBeenCalledTimes(1)
    expect(location.assign).not.toHaveBeenCalled()
    expect(auth.accessToken).toBe('access-1')
    expect(sessionStorage.getItem(REFRESH_TOKEN)).toBe('refresh-1')
  })

  it('asks again later, and carries on once the server answers', async () => {
    const { auth, exchange, location } = setup()
    exchange.mockRejectedValueOnce(offline()).mockResolvedValue(token(2))

    await vi.advanceTimersByTimeAsync(75000)
    await vi.advanceTimersByTimeAsync(30000)

    expect(exchange).toHaveBeenCalledTimes(2)
    expect(auth.accessToken).toBe('access-2')
    expect(location.assign).not.toHaveBeenCalled()
  })

  it('starts the sign-in flow when the server turns the token down', async () => {
    const { exchange, location } = setup()
    exchange.mockRejectedValue(refusal())

    await vi.advanceTimersByTimeAsync(75000)

    expect(location.assign).toHaveBeenCalledTimes(1)
    expect(String((location.assign as any).mock.calls[0][0])).toContain('/oauth2/default-client')
  })

  it('exchanges once when a refused request asks at the same moment', async () => {
    const { auth, exchange, location } = setup()
    let answer: (_t: unknown) => void = () => {}
    exchange.mockReturnValue(new Promise(resolve => (answer = resolve)))

    await vi.advanceTimersByTimeAsync(75000)
    const asked = auth.refresh()
    answer(token(2))

    expect(await asked).toBe(true)
    expect(exchange).toHaveBeenCalledTimes(1)
    expect(auth.accessToken).toBe('access-2')
    expect(location.assign).not.toHaveBeenCalled()
  })
})

describe('Auth refresh', () => {
  it('answers false, and stays, when the server cannot be reached', async () => {
    vi.useFakeTimers()
    const { auth, exchange, location } = setup()
    exchange.mockRejectedValue(offline())

    expect(await auth.refresh()).toBe(false)
    expect(location.assign).not.toHaveBeenCalled()
    vi.clearAllTimers()
    vi.useRealTimers()
  })
})

describe('Auth sign-in flow state', () => {
  beforeEach(() => {
    vi.useFakeTimers()
  })

  afterEach(() => {
    vi.restoreAllMocks()
    vi.clearAllTimers()
    vi.useRealTimers()
  })

  it('takes the state from the crypto random source, as hex', () => {
    const { auth, location, sessionStorage } = setup()
    const random = vi.spyOn(Math, 'random')
    const crypto = vi
      .spyOn(globalThis.crypto, 'getRandomValues')
      .mockImplementation(<T extends ArrayBufferView | null>(a: T): T => {
        ;(a as unknown as Uint8Array).set(Array.from({ length: 16 }, (_, i) => i * 17))
        return a
      })

    auth.startAuthenticationFlow()

    const state = '00112233445566778899aabbccddeeff'
    expect(crypto).toHaveBeenCalledTimes(1)
    expect(random).not.toHaveBeenCalled()
    const url = new URL(String((location.assign as any).mock.calls[0][0]))
    expect(url.searchParams.get('state')).toBe(state)
    expect(sessionStorage.getItem(`auth.state.${state}.location`)).toBe('http://localhost/compose')
  })
})

describe('Auth page listeners', () => {
  const FINAL = 'auth.state.final'

  beforeEach(() => {
    vi.useFakeTimers()
  })

  afterEach(() => {
    vi.clearAllTimers()
    vi.useRealTimers()
  })

  function bound() {
    const handlers: Record<string, (_ev: any) => void> = {}
    const register = vi.fn((type: string, fn: (_ev: any) => void) => {
      handlers[type] = fn
    })
    const ctx = setup(register)
    ctx.auth.bindListeners()
    return { ...ctx, handlers, register }
  }

  it('binds nothing that keeps the page out of the back/forward cache', () => {
    const { register } = bound()

    expect(register.mock.calls.map(c => c[0]).sort()).toEqual(['pagehide', 'pageshow'])
  })

  it('drops the tab flag as the page goes, and sets it again when it comes back', () => {
    const { handlers, sessionStorage } = bound()
    sessionStorage.setItem(FINAL, '1')

    handlers.pagehide({ persisted: true })
    expect(sessionStorage.getItem(FINAL)).toBeNull()

    handlers.pageshow({ persisted: true })
    expect(sessionStorage.getItem(FINAL)).not.toBeNull()
  })

  it('leaves the flag to handle() on a fresh load', () => {
    const { handlers, sessionStorage } = bound()

    handlers.pageshow({ persisted: false })

    expect(sessionStorage.getItem(FINAL)).toBeNull()
  })
})

describe('Auth completeFinalState', () => {
  beforeEach(() => {
    vi.useFakeTimers()
  })

  afterEach(() => {
    vi.clearAllTimers()
    vi.useRealTimers()
  })

  it('removes every stale flow location, side by side, and nothing else', () => {
    const { auth, sessionStorage } = setup()
    sessionStorage.setItem('auth.flow-started', '2')
    sessionStorage.setItem('auth.state.aaa.location', 'x')
    sessionStorage.setItem('auth.state.bbb.location', 'x')
    sessionStorage.setItem('auth.state.ccc.location', 'x')
    sessionStorage.setItem('unrelated', 'kept')

    auth.completeFinalState()

    expect(sessionStorage.getItem('auth.flow-started')).toBeNull()
    expect(sessionStorage.getItem('auth.state.aaa.location')).toBeNull()
    expect(sessionStorage.getItem('auth.state.bbb.location')).toBeNull()
    expect(sessionStorage.getItem('auth.state.ccc.location')).toBeNull()
    expect(sessionStorage.getItem('unrelated')).toBe('kept')
    expect(sessionStorage.getItem(REFRESH_TOKEN)).toBe('refresh-1')
  })
})
