import { onBeforeUnmount, onMounted, ref, toValue, type MaybeRefOrGetter } from 'vue'
import { onBeforeRouteLeave, onBeforeRouteUpdate, type RouteLocationNormalized } from 'vue-router'
import { useLeaveConfirm } from './useLeaveConfirm'

// Set once the page is leaving on purpose (an idle sign-out): no screen's
// unsaved changes hold it back from then on.
let unloadAllowed = false

export function allowUnload() {
  unloadAllowed = true
}

interface UnsavedGuardOptions {
  isDirty: MaybeRefOrGetter<boolean>
  /** The dialog's message; the general one when omitted. */
  messageKey?: string
  tabClose?: boolean
  /** Whether a navigation takes the edited item away. By default leaving the
   *  route does, and so does the same route with other params. */
  leaves?: (to: RouteLocationNormalized, from: RouteLocationNormalized) => boolean
}

// Asks, while `isDirty` holds, before a navigation takes the edited item away,
// through the one leave dialog (useLeaveConfirm). Closing or reloading the tab
// gets the browser's own prompt, the only one a browser allows there.
export function useUnsavedGuard(options: UnsavedGuardOptions) {
  const { isDirty, messageKey = 'general.editor.leave.message', tabClose = true } = options
  const { ask } = useLeaveConfirm(messageKey)
  const navigatingAfterSave = ref(false)

  function markSaved() {
    navigatingAfterSave.value = true
  }

  const beforeUnloadHandler = (e: BeforeUnloadEvent) => {
    if (unloadAllowed || !toValue(isDirty)) return
    e.preventDefault()
    e.returnValue = ''
  }

  onMounted(() => {
    if (tabClose) window.addEventListener('beforeunload', beforeUnloadHandler)
  })

  onBeforeUnmount(() => {
    if (tabClose) window.removeEventListener('beforeunload', beforeUnloadHandler)
  })

  function confirmLeave(): boolean | Promise<boolean> {
    if (navigatingAfterSave.value) {
      navigatingAfterSave.value = false
      return true
    }
    if (!toValue(isDirty)) return true
    return ask()
  }

  onBeforeRouteLeave((to, from) => ((options.leaves?.(to, from) ?? true) ? confirmLeave() : true))

  // The same screen with other params shows another item (a sidebar switch);
  // a change of query or hash alone stays on this one.
  onBeforeRouteUpdate((to, from) =>
    (options.leaves?.(to, from) ?? !sameParams(to, from)) ? confirmLeave() : true,
  )

  return { markSaved }
}

function sameParams(to: RouteLocationNormalized, from: RouteLocationNormalized): boolean {
  const keys = new Set([...Object.keys(to.params), ...Object.keys(from.params)])
  return [...keys].every(k => String(to.params[k] ?? '') === String(from.params[k] ?? ''))
}
