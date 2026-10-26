import { defineStore } from 'pinia'
import { computed, reactive, ref } from 'vue'

export type PresenceSender = (type: string, value: unknown) => boolean

/** One person on this tab's screen, as the server reports them, and whether
 *  they are changing what it shows. */
export interface PresencePerson {
  id: string
  name?: string
  activity?: 'viewing' | 'editing'
}

/** A write to an open resource by somebody else, as the server reports it. */
export interface LiveChange {
  resource: string
  action: string
  actorID: string
  actorName?: string
  agentID?: string
  at: string
}

/** Somebody else writing into a thread on a resource open here. */
export interface TypingPerson {
  id: string
  name?: string
}

/** How long a typing ping holds when no other follows it. */
export const TYPING_HOLD = 6000

/** Where this tab is, beyond the resources its screens edit: the screen (the
 *  route path) and the container it is in (a namespace or project, by RBAC
 *  path). The shell keeps it current. */
export interface PresencePlace {
  screen?: string
  container?: string
}

/**
 * Who else is on this tab's screen, as the server tells it. The shell gives
 * the store the socket and keeps the tab's place (screen, container); the
 * screens on this tab register the resources they edit and whether the
 * person is editing one; all of it is declared to the server as one place
 * whenever it changes, and every `presence` message replaces the people on
 * the screen. A resource is its RBAC path, the same string the action log
 * records; the server tells somebody about a person only when they may read
 * the container and everything that person has open.
 */
export const usePresenceStore = defineStore('presence', () => {
  // the people on this tab's screen, this user left out
  const people = ref<PresencePerson[]>([])

  // component key => the resources that component has open
  const open = reactive(new Map<string, string[]>())

  // component keys whose person is editing what they have open
  const editing = reactive(new Set<string>())

  // component key => how that screen reloads what it shows
  const reloaders = new Map<string, () => unknown>()

  // resource => the latest write by somebody else, until reloaded or dismissed
  const changes = reactive(new Map<string, LiveChange>())

  // user id => display name, as the server sends it, for a viewer who may not
  // look users up
  const names = reactive(new Map<string, string>())

  const place = reactive<PresencePlace>({})

  // "resource thread" => user id => since when they write, and when their
  // last ping came
  const typing = reactive(new Map<string, Map<string, { since: number; at: number }>>())
  let typingSweep: ReturnType<typeof setTimeout> | undefined

  const declared = ref('')
  let send: PresenceSender | null = null

  const resources = computed(() => {
    const all = new Set<string>()
    for (const list of open.values()) for (const r of list) all.add(r)
    return [...all].sort()
  })

  const activity = computed(() => (editing.size ? 'editing' : 'viewing'))

  // The one statement of this tab's place the server keeps.
  const declaration = computed(() => ({
    resources: resources.value,
    screen: place.screen || '',
    container: place.container || '',
    activity: activity.value,
  }))

  // Declares the place; nothing is sent while it has not changed or the
  // socket is not open yet.
  function declare(): void {
    const next = declaration.value
    const key = JSON.stringify(next)
    if (key === declared.value) return
    if (send?.('presence', next)) {
      declared.value = key
    }
  }

  // The shell gives the store the socket; on every (re)connect the place is
  // declared again, since the server forgot it with the old session.
  function connect(sender: PresenceSender): void {
    send = sender
    declared.value = ''
    declare()
  }

  // The shell's part of the place; what is not given stays as it was.
  function setPlace(next: PresencePlace): void {
    for (const k of ['screen', 'container'] as const) {
      if (k in next) place[k] = next[k] || ''
    }
    declare()
  }

  function register(key: string, list: string[], reload?: () => unknown): void {
    open.set(key, [...list])
    if (reload) reloaders.set(key, reload)
    // A screen that (re)loads starts from the stored version: nothing to tell it.
    for (const r of list) changes.delete(r)
    declare()
  }

  function setEditing(key: string, on: boolean): void {
    if (on) editing.add(key)
    else editing.delete(key)
    declare()
  }

  function unregister(key: string): void {
    const list = open.get(key) ?? []
    open.delete(key)
    editing.delete(key)
    reloaders.delete(key)
    for (const r of list) {
      if (!resources.value.includes(r)) changes.delete(r)
    }
    declare()
  }

  const typingKey = (resource: string, thread: string) => `${resource} ${thread}`

  // Forgets the pings no other followed in time; looks again while any are left.
  function sweepTyping(): void {
    typingSweep = undefined
    const now = Date.now()
    for (const [key, users] of typing) {
      for (const [id, t] of users) if (now - t.at >= TYPING_HOLD) users.delete(id)
      if (!users.size) typing.delete(key)
    }
    if (typing.size) typingSweep = setTimeout(sweepTyping, 1000)
  }

  // The people writing into a thread on a resource open here, longest first.
  function typingOn(resource: string, thread: string): TypingPerson[] {
    const users = typing.get(typingKey(resource, thread))
    if (!users) return []
    return [...users.entries()]
      .sort((a, b) => a[1].since - b[1].since)
      .map(([id]) => ({ id, name: names.get(id) }))
  }

  // Tells the server this person is writing into the thread, or stopped.
  function sendTyping(resource: string, thread: string, stop = false): boolean {
    return !!send?.('typing', { resource, thread, ...(stop ? { stop: true } : {}) })
  }

  // The most recent write by somebody else to anything open here, for the
  // shell's strip; null when there is nothing to tell.
  const latestChange = computed<LiveChange | null>(() => {
    let out: LiveChange | null = null
    for (const c of changes.values()) if (!out || c.at > out.at) out = c
    return out
  })

  function dismiss(resource: string): void {
    changes.delete(resource)
  }

  // Reloads every screen that has the resource open and forgets the change.
  async function reload(resource: string): Promise<void> {
    const jobs: unknown[] = []
    for (const [key, list] of open) {
      if (list.includes(resource)) jobs.push(reloaders.get(key)?.())
    }
    await Promise.all(jobs)
    changes.delete(resource)
  }

  function nameOf(id: string): string | undefined {
    return names.get(id)
  }

  function person(raw: any): PresencePerson | null {
    if (!raw || typeof raw.id !== 'string' || !raw.id) return null
    const out: PresencePerson = { id: raw.id }
    if (raw.name) out.name = String(raw.name)
    if (raw.activity === 'editing' || raw.activity === 'viewing') out.activity = raw.activity
    return out
  }

  // Applies a realtime message when it is a presence or a change one; true
  // when handled. A change is kept only for a resource a screen here has
  // open; a late message about a resource already left is noise.
  function handleRealtime(msg: { '@type'?: string; '@value'?: any }): boolean {
    const v = msg['@value'] ?? {}
    switch (msg['@type']) {
      case 'presence': {
        const list = Array.isArray(v.people) ? v.people : []
        const next: PresencePerson[] = []
        for (const raw of list) {
          const p = person(raw)
          if (!p) continue
          if (p.name) names.set(p.id, p.name)
          next.push(p)
        }
        // The same people again change nothing on screen, so an open tooltip
        // stays open.
        if (JSON.stringify(next) !== JSON.stringify(people.value)) people.value = next
        return true
      }
      case 'typing': {
        if (typeof v.resource !== 'string' || typeof v.thread !== 'string' || !v.userID) {
          return true
        }
        const id = String(v.userID)
        const key = typingKey(v.resource, v.thread)
        if (v.name) names.set(id, String(v.name))
        if (v.stop) {
          typing.get(key)?.delete(id)
          if (!typing.get(key)?.size) typing.delete(key)
          return true
        }
        if (!typing.has(key)) typing.set(key, new Map())
        const users = typing.get(key)!
        const now = Date.now()
        users.set(id, { since: users.get(id)?.since ?? now, at: now })
        if (!typingSweep) typingSweep = setTimeout(sweepTyping, 1000)
        return true
      }
      case 'resource.changed':
        if (typeof v.resource === 'string' && resources.value.includes(v.resource)) {
          changes.set(v.resource, {
            resource: v.resource,
            action: String(v.action ?? 'update'),
            actorID: String(v.actorID ?? ''),
            actorName: v.actorName ? String(v.actorName) : undefined,
            agentID: v.agentID ? String(v.agentID) : undefined,
            at: String(v.at ?? new Date().toISOString()),
          })
        }
        return true
      default:
        return false
    }
  }

  return {
    people,
    resources,
    place,
    activity,
    declared,
    changes,
    latestChange,
    connect,
    setPlace,
    register,
    setEditing,
    unregister,
    nameOf,
    dismiss,
    reload,
    handleRealtime,
    typingOn,
    sendTyping,
  }
})
