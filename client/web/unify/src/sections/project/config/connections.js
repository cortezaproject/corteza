// Connectors as a project sees them (`projectListConnections`): each
// installed connector and each app-store one not installed yet
// (`installable`), with whether the project permits it, how many configured
// connections the project has of it, and whether a permitted one is no longer
// installed (`missing`, with the `installID` it is installed again from when
// the app store still has it).

export const connectorID = entry => String(entry?.connection?.connectionID || '')

export const connectorName = entry =>
  entry?.connection?.meta?.short || entry?.connection?.handle || connectorID(entry)

// One line under the name: the description, else the tags, each named by
// `tagLabel`.
export const connectorMetaLine = (entry, tagLabel = tag => tag) => {
  const meta = entry?.connection?.meta || {}
  return meta.description || (meta.tags || []).map(tagLabel).join(' · ')
}

export const sortConnectors = list =>
  [...(list || [])].sort((a, b) =>
    connectorName(a).localeCompare(connectorName(b), undefined, { sensitivity: 'base' }),
  )

export const permittedConnectors = list => sortConnectors((list || []).filter(e => e.permitted))

// The permit list after ticking or unticking `id`. A permit whose connector is
// no longer installed stays until it is unticked.
export const togglePermit = (list, id, on) => {
  const ids = (list || []).filter(e => e.permitted).map(connectorID)
  const next = on ? [...ids, String(id)] : ids.filter(x => x !== String(id))
  return [...new Set(next)]
}

// The permit list after installing missing permit `id` again from `installID`.
export const reinstallPermit = (list, id, installID) => [
  ...togglePermit(list, id, false),
  String(installID),
]

// The installed connectors and the app-store ones, each sorted by name.
export const splitConnectors = list => {
  const sorted = sortConnectors(list)
  return {
    installed: sorted.filter(e => !e.installable),
    appStore: sorted.filter(e => e.installable),
  }
}

export const permitCounts = list => ({
  permitted: (list || []).filter(e => e.permitted).length,
  total: (list || []).length,
})
