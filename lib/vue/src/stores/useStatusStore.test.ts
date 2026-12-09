import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { useStatusStore } from './useStatusStore'

const tick = () => new Promise<void>(r => queueMicrotask(r))

describe('useStatusStore', () => {
  beforeEach(() => setActivePinia(createPinia()))

  it('asks about the union of the people shown, once per change, batched', async () => {
    const store = useStatusStore()
    const send = vi.fn().mockReturnValue(true)
    store.connect(send)
    expect(send).not.toHaveBeenCalled()

    store.register('a', ['2', '3'])
    store.register('b', ['3', '4', '0', ''])
    await tick()
    expect(send).toHaveBeenLastCalledWith('status.watch', { users: ['2', '3', '4'] })
    const calls = send.mock.calls.length

    store.register('b', ['4', '3'])
    await tick()
    expect(send).toHaveBeenCalledTimes(calls)

    store.unregister('a')
    await tick()
    expect(send).toHaveBeenLastCalledWith('status.watch', { users: ['3', '4'] })
  })

  it('keeps what the server says, offline as no status at all', () => {
    const store = useStatusStore()
    expect(
      store.handleRealtime({
        '@type': 'status',
        '@value': {
          people: [
            { id: '2', status: 'online' },
            { id: '3', status: 'away' },
          ],
        },
      }),
    ).toBe(true)
    expect(store.statusOf('2')).toBe('online')
    expect(store.statusOf('3')).toBe('away')

    store.handleRealtime({
      '@type': 'status',
      '@value': { people: [{ id: '2', status: 'offline' }] },
    })
    expect(store.statusOf('2')).toBe('')
    expect(store.handleRealtime({ '@type': 'presence', '@value': {} })).toBe(false)
  })

  it('says when this tab is away, and starts over on a new connection', async () => {
    const store = useStatusStore()
    const send = vi.fn().mockReturnValue(true)
    store.connect(send)
    store.setAway(true)
    await tick()
    expect(send).toHaveBeenLastCalledWith('status', { away: true })

    store.handleRealtime({
      '@type': 'status',
      '@value': { people: [{ id: '2', status: 'online' }] },
    })
    store.register('a', ['2'])
    const again = vi.fn().mockReturnValue(true)
    store.connect(again)
    expect(store.statusOf('2')).toBe('')
    expect(again).toHaveBeenCalledWith('status.watch', { users: ['2'] })
    expect(again).toHaveBeenCalledWith('status', { away: true })
  })

  it('sends nothing until the socket opens, then everything at once', async () => {
    const store = useStatusStore()
    const closed = vi.fn().mockReturnValue(false)
    store.connect(closed)
    store.register('a', ['2'])
    await tick()

    const open = vi.fn().mockReturnValue(true)
    store.connect(open)
    expect(open).toHaveBeenCalledWith('status.watch', { users: ['2'] })
    expect(open).not.toHaveBeenCalledWith('status', expect.anything())
  })
})
