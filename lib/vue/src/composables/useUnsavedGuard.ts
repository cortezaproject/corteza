import { onBeforeUnmount, onMounted, ref, toValue, type MaybeRefOrGetter } from 'vue'
import { onBeforeRouteLeave, onBeforeRouteUpdate, type RouteLocationNormalized } from 'vue-router'
import { useI18n } from 'vue-i18n'

interface UnsavedGuardOptions {
  isDirty: MaybeRefOrGetter<boolean>
  messageKey: string
  tabClose?: boolean
}

export function useUnsavedGuard(options: UnsavedGuardOptions) {
  const { isDirty, messageKey, tabClose = true } = options
  const { t } = useI18n()
  const navigatingAfterSave = ref(false)

  function markSaved() {
    navigatingAfterSave.value = true
  }

  const beforeUnloadHandler = (e: BeforeUnloadEvent) => {
    if (!toValue(isDirty)) return
    e.preventDefault()
    e.returnValue = ''
  }

  onMounted(() => {
    if (tabClose) window.addEventListener('beforeunload', beforeUnloadHandler)
  })

  onBeforeUnmount(() => {
    if (tabClose) window.removeEventListener('beforeunload', beforeUnloadHandler)
  })

  function confirmLeave(): boolean {
    if (navigatingAfterSave.value) {
      navigatingAfterSave.value = false
      return true
    }
    if (!toValue(isDirty)) return true
    return window.confirm(t(messageKey))
  }

  onBeforeRouteLeave((to, from, next) => next(confirmLeave()))

  // The same screen with other params shows another item (a sidebar switch);
  // a change of query or hash alone stays on this one.
  onBeforeRouteUpdate((to, from, next) => next(sameParams(to, from) || confirmLeave()))

  return { markSaved }
}

function sameParams(to: RouteLocationNormalized, from: RouteLocationNormalized): boolean {
  const keys = new Set([...Object.keys(to.params), ...Object.keys(from.params)])
  return [...keys].every(k => String(to.params[k] ?? '') === String(from.params[k] ?? ''))
}
