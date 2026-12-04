import { computed, toValue, watch } from 'vue'
import { userCan, userEditsOrUpdates, userReads } from '../config/projectRoles'
import { liveVersion, useConsoleStore, workingVersion } from '../stores/console'

// Whether the signed-in user holds `cap` on `area` ("<stage>.<section>") of
// the project, from the roles they hold on its chain; someone holding none
// edits as the server lets them change the project (see userCan). The roles
// are read once per chain; until they arrive, or when they cannot be read, it
// is false.
export function useAreaCapability(project, area, cap = 'edit') {
  const store = useConsoleStore()
  loadRolesOf(store, project)

  return computed(() =>
    userCan(
      store.rolesFor(toValue(project)),
      store.currentUserID,
      toValue(area),
      cap,
      toValue(project),
    ),
  )
}

// Whether the signed-in user edits one of `areas` by the matrix or may update
// the project; see userEditsOrUpdates.
export function useEditOrUpdate(project, areas) {
  const store = useConsoleStore()
  loadRolesOf(store, project)

  return computed(() =>
    userEditsOrUpdates(
      store.rolesFor(toValue(project)),
      store.currentUserID,
      toValue(areas),
      toValue(project),
    ),
  )
}

// Whether a draft register shows its read-only line: `draft` is true (always,
// for a section changed on any version), the chain's roles have arrived and
// `mayEdit` is false. Before the roles arrive mayEdit is false for editors
// too, so the line waits for them; it reads them if nothing else has.
export function useReadOnlyLine(project, draft, mayEdit) {
  const store = useConsoleStore()
  loadRolesOf(store, project)
  return computed(
    () => !!toValue(draft) && !!store.rolesFor(toValue(project)).length && !toValue(mayEdit),
  )
}

// Reads the chain's roles once, as soon as the project is known.
const loadRolesOf = (store, project) =>
  watch(
    () => toValue(project)?.projectID,
    id => {
      const p = toValue(project)
      if (id && !store.rolesFor(p).length) store.loadRoles(p).catch(() => {})
    },
    { immediate: true },
  )

// Whether the signed-in user reads any of `areas`, edit and grant included;
// see userReads.
export function useSectionRead(project, areas) {
  const reads = useSectionReader(project)
  return computed(() => reads.value(toValue(areas)))
}

// useSectionRead for areas named later: a function of the areas.
export function useSectionReader(project) {
  const store = useConsoleStore()
  loadRolesOf(store, project)

  return computed(() => {
    const roles = store.rolesFor(toValue(project))
    return areas => areas.some(area => userReads(roles, store.currentUserID, area))
  })
}

// The version whose matrices say who edits a section the whole chain shares,
// as the server reads them: the chain's live version, or its draft before the
// first publish. It carries the shown project's canUpdateProject, which
// decides for someone holding none of the roles.
export function useRoleVersion(project) {
  const store = useConsoleStore()
  return computed(() => {
    const p = toValue(project)
    const v = liveVersion(store.versionsFor(p)) || workingVersion(store.versionsFor(p))
    if (!v) return p
    return {
      projectID: v.id,
      rootProjectID: store.rootOf(p),
      canUpdateProject: !!p?.canUpdateProject,
    }
  })
}
