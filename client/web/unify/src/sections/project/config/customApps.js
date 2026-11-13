// Build › Custom apps: what a card states about a custom application of a
// project version, and what New app and a save send for one.

import { resourceKind } from '@planetcrust/human-vue'

const CUSTOM = 'custom'

const APP_KIND = resourceKind('system:application')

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
  labels: app?.labels || {},
})

// Applications by name, then ID.
export const sortCustomApps = apps =>
  [...apps].sort(
    (a, b) =>
      customAppName(a).localeCompare(customAppName(b)) ||
      String(a.applicationID).localeCompare(String(b.applicationID)),
  )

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
// version, listed in the app menu of whoever may open it, drawn with the tile
// of its kind.
export const newCustomAppPayload = ({ projectID, name }) => ({
  projectID: String(projectID),
  name,
  enabled: true,
  meta: { icon: APP_KIND.icon, color: APP_KIND.hue },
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
  labels: { ...(app.labels || {}) },
  unify: { ...(app.unify || {}), kind: CUSTOM },
})
