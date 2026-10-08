// Build › Custom web app: what a card states about a custom application of a
// project version, and which of the instance's custom applications the
// version can link.

const CUSTOM = 'custom'

const hasID = id => !!id && String(id) !== '0'

export const isCustomApp = app => app?.unify?.kind === CUSTOM

export const customAppName = app => String(app?.unify?.name || app?.name || '').trim()

// Module handle → name, from the version's module list.
const moduleNames = modules =>
  Object.fromEntries((modules || []).map(m => [String(m.moduleID), m.name || m.handle]))

// The modules an application's source declares, in declaration order, each
// with whether the app may also change its records. A module the version no
// longer holds keeps its handle.
export const declaredModules = (app, modules = []) => {
  const meta = app?.sourceMeta || {}
  const names = moduleNames(modules)
  const writes = new Set(meta.writes || [])
  return (meta.modules || []).map(handle => {
    const id = String(meta.moduleIDs?.[handle] || '')
    return { handle, name: names[id] || handle, writes: writes.has(handle), known: !!names[id] }
  })
}

// What a card says about an application.
export const customAppFacts = (app, modules = []) => ({
  name: customAppName(app),
  enabled: !!app?.enabled,
  modules: declaredModules(app, modules),
  hasSource: !!app?.sourceMeta?.size,
  updatedAt: app?.sourceMeta?.updatedAt || app?.updatedAt || app?.createdAt || '',
})

// Applications by name, then ID.
export const sortCustomApps = apps =>
  [...apps].sort(
    (a, b) =>
      customAppName(a).localeCompare(customAppName(b)) ||
      String(a.applicationID).localeCompare(String(b.applicationID)),
  )

// The custom applications a version can link: live, in no project, and
// declaring no namespace or one of the chain's own (`namespaceIDs`).
export const linkableApps = (apps, namespaceIDs = []) => {
  const own = new Set(namespaceIDs.filter(hasID).map(String))
  return sortCustomApps(
    (apps || []).filter(
      a =>
        isCustomApp(a) &&
        !a.deletedAt &&
        !hasID(a.projectID) &&
        (!hasID(a.sourceMeta?.namespaceID) || own.has(String(a.sourceMeta.namespaceID))),
    ),
  )
}

// The namespaces of every version of a chain.
export const chainNamespaceIDs = versions => [
  ...new Set((versions || []).map(v => String(v?.config?.namespaceID || '')).filter(hasID)),
]

// Where the app view serves an application.
export const appRoute = app => ({
  name: 'app',
  params: { applicationID: String(app.applicationID) },
})

// The lowest `n` whose name, made by `nameOf`, no application holds.
export const nextCustomAppNumber = (apps, nameOf) => {
  const taken = new Set((apps || []).map(a => customAppName(a).toLowerCase()))
  let n = 1
  while (taken.has(nameOf(n).toLowerCase())) n++
  return n
}

// What New app creates: an enabled custom application named `name` in the
// version, listed in the app menu of whoever may open it.
export const newCustomAppPayload = ({ projectID, name }) => ({
  projectID: String(projectID),
  name,
  enabled: true,
  meta: {},
  unify: { kind: CUSTOM, name, listed: true },
})

// What a save of the editor sends for the application itself; its URL is the
// server's to set.
export const customAppUpdatePayload = app => ({
  applicationID: String(app.applicationID),
  name: app.name,
  enabled: !!app.enabled,
  weight: app.weight,
  meta: app.meta || {},
  unify: { ...(app.unify || {}), kind: CUSTOM },
})
