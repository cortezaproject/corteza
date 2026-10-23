import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { TYPING_HOLD, usePresenceStore } from './usePresenceStore'

describe('usePresenceStore', () => {
  beforeEach(() => setActivePinia(createPinia()))

  const place = (resources: string[], extra: Record<string, string> = {}) => ({
    resources,
    section: '',
    container: '',
    label: '',
    activity: 'viewing',
    ...extra,
  })

  it('declares the union of what the screens have open, only when it changes', () => {
    const store = usePresenceStore()
    const send = vi.fn().mockReturnValue(true)
    store.connect(send)
    expect(send).toHaveBeenLastCalledWith('presence', place([]))

    store.register('a', ['m/1', 'p/2'])
    expect(send).toHaveBeenLastCalledWith('presence', place(['m/1', 'p/2']))

    const calls = send.mock.calls.length
    store.register('b', ['p/2'])
    expect(send).toHaveBeenCalledTimes(calls)

    store.register('b', ['p/2', 'c/3'])
    expect(send).toHaveBeenLastCalledWith('presence', place(['c/3', 'm/1', 'p/2']))

    store.unregister('a')
    expect(send).toHaveBeenLastCalledWith('presence', place(['c/3', 'p/2']))
    store.unregister('b')
    expect(send).toHaveBeenLastCalledWith('presence', place([]))
  })

  it("declares the shell's place and whether a screen is editing", () => {
    const store = usePresenceStore()
    const send = vi.fn().mockReturnValue(true)
    store.connect(send)

    store.setPlace({ section: 'compose', container: 'ns/1', label: 'Tickets' })
    expect(send).toHaveBeenLastCalledWith(
      'presence',
      place([], { section: 'compose', container: 'ns/1', label: 'Tickets' }),
    )

    // What is not given stays.
    store.setPlace({ label: 'Ticket 7' })
    expect(store.place).toEqual({ section: 'compose', container: 'ns/1', label: 'Ticket 7' })

    store.register('a', ['r/7'])
    store.setEditing('a', true)
    expect(store.activity).toBe('editing')
    expect(send.mock.lastCall?.[1]).toMatchObject({ resources: ['r/7'], activity: 'editing' })

    // A screen that leaves stops editing.
    store.unregister('a')
    expect(send.mock.lastCall?.[1]).toMatchObject({ resources: [], activity: 'viewing' })
  })

  it('holds the declaration until the socket is open, and repeats it on reconnect', () => {
    const store = usePresenceStore()
    const closed = vi.fn().mockReturnValue(false)
    store.connect(closed)
    store.register('a', ['m/1'])
    expect(store.declared).toBe('')

    const open = vi.fn().mockReturnValue(true)
    store.connect(open)
    expect(open).toHaveBeenLastCalledWith('presence', place(['m/1']))

    // The server forgets a session on reconnect, so the same place goes again.
    const again = vi.fn().mockReturnValue(true)
    store.connect(again)
    expect(again).toHaveBeenLastCalledWith('presence', place(['m/1']))
  })

  it('takes the people the server reports, each message replacing the last', () => {
    const store = usePresenceStore()
    store.connect(() => true)

    expect(
      store.handleRealtime({
        '@type': 'presence',
        '@value': {
          people: [
            {
              id: '200',
              name: 'Bo Kranjc',
              level: 'resource',
              resource: 'm/1',
              activity: 'editing',
            },
            { id: '300', level: 'container', label: 'Ticket', resource: 'm/2' },
            { id: '400', level: 'nonsense' },
            { level: 'section' },
          ],
        },
      }),
    ).toBe(true)
    expect(store.people).toEqual([
      { id: '200', name: 'Bo Kranjc', level: 'resource', resource: 'm/1', activity: 'editing' },
      { id: '300', level: 'container', label: 'Ticket', resource: 'm/2' },
      { id: '400', level: 'section' },
    ])
    expect(store.nameOf('200')).toBe('Bo Kranjc')
    expect(store.nameOf('300')).toBeUndefined()

    // The same people again leave the list as it is.
    const before = store.people
    store.handleRealtime({
      '@type': 'presence',
      '@value': {
        people: [
          { id: '200', name: 'Bo Kranjc', level: 'resource', resource: 'm/1', activity: 'editing' },
          { id: '300', level: 'container', label: 'Ticket', resource: 'm/2' },
          { id: '400', level: 'section' },
        ],
      },
    })
    expect(store.people).toBe(before)

    store.handleRealtime({ '@type': 'presence', '@value': { people: [] } })
    expect(store.people).toEqual([])
    // A name once heard stays known.
    expect(store.nameOf('200')).toBe('Bo Kranjc')

    expect(store.handleRealtime({ '@type': 'notification', '@value': {} })).toBe(false)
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

  it('keeps who is typing in a thread, in the order they started, until they stop or go quiet', () => {
    vi.useFakeTimers()
    const store = usePresenceStore()
    const ping = (userID: string, extra: Record<string, unknown> = {}) =>
      store.handleRealtime({
        '@type': 'typing',
        '@value': { resource: 'r/7', thread: 'm/5', userID, ...extra },
      })

    expect(ping('200', { name: 'Bo' })).toBe(true)
    vi.advanceTimersByTime(500)
    ping('300')
    vi.advanceTimersByTime(500)
    ping('200')
    expect(store.typingOn('r/7', 'm/5')).toEqual([
      { id: '200', name: 'Bo' },
      { id: '300', name: undefined },
    ])
    expect(store.typingOn('r/7', 'm/6')).toEqual([])

    ping('300', { stop: true })
    expect(store.typingOn('r/7', 'm/5').map(p => p.id)).toEqual(['200'])

    // Bo's last ping was at 1s; nothing follows it.
    vi.advanceTimersByTime(TYPING_HOLD - 1000)
    expect(store.typingOn('r/7', 'm/5').map(p => p.id)).toEqual(['200'])
    vi.advanceTimersByTime(1000)
    expect(store.typingOn('r/7', 'm/5')).toEqual([])
    vi.useRealTimers()
  })

  it('sends a typing ping or a stop over the socket', () => {
    const store = usePresenceStore()
    expect(store.sendTyping('r/7', 'm/5')).toBe(false)
    const send = vi.fn().mockReturnValue(true)
    store.connect(send)
    expect(store.sendTyping('r/7', 'm/5')).toBe(true)
    expect(send).toHaveBeenLastCalledWith('typing', { resource: 'r/7', thread: 'm/5' })
    store.sendTyping('r/7', 'm/5', true)
    expect(send).toHaveBeenLastCalledWith('typing', { resource: 'r/7', thread: 'm/5', stop: true })
  })
})
