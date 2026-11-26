import { describe, expect, it, vi } from 'vitest'
import { installChunkReload, isChunkError, makeChunkReload } from './chunkReload'

const memory = () => {
  const held = {}
  return {
    getItem: k => (k in held ? held[k] : null),
    setItem: (k, v) => {
      held[k] = String(v)
    },
  }
}

describe('isChunkError', () => {
  it('knows a missing screen file in each browser’s words', () => {
    expect(
      isChunkError(new TypeError('Failed to fetch dynamically imported module: /_assets/A.js')),
    ).toBe(true)
    expect(isChunkError(new TypeError('error loading dynamically imported module'))).toBe(true)
    expect(isChunkError(new TypeError('Importing a module script failed.'))).toBe(true)
    expect(isChunkError(new Error('Unable to preload CSS for /_assets/A.css'))).toBe(true)
  })

  it('leaves any other error alone', () => {
    expect(isChunkError(new Error('Request failed with status code 500'))).toBe(false)
    expect(isChunkError(undefined)).toBe(false)
  })
})

describe('makeChunkReload', () => {
  it('leaves for the screen being opened', () => {
    const leave = vi.fn()
    const reload = makeChunkReload({ storage: memory(), now: () => 100000, leave })

    expect(reload('/admin/users')).toBe(true)
    expect(leave).toHaveBeenCalledWith('/admin/users')
  })

  it('does not reload again when the file is still missing', () => {
    const leave = vi.fn()
    let time = 100000
    const reload = makeChunkReload({ storage: memory(), now: () => time, leave })

    reload('/admin/users')
    time += 2000
    expect(reload('/admin/users')).toBe(false)
    expect(leave).toHaveBeenCalledTimes(1)
  })

  it('reloads again for a later deploy', () => {
    const leave = vi.fn()
    let time = 100000
    const reload = makeChunkReload({ storage: memory(), now: () => time, leave })

    reload('/a')
    time += 60000
    expect(reload('/b')).toBe(true)
    expect(leave).toHaveBeenCalledTimes(2)
  })

  it('stays put when the reload cannot be remembered', () => {
    const leave = vi.fn()
    const storage = {
      getItem: () => null,
      setItem: () => {
        throw new Error('refused')
      },
    }

    expect(makeChunkReload({ storage, leave })('/a')).toBe(false)
    expect(leave).not.toHaveBeenCalled()
  })
})

describe('installChunkReload', () => {
  const setup = () => {
    let onError
    const router = {
      onError: fn => (onError = fn),
      resolve: path => ({ href: path }),
    }
    const listeners = {}
    const timers = []
    const win = {
      sessionStorage: memory(),
      location: { assign: vi.fn(), reload: vi.fn() },
      addEventListener: (type, fn) => (listeners[type] = fn),
      setTimeout: fn => timers.push(fn),
    }
    installChunkReload(router, { win })
    return { win, fail: (err, to) => onError(err, to), listeners, timers }
  }

  it('reloads at the target of a navigation whose file is gone', () => {
    const { win, fail } = setup()
    fail(new TypeError('Failed to fetch dynamically imported module'), { fullPath: '/taq/list' })

    expect(win.location.assign).toHaveBeenCalledWith('/taq/list')
  })

  it('ignores a navigation that failed for another reason', () => {
    const { win, fail } = setup()
    fail(new Error('boom'), { fullPath: '/taq/list' })

    expect(win.location.assign).not.toHaveBeenCalled()
    expect(win.location.reload).not.toHaveBeenCalled()
  })

  it('reloads in place for a lazy part that is not a navigation', () => {
    const { win, listeners, timers } = setup()
    listeners['vite:preloadError']()
    timers.forEach(fn => fn())

    expect(win.location.reload).toHaveBeenCalledTimes(1)
  })

  it('reloads once when a failed navigation reports both ways', () => {
    const { win, fail, listeners, timers } = setup()
    listeners['vite:preloadError']()
    fail(new TypeError('Failed to fetch dynamically imported module'), { fullPath: '/taq/list' })
    timers.forEach(fn => fn())

    expect(win.location.assign).toHaveBeenCalledTimes(1)
    expect(win.location.reload).not.toHaveBeenCalled()
  })
})
