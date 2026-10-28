import { isOpen, SECTION_TYPES } from './requests'

// The service desk: Manage requests across categories, on the version the
// console shows.

// The desk views that list a slice of one category: Major incidents are the
// critical ones.
const SLICES = {
  major: { type: 'incident', priority: 'critical' },
}

// The type and priority a desk section lists; a work view lists every type.
export const sectionFilter = section => ({
  type: SECTION_TYPES[section] || SLICES[section]?.type || '',
  priority: SLICES[section]?.priority || '',
})

// A type, a priority and a queue as the desk list's API filters them.
export const filterQuery = ({ type, priority, queue }) => ({
  ...(type ? { type } : {}),
  ...(priority ? { priority: [priority] } : {}),
  ...(queue ? { queue } : {}),
})

// The desk list's API filter: one version of a project's chain, a category's
// type, a priority, a queue, and whose work it is.
export const deskQuery = ({ projectID, type, priority, queue, assigneeID }) => ({
  projectID,
  versionID: projectID,
  ...filterQuery({ type, priority, queue }),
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
