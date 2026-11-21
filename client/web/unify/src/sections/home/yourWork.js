import { rolesHeldBy, waitsOn } from '../project/config/approvals'
import { messageText } from '../project/config/discussion'
import { PRIORITIES, isOpen, typeSection } from '../project/config/requests'
import { activeClock, slaFromApi } from '../project/config/sla'

// The person's work as Home reads it: their requests with their running
// clocks, the approvals waiting on them, their reminders due today, and where
// each opens.

// Most urgent first: a running clock past its deadline, then one near it, then
// the rest, a paused clock last.
const CLOCK_RANK = { breached: 0, near: 1, ok: 2, paused: 3 }
const NO_CLOCK = 2
const priorityRank = p => {
  const i = PRIORITIES.indexOf(p)
  return i < 0 ? PRIORITIES.length : i
}

// The open requests a person works, each with its running clock, most urgent
// first: by the clock's state, then priority, then the time left.
export function workRequests(raw, { now = Date.now(), warn } = {}) {
  return (raw || [])
    .filter(isOpen)
    .map(r => {
      const request = { ...r, sla: slaFromApi(r) }
      return { request, clock: activeClock(request, now, warn) }
    })
    .sort((a, b) => {
      const ra = a.clock ? (CLOCK_RANK[a.clock.state] ?? NO_CLOCK) : NO_CLOCK
      const rb = b.clock ? (CLOCK_RANK[b.clock.state] ?? NO_CLOCK) : NO_CLOCK
      if (ra !== rb) return ra - rb
      const pa = priorityRank(a.request.priority)
      const pb = priorityRank(b.request.priority)
      if (pa !== pb) return pa - pb
      return (a.clock?.minutes ?? Infinity) - (b.clock?.minutes ?? Infinity)
    })
}

// Whether a request's running clock is near or past its deadline.
export const isUrgent = item => ['near', 'breached'].includes(item.clock?.state)

// The gate requests waiting on a role the person holds on that request's
// project; rolesByProject maps a chain's root ID to its roles.
export const waitingApprovals = (items, userID, rolesByProject) =>
  (items || []).filter(i =>
    waitsOn(i, userID, rolesHeldBy(rolesByProject[String(i.projectID)], userID)),
  )

// Reminders not dismissed whose time has come or comes before the day ends,
// soonest first.
export function dueReminders(reminders, now = new Date()) {
  const end = new Date(now)
  end.setHours(23, 59, 59, 999)
  return (reminders || [])
    .filter(r => !r.dismissedAt && r.remindAt && new Date(r.remindAt) <= end)
    .sort((a, b) => new Date(a.remindAt) - new Date(b.remindAt))
}

// Where a request and an approval open: the Service Desk section listing its
// type, or its approvals, with the item in the panel.
export const requestRoute = r => ({
  name: 'desk',
  params: { section: typeSection(r.type) || 'incidents' },
  query: { panel: String(r.requestID) },
})

export const approvalRoute = a => ({
  name: 'desk',
  params: { section: 'approvals' },
  query: { panel: `${a.versionID}-${a.id}` },
})

// A reminder opens the record its link names; one without a link only shows.
export const reminderRoute = r => {
  const link = r?.payload?.link
  return link?.params ? { name: link.name || 'page.record', params: link.params } : null
}

// Where an item of Today opens, or null when it has nowhere to go.
export const itemRoute = item => {
  if (item.kind === 'request') return requestRoute(item.row.request)
  if (item.kind === 'approval') return approvalRoute(item.approval)
  if (item.kind === 'reminder') return reminderRoute(item.reminder)
  return null
}

// A request message's first line as the words it shows: the discussion's rich
// text, mentions included, or a plain note posted from Home.
export const messageLine = body =>
  messageText(body)
    .split('\n')
    .map(line => line.trim())
    .find(Boolean) || ''
