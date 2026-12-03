import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { SIGN_IN_MESSAGE, authOrigin, watchSignIn } from './signInWindow'

const ORIGIN = 'http://localhost:1543'

const popupStub = () => ({ closed: false, close: vi.fn() })

const post = (source, data, origin = ORIGIN) =>
  window.dispatchEvent(new MessageEvent('message', { source, data, origin }))

describe('watchSignIn', () => {
  beforeEach(() => vi.useFakeTimers())
  afterEach(() => vi.useRealTimers())

  it('ends at once with the reason the window posts, leaving it open', async () => {
    const popup = popupStub()
    const landed = vi.fn().mockResolvedValue(null)
    const result = watchSignIn(popup, { origin: ORIGIN, landed })

    post(popup, { type: SIGN_IN_MESSAGE, ok: false, reason: 'You cancelled.' })

    await expect(result).resolves.toEqual({ ok: false, reason: 'You cancelled.' })
    expect(popup.close).not.toHaveBeenCalled()
  })

  it('ignores a message from another window, another origin or of another kind', async () => {
    const popup = popupStub()
    const landed = vi.fn().mockResolvedValue(null)
    const settled = vi.fn()
    watchSignIn(popup, { origin: ORIGIN, landed, timeout: 10_000 }).then(settled)

    post(popupStub(), { type: SIGN_IN_MESSAGE, ok: false, reason: 'other window' })
    post(popup, { type: SIGN_IN_MESSAGE, ok: false, reason: 'other origin' }, 'http://evil.test')
    post(popup, { type: 'something-else', ok: false })
    await vi.advanceTimersByTimeAsync(0)
    expect(settled).not.toHaveBeenCalled()

    await vi.advanceTimersByTimeAsync(10_000)
    expect(settled).toHaveBeenCalledWith({ ok: false, reason: '' })
  })

  it('reads the connection as soon as the window posts success', async () => {
    const popup = popupStub()
    const cc = { configurationID: '42' }
    const landed = vi.fn().mockResolvedValue(cc)
    const result = watchSignIn(popup, { origin: ORIGIN, landed })

    post(popup, { type: SIGN_IN_MESSAGE, ok: true, reason: '' })

    await expect(result).resolves.toEqual({ ok: true, cc })
    expect(landed).toHaveBeenCalledTimes(1)
    expect(popup.close).toHaveBeenCalled()
  })

  it('still ends signed in when the window cannot post', async () => {
    const popup = popupStub()
    const cc = { configurationID: '42' }
    const landed = vi.fn().mockResolvedValueOnce(null).mockResolvedValue(cc)
    const result = watchSignIn(popup, { origin: ORIGIN, landed })

    await vi.advanceTimersByTimeAsync(3000)
    await expect(result).resolves.toEqual({ ok: true, cc })
  })

  it('ends without a reason when the window is closed first', async () => {
    const popup = popupStub()
    const landed = vi.fn().mockResolvedValue(null)
    const result = watchSignIn(popup, { origin: ORIGIN, landed })

    popup.closed = true
    await vi.advanceTimersByTimeAsync(1500)
    await expect(result).resolves.toEqual({ ok: false, reason: '' })
  })
})

describe('authOrigin', () => {
  it('is the origin of the auth address', () => {
    expect(authOrigin('http://localhost:1543/auth')).toBe('http://localhost:1543')
  })
})
