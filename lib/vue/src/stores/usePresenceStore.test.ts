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

    // Names ride beside the IDs and are kept for whoever asks.
    store.handleRealtime({
      '@type': 'presence',
      '@value': { resource: 'm/1', users: ['100', '200'], names: { '200': 'Bo Kranjc' } },
    })
    expect(store.nameOf('200')).toBe('Bo Kranjc')
    expect(store.nameOf('100')).toBeUndefined()

    store.unregister('a')
    expect(store.usersOn('m/1')).toEqual([])
  })

  it('keeps the latest write by somebody else per open resource, and lets a screen take it or dismiss it', async () => {
    const store = usePresenceStore()
    store.connect(() => true)
    const reloadA = vi.fn().mockResolvedValue(undefined)
    const reloadB = vi.fn().mockResolvedValue(undefined)
    store.register('a', ['m/1'], reloadA)
    store.register('b', ['m/1', 'p/2'], reloadB)

    const change = (resource: string, at: string, actorID = '200') =>
      store.handleRealtime({
        '@type': 'resource.changed',
        '@value': { resource, action: 'update', actorID, at },
      })

    // A change to something nobody here has open is dropped.
    expect(change('x/9', '2026-10-20T10:00:00Z')).toBe(true)
    expect(store.latestChange).toBeNull()

    change('m/1', '2026-10-20T10:00:00Z')
    change('p/2', '2026-10-20T10:05:00Z', '300')
    expect(store.latestChange).toMatchObject({ resource: 'p/2', actorID: '300' })

    store.dismiss('p/2')
    expect(store.latestChange).toMatchObject({ resource: 'm/1', actorID: '200' })

    // Reload runs every screen with the resource open, then forgets the change.
    await store.reload('m/1')
    expect(reloadA).toHaveBeenCalledTimes(1)
    expect(reloadB).toHaveBeenCalledTimes(1)
    expect(store.latestChange).toBeNull()

    // A screen that registers again has loaded afresh: its changes are gone.
    change('m/1', '2026-10-20T10:10:00Z')
    store.register('a', ['m/1'], reloadA)
    expect(store.latestChange).toBeNull()

    // Leaving the last screen on a resource drops its change too.
    change('p/2', '2026-10-20T10:20:00Z')
    store.unregister('b')
    expect(store.latestChange).toBeNull()
  })
})
