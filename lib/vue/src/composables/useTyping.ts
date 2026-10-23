import { computed, onBeforeUnmount, toValue, watch, type MaybeRefOrGetter } from 'vue'
import { usePresenceStore } from '../stores/usePresenceStore'

// How often a ping goes while the person keeps typing, and how long after
// the last keystroke they count as stopped.
export const TYPING_PING_EVERY = 3000
export const TYPING_IDLE = 4000

/**
 * Who else is writing into a thread on a resource this screen has open, and
 * how to say this person is:
 *
 *   const { people, typed, stopped } = useTyping(
 *     () => `corteza::compose:record/${nsID}/${moduleID}/${recordID}`,
 *     () => `corteza::compose:module/${nsID}/${commentModuleID}`,
 *   )
 *
 * `typed` on every change to what they are writing; `stopped` when it is sent
 * or cleared. A pause of `TYPING_IDLE` stops it too, and so does unmounting
 * or moving to another thread. The resource must be one the screen declares
 * through `usePresence`: the server passes a ping on only from a session that
 * has it open, and only to people who may read the thread.
 */
export function useTyping(resource: MaybeRefOrGetter<string>, thread: MaybeRefOrGetter<string>) {
  const store = usePresenceStore()

  // the resource and thread pinged since the last stop, and when
  let pinged: { resource: string; thread: string } | null = null
  let lastPing = 0
  let idle: ReturnType<typeof setTimeout> | undefined

  const people = computed(() => {
    const r = toValue(resource)
    const t = toValue(thread)
    return r && t ? store.typingOn(r, t) : []
  })

  function typed(): void {
    const r = toValue(resource)
    const t = toValue(thread)
    if (!r || !t) return
    clearTimeout(idle)
    idle = setTimeout(stopped, TYPING_IDLE)
    const now = Date.now()
    if (pinged && now - lastPing < TYPING_PING_EVERY) return
    if (store.sendTyping(r, t)) {
      pinged = { resource: r, thread: t }
      lastPing = now
    }
  }

  function stopped(): void {
    clearTimeout(idle)
    if (!pinged) return
    store.sendTyping(pinged.resource, pinged.thread, true)
    pinged = null
    lastPing = 0
  }

  watch(
    () => [toValue(resource), toValue(thread)],
    () => stopped(),
  )
  onBeforeUnmount(stopped)

  return { people, typed, stopped }
}
