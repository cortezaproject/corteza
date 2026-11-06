import { isOpen, OPEN_STATUSES, SECTION_TYPES } from './requests'
import { queuesOf } from './stages'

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
// type, a priority, a queue, and whose work it is (`personQuery`).
export const deskQuery = ({ projectID, type, priority, queue, person = {} }) => ({
  projectID,
  versionID: projectID,
  ...filterQuery({ type, priority, queue }),
  ...person,
})

// The work views that list everybody's open work rather than one person's.
export const TEAM_VIEWS = ['board', 'nearBreach', 'triage']

// Whose requests a work view lists for userID: those they watch in Watching,
// those they work, as assignee or collaborator, in My work; a team view
// lists everybody's.
export const personQuery = (section, userID) => {
  if (!userID || TEAM_VIEWS.includes(section)) return {}
  return section === 'watching' ? { watcherID: userID } : { workerID: userID }
}

// What a view adds to the desk list's API filter: About to breach lists the
// open requests whose running clock is near its breach or past it, Triage
// the open ones awaiting triage.
export const viewQuery = section =>
  ({
    nearBreach: { slaHot: true, status: OPEN_STATUSES },
    triage: { untriaged: true, status: OPEN_STATUSES },
  })[section] || {}

// Each queue of a category with several, as its count's key
// ('incidents.firstLine') and the list filter that counts it.
export const queueCounts = () =>
  Object.entries(SECTION_TYPES).flatMap(([section, type]) => {
    const queues = queuesOf(section)
    return queues.length > 1
      ? queues.map(q => [`${section}.${q.key}`, { type, queue: q.value }])
      : []
  })

// A month as a queue's next review stores it ('2026-12'), worded for `locale`.
export const monthLabel = (value, locale) => {
  const [y, m] = String(value || '')
    .split('-')
    .map(Number)
  if (!y || !m) return ''
  return new Date(y, m - 1, 1).toLocaleDateString(locale, { month: 'short', year: 'numeric' })
}

// The `count` months from the one `now` falls in, as a review stores them.
export const monthsFrom = (now, count) =>
  Array.from({ length: count }, (_, i) => {
    const d = new Date(now.getFullYear(), now.getMonth() + i, 1)
    return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}`
  })

// The list's tabs, in order, each with what it shows; a work view is one
// person's, so it has nobody unassigned.
const TABS = {
  open: isOpen,
  unassigned: r => isOpen(r) && !r.assigneeID,
  resolved: r => !isOpen(r),
}

export const deskTabs = (view, hot = false) =>
  Object.keys(TABS).filter(k => !(view && k === 'unassigned') && !(hot && k === 'resolved'))

export const inTab = (tab, r) => (TABS[tab] || TABS.open)(r)
