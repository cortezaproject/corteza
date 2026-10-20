import { computed, inject, onBeforeUnmount, toValue, watch, type MaybeRefOrGetter } from 'vue'
import { usePresenceStore } from '../stores/usePresenceStore'
import { useUserResolver } from './useUserResolver'
import { userAvatarPerson, type AvatarPerson } from '../utils/avatars'

let seq = 0

/**
 * Who else has the same resources open. The screen names the RBAC paths it
 * edits; they are declared over the websocket while the screen is mounted,
 * and `others` is the people the server reports on them, the signed-in user
 * left out, resolved to names and pictures for an avatar stack.
 *
 *   const { others } = usePresence(() => [`corteza::compose:module/${nsID}/${moduleID}`], {
 *     reload: loadModule,
 *   })
 *
 * `reload` is how the screen takes the stored version when someone else saved
 * it meanwhile; the shell's live-change strip calls it.
 */
export function usePresence(
  resources: MaybeRefOrGetter<string[]>,
  options: { reload?: () => unknown } = {},
) {
  const store = usePresenceStore()
  const { resolveUsers, findCached } = useUserResolver()
  const $Auth = inject<any>('$Auth', null)
  const $SystemAPI = inject<any>('$SystemAPI', null)
  const key = `presence-${++seq}`

  const list = computed(() => toValue(resources).filter(r => typeof r === 'string' && r !== ''))

  watch(list, l => store.register(key, l, options.reload), { immediate: true })
  onBeforeUnmount(() => store.unregister(key))

  const me = computed(() => String($Auth?.user?.userID ?? ''))

  const userIDs = computed(() => {
    const ids = new Set<string>()
    for (const r of list.value) for (const id of store.usersOn(r)) ids.add(id)
    ids.delete(me.value)
    return [...ids].sort()
  })

  watch(userIDs, ids => void resolveUsers(ids), { immediate: true })

  // A cached user carries a picture and colours; the server's name is the
  // fallback for a viewer who may not look users up, the ID the last resort.
  const others = computed<AvatarPerson[]>(() =>
    userIDs.value.map(id => {
      const u = findCached(id)
      return u
        ? userAvatarPerson($SystemAPI?.baseURL || '', u)
        : { id, name: store.nameOf(id) || id }
    }),
  )

  return { others, count: computed(() => others.value.length) }
}
