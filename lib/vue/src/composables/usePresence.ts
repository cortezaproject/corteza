import { computed, onBeforeUnmount, toValue, watch, type MaybeRefOrGetter } from 'vue'
import { usePresenceStore } from '../stores/usePresenceStore'

let seq = 0

/**
 * Declares the resources a screen edits while it is mounted, so the others on
 * the same page see this person in the shell's presence avatars only when
 * they may read them, and so the shell's live-change strip can reload it.
 *
 *   usePresence(() => [`corteza::compose:module/${nsID}/${moduleID}`], {
 *     reload: loadModule,
 *   })
 *
 * `reload` is how the screen takes the stored version when someone else saved
 * it meanwhile. `editing` is true while the person is changing what they have
 * open; the others see "is editing" instead of "is on this page".
 */
export function usePresence(
  resources: MaybeRefOrGetter<string[]>,
  options: {
    reload?: () => unknown
    editing?: MaybeRefOrGetter<boolean>
  } = {},
) {
  const store = usePresenceStore()
  const key = `presence-${++seq}`

  const list = computed(() => toValue(resources).filter(r => typeof r === 'string' && r !== ''))

  watch(list, l => store.register(key, l, options.reload), { immediate: true })
  if (options.editing !== undefined) {
    watch(
      () => !!toValue(options.editing),
      on => store.setEditing(key, on),
      { immediate: true },
    )
  }
  onBeforeUnmount(() => store.unregister(key))
}
