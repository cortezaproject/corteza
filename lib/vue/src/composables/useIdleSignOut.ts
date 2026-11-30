import {
  getCurrentInstance,
  onBeforeUnmount,
  onMounted,
  ref,
  toValue,
  type MaybeRefOrGetter,
} from 'vue'
import { allowUnload } from './useUnsavedGuard'

// The shortest idle timeout that runs; a shorter one counts as off.
export const IDLE_MIN_SECONDS = 120

// How long the warning counts down before the person is signed out.
export const IDLE_WARN_SECONDS = 60

// The last activity in any of this browser's tabs, as epoch milliseconds.
const STORE_KEY = 'auth.last-activity'

// How often a tab writes its activity for the others to read.
const SHARE_MS = 5000

const ACTIVITY_EVENTS = [
  'pointerdown',
  'pointermove',
  'keydown',
  'wheel',
  'scroll',
  'touchstart',
] as const

interface AutoLogoutSetting {
  enabled?: boolean
  timeout?: number | string
}

// The idle timeout in seconds the auto logout setting asks for: 0 when it is
// off, unset or under IDLE_MIN_SECONDS.
export function idleTimeoutSeconds(setting?: AutoLogoutSetting | null): number {
  if (!setting?.enabled) return 0
  const seconds = Number(setting.timeout) || 0
  return seconds >= IDLE_MIN_SECONDS ? seconds : 0
}

interface IdleSignOutOptions {
  /** The idle timeout in seconds; 0 turns the watch off. */
  timeout: MaybeRefOrGetter<number>
  /** Signs the person out; called once. */
  onSignOut: () => void
  storage?: Storage
  target?: Window
}

// Signs a person out once no tab of this browser has seen activity for
// `timeout` seconds: `warning` holds for the last IDLE_WARN_SECONDS, with
// `secondsLeft` counting down, and only `stay()` ends it, in every tab.
// Leaving skips the unsaved-changes prompt.
export function useIdleSignOut(options: IdleSignOutOptions) {
  const { timeout, onSignOut } = options
  const storage = options.storage ?? window.localStorage
  const target = options.target ?? window

  const warning = ref(false)
  const secondsLeft = ref(0)

  let lastActivity = Date.now()
  let sharedAt = 0
  let signedOut = false
  let ticker: ReturnType<typeof setInterval> | undefined

  function readShared(): number {
    try {
      return Number(storage.getItem(STORE_KEY)) || 0
    } catch {
      return 0
    }
  }

  function share(now: number) {
    sharedAt = now
    try {
      storage.setItem(STORE_KEY, String(now))
    } catch {
      // a tab that cannot write still times out on its own activity
    }
  }

  function record(force = false) {
    const now = Date.now()
    lastActivity = now
    if (force || now - sharedAt >= SHARE_MS) share(now)
  }

  // Activity while the warning shows does not count: only stay() does.
  function onActivity() {
    if (!warning.value) record()
  }

  function signOut() {
    if (signedOut) return
    signedOut = true
    stop()
    allowUnload()
    onSignOut()
  }

  function tick() {
    if (signedOut) return
    const limit = Number(toValue(timeout)) || 0
    if (limit <= 0) {
      warning.value = false
      return
    }

    const idle = (Date.now() - Math.max(lastActivity, readShared())) / 1000
    if (idle >= limit + IDLE_WARN_SECONDS) {
      signOut()
    } else if (idle >= limit) {
      secondsLeft.value = Math.ceil(limit + IDLE_WARN_SECONDS - idle)
      warning.value = true
    } else {
      warning.value = false
    }
  }

  function stay() {
    record(true)
    warning.value = false
  }

  function onVisible() {
    if (target.document?.visibilityState !== 'hidden') tick()
  }

  function start() {
    record(true)
    ACTIVITY_EVENTS.forEach(e => target.addEventListener(e, onActivity, { passive: true }))
    target.document?.addEventListener('visibilitychange', onVisible)
    ticker = setInterval(tick, 1000)
  }

  function stop() {
    if (ticker !== undefined) clearInterval(ticker)
    ticker = undefined
    ACTIVITY_EVENTS.forEach(e => target.removeEventListener(e, onActivity))
    target.document?.removeEventListener('visibilitychange', onVisible)
  }

  if (getCurrentInstance()) {
    onMounted(start)
    onBeforeUnmount(stop)
  } else {
    start()
  }

  return { warning, secondsLeft, stay, signOut, stop }
}
