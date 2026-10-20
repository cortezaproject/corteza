import { defineStore } from 'pinia'
import { computed, reactive, ref } from 'vue'

export type PresenceSender = (type: string, value: unknown) => boolean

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

  function register(key: string, list: string[]): void {
    open.set(key, [...list])
    for (const r of list) if (!byResource.has(r)) byResource.set(r, [])
    declare()
  }

  function unregister(key: string): void {
    const list = open.get(key) ?? []
    open.delete(key)
    for (const r of list) if (!resources.value.includes(r)) byResource.delete(r)
    declare()
  }

  function usersOn(resource: string): string[] {
    return byResource.get(resource) ?? []
  }

  // Applies a realtime message when it is a presence one; true when handled.
  function handleRealtime(msg: { '@type'?: string; '@value'?: any }): boolean {
    if (msg['@type'] !== 'presence') return false
    const v = msg['@value'] ?? {}
    if (typeof v.resource !== 'string') return true
    // Only resources a screen here has open are kept; a late message about a
    // resource already left is noise.
    if (resources.value.includes(v.resource)) {
      byResource.set(v.resource, Array.isArray(v.users) ? v.users.map(String) : [])
    }
    return true
  }

  return { byResource, resources, declared, connect, register, unregister, usersOn, handleRealtime }
})
