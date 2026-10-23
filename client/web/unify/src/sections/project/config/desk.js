import { isOpen } from './requests'

// The service desk: Manage requests across categories and versions.

// The version filter's value that lists every version of the chain.
export const ALL_VERSIONS = 'all'

// The version filter's options for a chain, `versions` newest first: the
// Current version, the draft while it is not the Current one, each archived
// version, then all of them. Each carries its `kind` for its label.
export const versionOptions = (versions, current) => {
  const kindOf = v =>
    v.id === current?.id ? 'current' : v.state === 'draft' ? 'draft' : 'archived'
  const order = { current: 0, draft: 1, archived: 2 }
  return [
    ...versions
      .map(v => ({ value: v.id, kind: kindOf(v), version: v.label }))
      .sort((a, b) => order[a.kind] - order[b.kind]),
    { value: ALL_VERSIONS, kind: 'all', version: '' },
  ]
}

// The desk list's API filter: one project's chain, the version picked unless
// it is all of them, a category's type, and whose work it is.
export const deskQuery = ({ projectID, version, type, assigneeID }) => ({
  projectID,
  ...(version && version !== ALL_VERSIONS ? { versionID: version } : {}),
  ...(type ? { type } : {}),
  ...(assigneeID ? { assigneeID } : {}),
})

// The version a list's rows are kept to: the one picked, or none for all.
export const versionFilter = version => (version === ALL_VERSIONS ? '' : String(version || ''))

// The list's tabs, in order, each with what it shows; a work view is one
// person's, so it has nobody unassigned.
const TABS = {
  open: isOpen,
  unassigned: r => isOpen(r) && !r.assigneeID,
  resolved: r => !isOpen(r),
}

export const deskTabs = view => Object.keys(TABS).filter(k => !(view && k === 'unassigned'))

export const inTab = (tab, r) => (TABS[tab] || TABS.open)(r)
