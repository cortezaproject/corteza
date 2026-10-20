import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { usePresenceStore } from './usePresenceStore'

describe('usePresenceStore', () => {
  beforeEach(() => setActivePinia(createPinia()))

  it('declares the union of what the screens have open, only when it changes', () => {
    const store = usePresenceStore()
    const send = vi.fn().mockReturnValue(true)
    store.connect(send)
    expect(send).not.toHaveBeenCalled()

    store.register('a', ['m/1', 'p/2'])
    expect(send).toHaveBeenLastCalledWith('presence', { resources: ['m/1', 'p/2'] })

    store.register('b', ['p/2'])
    expect(send).toHaveBeenCalledTimes(1)

    store.register('b', ['p/2', 'c/3'])
    expect(send).toHaveBeenLastCalledWith('presence', { resources: ['c/3', 'm/1', 'p/2'] })

    store.unregister('a')
    expect(send).toHaveBeenLastCalledWith('presence', { resources: ['c/3', 'p/2'] })
    store.unregister('b')
    expect(send).toHaveBeenLastCalledWith('presence', { resources: [] })
  })

  it('holds the declaration until the socket is open, and repeats it on reconnect', () => {
    const store = usePresenceStore()
    const closed = vi.fn().mockReturnValue(false)
    store.connect(closed)
    store.register('a', ['m/1'])
    expect(store.declared).toEqual([])

    const open = vi.fn().mockReturnValue(true)
    store.connect(open)
    expect(open).toHaveBeenLastCalledWith('presence', { resources: ['m/1'] })
    expect(store.declared).toEqual(['m/1'])

    // The server forgets a session on reconnect, so the same set goes again.
    const again = vi.fn().mockReturnValue(true)
    store.connect(again)
    expect(again).toHaveBeenLastCalledWith('presence', { resources: ['m/1'] })
  })

  it('keeps who the server reports on an open resource and drops the rest', () => {
    const store = usePresenceStore()
    store.connect(() => true)
    store.register('a', ['m/1'])

    expect(
      store.handleRealtime({
        '@type': 'presence',
        '@value': { resource: 'm/1', users: ['100', 200] },
      }),
    ).toBe(true)
    expect(store.usersOn('m/1')).toEqual(['100', '200'])

    // A resource nothing here has open is not kept.
    store.handleRealtime({ '@type': 'presence', '@value': { resource: 'x/9', users: ['1'] } })
    expect(store.usersOn('x/9')).toEqual([])

    expect(store.handleRealtime({ '@type': 'notification', '@value': {} })).toBe(false)

    store.unregister('a')
    expect(store.usersOn('m/1')).toEqual([])
  })
})
