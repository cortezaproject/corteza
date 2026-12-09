import { defineStore } from 'pinia'
import { computed, reactive, ref } from 'vue'

export type StatusSender = (type: string, value: unknown) => boolean

/** Where a person is, as the server tells it: with a tab, or away from all
 *  of theirs. Offline is no status at all. */
export type PersonStatus = 'online' | 'away'

/** How long a tab goes without input before its person counts as away
 *  from it. */
export const AWAY_AFTER = 5 * 60 * 1000

/**
 * Whether the people this tab shows are online or away, as the server tells
 * it. The screens that show a status register the people they show; all of
 * them are asked about as one list whenever it changes, and the server
 * answers only about the people this person shares a conversation with. The
 * shell gives the store the socket and tells it when this tab's person is
 * away from it.
 */
export const useStatusStore = defineStore('status', () => {
  // user id => their status; somebody missing is offline or not ours to know
  const states = reactive(new Map<string, PersonStatus>())

  // component key => the people it shows a status for
  const lists = reactive(new Map<string, string[]>())

  // whether this tab's person is away from it
  const away = ref(false)

  // how long without input makes this tab away; the shell's tracker reads it
  const awayAfter = ref(AWAY_AFTER)

  let send: StatusSender | null = null
  let sentWatch = ''
  let sentAway = false
  let queued = false

  const watched = computed(() => {
    const all = new Set<string>()
    for (const ids of lists.values()) for (const id of ids) if (id && id !== '0') all.add(id)
    return [...all].sort()
  })

  // Tells the server what changed: the people watched and whether this tab
  // is away. Nothing is sent while the socket is not open yet.
  function flush(): void {
    queued = false
    if (!send) return
    const users = watched.value
    const key = users.join(',')
    if (key !== sentWatch && send('status.watch', { users })) sentWatch = key
    if (away.value !== sentAway && send('status', { away: away.value })) sentAway = away.value
  }

  // Many avatars register as one list renders; they are asked about together.
  function schedule(): void {
    if (queued) return
    queued = true
    queueMicrotask(flush)
  }

  // On every (re)connect the server starts from nothing: the people are
  // asked about again and an away tab says so again.
  function connect(sender: StatusSender): void {
    send = sender
    sentWatch = ''
    sentAway = false
    states.clear()
    flush()
  }

  function register(key: string, ids: string[]): void {
    lists.set(key, [...ids])
    schedule()
  }

  function unregister(key: string): void {
    lists.delete(key)
    schedule()
  }

  function setAway(on: boolean): void {
    away.value = on
    schedule()
  }

  function statusOf(id: string): PersonStatus | '' {
    return states.get(String(id)) || ''
  }

  // Applies a status message; true when it was one.
  function handleRealtime(msg: { '@type'?: string; '@value'?: any }): boolean {
    if (msg['@type'] !== 'status') return false
    const people = Array.isArray(msg['@value']?.people) ? msg['@value'].people : []
    for (const p of people) {
      if (!p || typeof p.id !== 'string' || !p.id) continue
      if (p.status === 'online' || p.status === 'away') states.set(p.id, p.status)
      else states.delete(p.id)
    }
    return true
  }

  return {
    states,
    watched,
    away,
    awayAfter,
    connect,
    register,
    unregister,
    setAway,
    statusOf,
    handleRealtime,
  }
})
