import { computed, toValue, watch } from 'vue'
import { userCan } from '../config/projectRoles'
import { useConsoleStore } from '../stores/console'

// Whether the signed-in user holds `cap` on `area` ("<stage>.<section>") of
// the project, from the roles they hold on its chain. The roles are read once
// per chain; until they arrive, or when they cannot be read, it is false.
export function useAreaCapability(project, area, cap = 'edit') {
  const store = useConsoleStore()

  watch(
    () => toValue(project)?.projectID,
    id => {
      const p = toValue(project)
      if (id && !store.rolesFor(p).length) store.loadRoles(p).catch(() => {})
    },
    { immediate: true },
  )

  return computed(() =>
    userCan(store.rolesFor(toValue(project)), store.currentUserID, toValue(area), cap),
  )
}
