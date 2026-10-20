import { defineStore } from 'pinia'
import { computed, reactive, ref } from 'vue'

export type PresenceSender = (type: string, value: unknown) => boolean

/** A write to an open resource by somebody else, as the server reports it. */
export interface LiveChange {
  resource: string
  action: string
  actorID: string
  actorName?: string
  agentID?: string
  at: string
}

/**
 * Who has what open, as the server tells it: the shell hands every
 * `presence` websocket message here, and the screens on this tab register
 * the resources they edit, which are declared to the server as one set
 * whenever it changes. A resource is its RBAC path, the same string the
 * action log records.
 */
export const usePresenceStore = defineStore('presence', () => {
  // resource => user IDs the server last reported on it (this user included)
  const byResource = reactive(new Map<string, string[]>())

  // component key => the resources that component has open
  const open = reactive(new Map<string, string[]>())

  // component key => how that screen reloads what it shows
  const reloaders = new Map<string, () => unknown>()

  // resource => the latest write by somebody else, until reloaded or dismissed
  const changes = reactive(new Map<string, LiveChange>())

  // user id => display name, as the server sends it beside the IDs, for a
  // viewer who may not look users up
  const names = reactive(new Map<string, string>())

  const declared = ref<string[]>([])
  let send: PresenceSender | null = null

  const resources = computed(() => {
    const all = new Set<string>()
    for (const list of open.values()) for (const r of list) all.add(r)
    return [...all].sort()
  })

  function same(a: string[], b: string[]): boolean {
    return a.length === b.length && a.every((v, i) => v === b[i])
  }

  // Declares the union of what every registered screen has open; nothing is
  // sent while the set has not changed or the socket is not open yet.
  function declare(): void {
    const next = resources.value
    if (same(next, declared.value)) return
    if (send?.('presence', { resources: next })) {
      declared.value = next
    }
  }

  // The shell gives the store the socket; on every (re)connect the current
  // set is declared again, since the server forgot it with the old session.
  function connect(sender: PresenceSender): void {
    send = sender
    declared.value = []
    declare()
  }

  function register(key: string, list: string[], reload?: () => unknown): void {
    open.set(key, [...list])
    if (reload) reloaders.set(key, reload)
    for (const r of list) if (!byResource.has(r)) byResource.set(r, [])
    // A screen that (re)loads starts from the stored version: nothing to tell it.
    for (const r of list) changes.delete(r)
    declare()
  }

  function unregister(key: string): void {
    const list = open.get(key) ?? []
    open.delete(key)
    reloaders.delete(key)
    for (const r of list) {
      if (!resources.value.includes(r)) {
        byResource.delete(r)
        changes.delete(r)
      }
    }
    declare()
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

  function usersOn(resource: string): string[] {
    return byResource.get(resource) ?? []
  }

  function nameOf(id: string): string | undefined {
    return names.get(id)
  }

  // Applies a realtime message when it is a presence or a change one; true
  // when handled. Only resources a screen here has open are kept; a late
  // message about a resource already left is noise.
  function handleRealtime(msg: { '@type'?: string; '@value'?: any }): boolean {
    const v = msg['@value'] ?? {}
    switch (msg['@type']) {
      case 'presence':
        if (v.names && typeof v.names === 'object') {
          for (const [id, name] of Object.entries(v.names)) if (name) names.set(id, String(name))
        }
        if (typeof v.resource === 'string' && resources.value.includes(v.resource)) {
          byResource.set(v.resource, Array.isArray(v.users) ? v.users.map(String) : [])
        }
        return true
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
    byResource,
    resources,
    declared,
    changes,
    latestChange,
    connect,
    register,
    unregister,
    usersOn,
    nameOf,
    dismiss,
    reload,
    handleRealtime,
  }
})
