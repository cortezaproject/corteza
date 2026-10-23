import { isOpen } from './requests'

// The service desk: Manage requests across categories, on the version the
// console shows.

// The desk list's API filter: one version of a project's chain, a category's
// type, and whose work it is.
export const deskQuery = ({ projectID, type, assigneeID }) => ({
  projectID,
  versionID: projectID,
  ...(type ? { type } : {}),
  ...(assigneeID ? { assigneeID } : {}),
})

// The list's tabs, in order, each with what it shows; a work view is one
// person's, so it has nobody unassigned.
const TABS = {
  open: isOpen,
  unassigned: r => isOpen(r) && !r.assigneeID,
  resolved: r => !isOpen(r),
}

export const deskTabs = view => Object.keys(TABS).filter(k => !(view && k === 'unassigned'))

export const inTab = (tab, r) => (TABS[tab] || TABS.open)(r)
