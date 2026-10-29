import { describe, it, expect, vi } from 'vitest'
import axios, { AxiosError, type AxiosAdapter, type InternalAxiosRequestConfig } from 'axios'
import { retryOn401 } from './human-api'
import { Auth } from './auth'

// A server that accepts only the token named good, and records what it saw.
function makeClient(good: { token: string }) {
  const seen: string[] = []
  const adapter: AxiosAdapter = async (config: InternalAxiosRequestConfig) => {
    const auth = String(config.headers.get('Authorization') ?? '')
    seen.push(auth)
    const response = { data: { ok: true }, status: 200, statusText: 'OK', headers: {}, config }
    if (auth !== `Bearer ${good.token}`) {
      throw new AxiosError('Unauthorized', 'ERR_BAD_REQUEST', config, null, {
        ...response,
        status: 401,
        statusText: 'Unauthorized',
      })
    }
    return response
  }

  let current = 'old'
  const client = {
    api: () => axios.create({ adapter, headers: { Authorization: `Bearer ${current}` } }),
    setToken: (t: string) => (current = t),
    current: () => current,
  }
  return { client, seen }
}

describe('retryOn401', () => {
  it('takes a new token once and sends the refused request again', async () => {
    const good = { token: 'new' }
    const { client, seen } = makeClient(good)
    const refresh = vi.fn(async () => {
      client.setToken('new')
      return true
    })
    retryOn401(client, client.current, refresh)

    const res = await client.api().get('/compose/namespace/1')
    expect(res.status).toBe(200)
    expect(refresh).toHaveBeenCalledTimes(1)
    expect(seen).toEqual(['Bearer old', 'Bearer new'])
  })

  it('gives up when the refresh fails, and never retries twice', async () => {
    const { client, seen } = makeClient({ token: 'never' })
    retryOn401(client, client.current, async () => false)
    await expect(client.api().get('/x')).rejects.toMatchObject({ response: { status: 401 } })
    expect(seen).toHaveLength(1)

    const again = makeClient({ token: 'never' })
    retryOn401(again.client, again.client.current, async () => true)
    await expect(again.client.api().get('/x')).rejects.toMatchObject({ response: { status: 401 } })
    expect(again.seen).toHaveLength(2)
  })
})

describe('Auth.refresh', () => {
  function makeAuth(store: Record<string, string>) {
    const sessionStorage = {
      getItem: (k: string) => store[k] ?? null,
      setItem: (k: string, v: string) => (store[k] = v),
      removeItem: (k: string) => delete store[k],
      key: () => null,
      length: 0,
    } as unknown as Storage
    return new Auth({
      app: 'test',
      authURL: 'http://x/auth',
      callbackURL: 'http://x/cb',
      entrypointURL: 'http://x/',
      location: window.location,
      sessionStorage,
      refreshFactor: 0.75,
      registerEventListener: () => {},
    } as never)
  }

  it('shares one exchange between every caller that asks while it runs', async () => {
    const auth = makeAuth({ 'auth.refresh-token': 'r1' })
    let resolve!: () => void
    const exchange = vi
      .spyOn(auth as never as { exchangeRefresh: () => Promise<unknown> }, 'exchangeRefresh')
      .mockImplementation(() => new Promise(r => (resolve = () => r(null))))

    const a = auth.refresh()
    const b = auth.refresh()
    resolve()
    expect(await a).toBe(true)
    expect(await b).toBe(true)
    expect(exchange).toHaveBeenCalledTimes(1)
  })

  it('has nothing to refresh with and no refresh token', async () => {
    expect(await makeAuth({}).refresh()).toBe(false)
  })
})
