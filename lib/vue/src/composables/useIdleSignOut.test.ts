import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { ref } from 'vue'

const unload = vi.hoisted(() => ({ allow: vi.fn() }))
vi.mock('./useUnsavedGuard', () => ({ allowUnload: unload.allow }))
import {
  useIdleSignOut,
  idleTimeoutSeconds,
  IDLE_MIN_SECONDS,
  IDLE_WARN_SECONDS,
} from './useIdleSignOut'

// A Storage shared by the "tabs" of one test, as localStorage is.
function memoryStorage(): Storage {
  const m = new Map<string, string>()
  return {
    get length() {
      return m.size
    },
    clear: () => m.clear(),
    getItem: k => m.get(k) ?? null,
    key: i => [...m.keys()][i] ?? null,
    removeItem: k => void m.delete(k),
    setItem: (k, v) => void m.set(k, String(v)),
  }
}

// A window of its own per tab: activity events reach only that tab.
function fakeTab() {
  const t = new EventTarget() as EventTarget & { document: EventTarget }
  t.document = new EventTarget()
  return t as unknown as Window
}

const seconds = (s: number) => vi.advanceTimersByTime(s * 1000)

describe('idleTimeoutSeconds', () => {
  it('is the timeout when on and at least the minimum', () => {
    expect(idleTimeoutSeconds({ enabled: true, timeout: 1800 })).toBe(1800)
    expect(idleTimeoutSeconds({ enabled: true, timeout: '600' })).toBe(600)
    expect(idleTimeoutSeconds({ enabled: true, timeout: IDLE_MIN_SECONDS })).toBe(IDLE_MIN_SECONDS)
  })

  it('is 0 when off, unset or under the minimum', () => {
    expect(idleTimeoutSeconds({ enabled: false, timeout: 1800 })).toBe(0)
    expect(idleTimeoutSeconds({ enabled: true, timeout: 0 })).toBe(0)
    expect(idleTimeoutSeconds({ enabled: true, timeout: IDLE_MIN_SECONDS - 1 })).toBe(0)
    expect(idleTimeoutSeconds(undefined)).toBe(0)
    expect(idleTimeoutSeconds(null)).toBe(0)
  })
})

describe('useIdleSignOut', () => {
  let storage: Storage
  const stops: Array<() => void> = []

  function tab(timeout = 300, target = fakeTab()) {
    const onSignOut = vi.fn()
    const idle = useIdleSignOut({ timeout: ref(timeout), onSignOut, storage, target })
    stops.push(idle.stop)
    return { ...idle, onSignOut, target }
  }

  beforeEach(() => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2026-11-30T12:00:00Z'))
    storage = memoryStorage()
  })

  afterEach(() => {
    stops.splice(0).forEach(s => s())
    vi.useRealTimers()
  })

  it('warns at the timeout and signs out once the countdown ends', () => {
    const t = tab(300)
    seconds(299)
    expect(t.warning.value).toBe(false)

    seconds(1)
    expect(t.warning.value).toBe(true)
    expect(t.secondsLeft.value).toBe(IDLE_WARN_SECONDS)
    expect(t.onSignOut).not.toHaveBeenCalled()

    seconds(IDLE_WARN_SECONDS - 1)
    expect(t.secondsLeft.value).toBe(1)
    expect(t.onSignOut).not.toHaveBeenCalled()

    seconds(1)
    expect(t.onSignOut).toHaveBeenCalledTimes(1)
    seconds(30)
    expect(t.onSignOut).toHaveBeenCalledTimes(1)
  })

  it('restarts the wait on activity before the warning', () => {
    const t = tab(300)
    seconds(250)
    t.target.dispatchEvent(new Event('keydown'))
    seconds(250)
    expect(t.warning.value).toBe(false)
    seconds(60)
    expect(t.warning.value).toBe(true)
  })

  it('ignores activity while the warning shows; only stay() ends it', () => {
    const t = tab(300)
    seconds(310)
    expect(t.warning.value).toBe(true)

    t.target.dispatchEvent(new Event('pointermove'))
    seconds(1)
    expect(t.warning.value).toBe(true)

    t.stay()
    expect(t.warning.value).toBe(false)
    seconds(299)
    expect(t.warning.value).toBe(false)
    expect(t.onSignOut).not.toHaveBeenCalled()
  })

  it('keeps an idle tab signed in while another tab is active', () => {
    const idleTab = tab(300)
    const busyTab = tab(300)
    for (let i = 0; i < 20; i++) {
      seconds(30)
      busyTab.target.dispatchEvent(new Event('pointerdown'))
    }
    seconds(1)
    expect(idleTab.warning.value).toBe(false)
    expect(idleTab.onSignOut).not.toHaveBeenCalled()
  })

  it('ends the warning in every tab when one stays', () => {
    const a = tab(300)
    const b = tab(300)
    seconds(310)
    expect(a.warning.value && b.warning.value).toBe(true)

    a.stay()
    seconds(1)
    expect(b.warning.value).toBe(false)
  })

  it('signs out at once a tab that wakes past the countdown', () => {
    const t = tab(300)
    vi.setSystemTime(Date.now() + 2 * 3600 * 1000)
    seconds(1)
    expect(t.onSignOut).toHaveBeenCalledTimes(1)
  })

  it('does nothing while the timeout is 0', () => {
    const t = tab(0)
    seconds(3600)
    expect(t.warning.value).toBe(false)
    expect(t.onSignOut).not.toHaveBeenCalled()
  })

  it('lets the page leave past the unsaved-changes prompt, before signing out', () => {
    unload.allow.mockClear()
    const t = tab(300)
    t.onSignOut.mockImplementation(() => expect(unload.allow).toHaveBeenCalledTimes(1))
    seconds(300 + IDLE_WARN_SECONDS - 1)
    expect(unload.allow).not.toHaveBeenCalled()
    seconds(1)
    expect(t.onSignOut).toHaveBeenCalledTimes(1)
  })
})
