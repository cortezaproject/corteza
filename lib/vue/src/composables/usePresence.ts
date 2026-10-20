import { computed, onBeforeUnmount, toValue, watch, type MaybeRefOrGetter } from 'vue'
import { usePresenceStore } from '../stores/usePresenceStore'

let seq = 0

const LABEL_PAUSE = 800

/**
 * Declares the resources a screen edits while it is mounted, so the people on
 * them, and on the screen's container and section, show in the shell's
 * presence avatars, and so the shell's live-change strip can reload it.
 *
 *   usePresence(() => [`corteza::compose:module/${nsID}/${moduleID}`], {
 *     reload: loadModule,
 *   })
 *
 * `reload` is how the screen takes the stored version when someone else saved
 * it meanwhile. `editing` is true while the person is changing what they have
 * open; the others see "is editing" instead of "is viewing". `label` is what
 * the screen calls the thing it has open (a module's name, a record's title);
 * the topbar heading stands in when it gives none.
 */
export function usePresence(
  resources: MaybeRefOrGetter<string[]>,
  options: {
    reload?: () => unknown
    editing?: MaybeRefOrGetter<boolean>
    label?: MaybeRefOrGetter<string | undefined>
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
  // A name arriving goes at once; a name being changed goes once the typing
  // pauses, not on every key.
  let timer: ReturnType<typeof setTimeout> | undefined
  if (options.label !== undefined) {
    let sent = ''
    watch(
      () => String(toValue(options.label) ?? '').trim(),
      l => {
        clearTimeout(timer)
        const set = () => {
          sent = l
          store.setLabel(key, l)
        }
        if (!sent) set()
        else timer = setTimeout(set, LABEL_PAUSE)
      },
      { immediate: true },
    )
  }
  onBeforeUnmount(() => {
    clearTimeout(timer)
    store.unregister(key)
  })
}
