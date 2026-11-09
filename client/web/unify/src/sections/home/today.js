// Today on Home: what comes first, the sentence about the day, the day line,
// the label over what changed while the person was away, and what they have
// done today. Pure; useToday.js feeds it and the components draw it.

import { firstName } from './greeting'
import { PRIORITIES } from '../project/config/requests'

const DAY = 864e5
const WAITING = ['waiting_customer', 'waiting_third_party']

const startOfDay = at => {
  const d = new Date(at)
  d.setHours(0, 0, 0, 0)
  return d
}
const endOfDay = at => new Date(startOfDay(at).getTime() + DAY - 1)
const ms = v => (v ? new Date(v).getTime() : NaN)
const sameDay = (a, b) => startOfDay(a).getTime() === startOfDay(b).getTime()

// The deadline a request's running clock counts down to.
export const deadlineOf = ({ request: r, clock }) => {
  if (!clock || !r.sla) return null
  const at = ms(clock.which === 'respond' ? r.sla.respondBy : r.sla.resolveBy)
  return Number.isNaN(at) ? null : at
}

// A request that waits on someone else: on the customer, on a third party, or
// with its clock paused.
export const waitsOnOthers = row =>
  WAITING.includes(row.request.status) || row.clock?.state === 'paused'

const priorityRank = p => {
  const i = PRIORITIES.indexOf(p)
  return i < 0 ? PRIORITIES.length : i
}

// Everything waiting on the person, most pressing first, and what waits on
// others. rows are workRequests rows, approvals those waiting on a role the
// person holds, reminders those due today.
//
//   0  a request past its deadline, the longest late first
//   1  an approval, the oldest ask first
//   2  a request near its deadline, the soonest first
//   3  what is due today by its time: request deadlines and reminders
//   4  every other request, by priority
//
// What the person put off ("Not now", keys in later) goes after the rest, in
// the same order among itself, and keeps its tier.
export function queue({ rows = [], approvals = [], reminders = [], later = [], now = Date.now() }) {
  const end = endOfDay(now).getTime()
  const items = []
  const waiting = []

  for (const row of rows) {
    if (waitsOnOthers(row)) {
      waiting.push({ kind: 'request', key: `r${row.request.requestID}`, row })
      continue
    }
    const at = deadlineOf(row)
    const state = row.clock?.state
    let tier = 4
    let sort = priorityRank(row.request.priority)
    if (state === 'breached') {
      tier = 0
      sort = -(row.clock.minutes || 0)
    } else if (state === 'near') {
      tier = 2
      sort = at ?? Infinity
    } else if (at !== null && at <= end) {
      tier = 3
      sort = at
    }
    items.push({ kind: 'request', key: `r${row.request.requestID}`, tier, sort, at, row })
  }

  for (const a of approvals) {
    items.push({
      kind: 'approval',
      key: `a${a.versionID}-${a.id}`,
      tier: 1,
      sort: ms(a.requestedAt) || 0,
      approval: a,
    })
  }

  for (const r of reminders) {
    const at = ms(r.remindAt)
    items.push({ kind: 'reminder', key: `m${r.reminderID}`, tier: 3, sort: at, at, reminder: r })
  }

  const putOff = new Set(later)
  for (const i of items) i.later = putOff.has(i.key)
  items.sort((a, b) => a.later - b.later || a.tier - b.tier || a.sort - b.sort)
  return { items, waiting }
}

// A finished item as the queue holds it, so it opens where it is worked.
const asQueued = d =>
  d.kind === 'resolved'
    ? { kind: 'request', key: d.key, row: { request: d.request } }
    : d.kind === 'signed'
      ? { kind: 'approval', key: d.key, approval: d.approval }
      : { kind: 'reminder', key: d.key, reminder: d.reminder }

// Which of two label lanes under the line each label takes, given where it
// spans ({ left, right }, in pixels) and left to right: the first lane whose
// last label ends at least `gap` before it, else none (-1), and its pin keeps
// only its tooltip.
export function labelLanes(spans, gap = 12) {
  const last = [-Infinity, -Infinity]
  return spans.map(({ left, right }) => {
    const lane = last.findIndex(end => left - end >= gap)
    if (lane >= 0) last[lane] = right
    return lane
  })
}

// The hours a day line spans: half an hour before the earliest of `times` to
// half an hour after the latest (hours since midnight), on the half hour, at
// least `min` hours, within midnight to midnight.
export function lineSpan(times, min = 8) {
  let start = Math.max(0, Math.floor(Math.min(...times) * 2) / 2 - 0.5)
  let end = Math.min(24, Math.ceil(Math.max(...times) * 2) / 2 + 0.5)
  while (end - start < min) {
    if (start > 0) start--
    if (end - start < min && end < 24) end++
  }
  return { start, end }
}

// The day line: the hours it spans (lineSpan over now and everything on it),
// where now is, and on it what is late (at its deadline, or the line's start
// when that was before today), what has a time today, and what was done
// today (when it was done), each with its state, left to right.
export function dayLine({ items = [], done = [], now = Date.now() }) {
  const midnight = startOfDay(now).getTime()
  const has = at => at !== undefined && at !== null && !Number.isNaN(at)
  const pins = [
    ...items.filter(i => i.tier === 0).map(i => ({ key: i.key, at: i.at, state: 'late', item: i })),
    ...items
      .filter(i => i.tier !== 0 && has(i.at) && sameDay(i.at, now))
      .map(i => ({ key: i.key, at: i.at, state: 'due', item: i })),
    ...done
      .filter(d => has(d.at))
      .map(d => ({ key: `done-${d.key}`, at: d.at, state: 'done', item: asQueued(d) })),
  ]
  const hour = at => (at - midnight) / 36e5
  const today = pins.filter(p => has(p.at) && sameDay(p.at, now)).map(p => hour(p.at))
  const { start, end } = lineSpan([hour(now), ...today])
  const share = at => Math.min(1, Math.max(0, (hour(at) - start) / (end - start)))
  for (const pin of pins) pin.share = has(pin.at) ? share(pin.at) : 0
  pins.sort((a, b) => a.share - b.share || a.at - b.at)
  // Where each dot is drawn: its share, or just right of the dot before it.
  let prev = -Infinity
  for (const pin of pins) {
    pin.pos = Math.min(1, Math.max(pin.share, prev + 0.024))
    prev = pin.pos
  }
  return { start, end, now: share(now), pins }
}

// The sentence about the day, as an opening and up to three parts, in order:
// what is late, who waits on the person, and what is due today. Without any,
// it says nothing waits. names maps a user ID to a display name.
export function sentence({ items = [], doneCount = 0, now = Date.now(), names = {} }) {
  const hour = new Date(now).getHours()
  const parts = []

  const late = items.filter(i => i.tier === 0)
  if (late.length) parts.push({ key: 'late', count: late.length, to: late[0] })

  const asks = items.filter(i => i.kind === 'approval')
  if (asks.length === 1) {
    const name = firstName(names[String(asks[0].approval.requestedBy)])
    parts.push(
      name ? { key: 'waitingOn', name, to: asks[0] } : { key: 'approvals', count: 1, to: asks[0] },
    )
  } else if (asks.length > 1) {
    parts.push({ key: 'approvals', count: asks.length, to: asks[0] })
  }

  const due = items.filter(i => i.tier === 3)
  if (due.length === 1) {
    const i = due[0]
    const label = i.kind === 'request' ? i.row.request.ref : i.reminder.payload?.title || ''
    parts.push({ key: 'dueOne', label, at: i.at, to: i })
  } else if (due.length > 1) {
    parts.push({ key: 'dueMany', count: due.length, to: due[0] })
  }

  let opening = hour < 12 ? 'morning' : hour < 18 ? 'afternoon' : 'evening'
  if (!items.length && doneCount) opening = 'clear'
  else if (items.length === 1 && hour >= 15) opening = 'nearly'

  return { opening, parts, nothing: !items.length }
}

// How far back the unread updates go, for the heading over them: today,
// yesterday, a weekday within the week, else a date.
export function sinceLabel(oldest, now = Date.now()) {
  if (!oldest) return null
  const days = Math.round((startOfDay(now) - startOfDay(oldest)) / DAY)
  if (days <= 0) return { key: new Date(oldest).getHours() < 12 ? 'morning' : 'today' }
  if (days === 1) return { key: 'yesterday' }
  if (days < 7) return { key: 'weekday', at: new Date(oldest) }
  return { key: 'date', at: new Date(oldest) }
}

// What the person finished today: requests they work resolved today, gates
// they signed today and reminders they dismissed today, newest first.
export function doneToday({
  resolved = [],
  approvals = [],
  reminders = [],
  userID,
  now = Date.now(),
}) {
  const me = String(userID)
  const today = at => at && sameDay(at, now)
  const out = [
    ...resolved
      .filter(r => today(r.resolvedAt))
      .map(r => ({ kind: 'resolved', key: `r${r.requestID}`, at: ms(r.resolvedAt), request: r })),
    ...approvals.flatMap(a =>
      (a.signatures || [])
        .filter(s => String(s.by) === me && today(s.at))
        .slice(0, 1)
        .map(s => ({ kind: 'signed', key: `a${a.versionID}-${a.id}`, at: ms(s.at), approval: a })),
    ),
    ...reminders
      .filter(r => today(r.dismissedAt) && (!r.dismissedBy || String(r.dismissedBy) === me))
      .map(r => ({
        kind: 'dismissed',
        key: `m${r.reminderID}`,
        at: ms(r.dismissedAt),
        reminder: r,
      })),
  ]
  return out.sort((a, b) => b.at - a.at)
}
