import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { defineComponent, nextTick, ref } from 'vue'
import { mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { TYPING_IDLE, TYPING_PING_EVERY, useTyping } from './useTyping'
import { usePresenceStore } from '../stores/usePresenceStore'

function mountWith(thread = ref('m/5')) {
  const pinia = createPinia()
  let api!: ReturnType<typeof useTyping>
  const Host = defineComponent({
    setup() {
      api = useTyping(() => 'r/7', thread)
      return () => null
    },
  })
  const w = mount(Host, { global: { plugins: [pinia] } })
  const store = usePresenceStore(pinia)
  const send = vi.fn().mockReturnValue(true)
  store.connect(send)
  send.mockClear()
  const typing = () => send.mock.calls.filter(c => c[0] === 'typing').map(c => c[1])
  return { w, store, api, typing }
}

const PING = { resource: 'r/7', thread: 'm/5' }
const STOP = { ...PING, stop: true }

describe('useTyping', () => {
  beforeEach(() => vi.useFakeTimers())
  afterEach(() => vi.useRealTimers())

  it('pings at once, then at most every few seconds while the typing goes on', () => {
    const { api, typing } = mountWith()
    api.typed()
    api.typed()
    expect(typing()).toEqual([PING])

    vi.advanceTimersByTime(TYPING_PING_EVERY)
    api.typed()
    expect(typing()).toEqual([PING, PING])
  })

  it('stops when told, after a pause, on another thread, and when unmounted', async () => {
    const thread = ref('m/5')
    const { w, api, typing } = mountWith(thread)

    // Never pinged: nothing to stop.
    api.stopped()
    expect(typing()).toEqual([])

    api.typed()
    api.stopped()
    expect(typing()).toEqual([PING, STOP])

    api.typed()
    vi.advanceTimersByTime(TYPING_IDLE)
    expect(typing()).toEqual([PING, STOP, PING, STOP])

    api.typed()
    thread.value = 'm/6'
    await nextTick()
    expect(typing()).toEqual([PING, STOP, PING, STOP, PING, STOP])

    api.typed()
    w.unmount()
    expect(typing().at(-1)).toEqual({ resource: 'r/7', thread: 'm/6', stop: true })
  })

  it('says who else is typing in the thread', () => {
    const { store, api } = mountWith()
    store.handleRealtime({
      '@type': 'typing',
      '@value': { resource: 'r/7', thread: 'm/5', userID: '200', name: 'Bo' },
    })
    expect(api.people.value).toEqual([{ id: '200', name: 'Bo' }])
  })
})
