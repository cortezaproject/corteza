// A version's event log: the filter as the server reads it, the chart's bars
// from the server's per-day counts, and the list grouped by day. Entries are
// the server's: resource, action, description, error, delta, area
// ("<stage>" or "<stage>.<section>", empty when no section shows it).

import { typeOf } from './changelog'

// The ranges offered, by key, in days back from today; 'ytd' is from the
// first of January. No range is everything.
export const RANGES = [
  ['1D', 1],
  ['5D', 5],
  ['1M', 31],
  ['6M', 183],
  ['YTD', 'ytd'],
  ['1Y', 365],
  ['5Y', 1825],
]

export const OUTCOMES = ['failed', 'succeeded']

const DAY = 86400000

const utcDay = d => new Date(Date.UTC(d.getUTCFullYear(), d.getUTCMonth(), d.getUTCDate()))

export const dayKey = d => d.toISOString().slice(0, 10)

// The first instant `range` covers, as of `now`; null for no range.
export const rangeStart = (range, now = new Date()) => {
  const days = RANGES.find(([key]) => key === range)?.[1]
  if (!days) return null
  if (days === 'ytd') return new Date(Date.UTC(now.getUTCFullYear(), 0, 1))
  return new Date(utcDay(now).getTime() - (days - 1) * DAY)
}

// The query the event log and its counts are read with.
export const eventQuery = (filter, now = new Date()) => {
  const from = rangeStart(filter.range, now)
  return {
    ...(from ? { from: from.toISOString() } : {}),
    ...(filter.stage ? { stage: filter.stage } : {}),
    ...(filter.outcome ? { outcome: filter.outcome } : {}),
    ...(filter.actor ? { actorID: filter.actor } : {}),
    ...(filter.trace ? { traceID: filter.trace } : {}),
  }
}

// The chart's bars from `days` ([{ day: 'YYYY-MM-DD', events, errors }]):
// a bar a day over a month or less, a week up to half a year, a month beyond.
// The span is the range's; with none, from the first counted day, the last
// month at least.
export const chartBins = (days, range, now = new Date()) => {
  const end = utcDay(now)
  const month = new Date(end.getTime() - 30 * DAY)
  const first = days.length ? new Date(`${days[0].day}T00:00:00Z`) : month
  const start = utcDay(rangeStart(range, now) || (first < month ? first : month))
  const span = Math.round((end - start) / DAY) + 1
  const unit = span <= 31 ? 'day' : span <= 183 ? 'week' : 'month'

  const binOf = d =>
    unit === 'day'
      ? dayKey(d)
      : unit === 'week'
        ? dayKey(new Date(start.getTime() + Math.floor((d - start) / (7 * DAY)) * 7 * DAY))
        : dayKey(new Date(Date.UTC(d.getUTCFullYear(), d.getUTCMonth(), 1)))

  const bins = []
  const byKey = {}
  for (let d = start; d <= end; d = new Date(d.getTime() + DAY)) {
    const key = binOf(d)
    if (!byKey[key]) bins.push((byKey[key] = { key, unit, events: 0, errors: 0 }))
  }
  for (const { day, events, errors } of days) {
    const bin = byKey[binOf(new Date(`${day}T00:00:00Z`))]
    if (!bin) continue
    bin.events += events
    bin.errors += errors
  }
  return bins
}

// The chart's scale: at least `floor`, and the peak above that.
export const chartTop = (bins, floor = 7) => Math.max(floor, ...bins.map(b => b.events))

// Entries under their day, in the viewer's time zone, newest first as listed.
export const dayGroups = entries => {
  const groups = []
  for (const e of entries) {
    const d = new Date(e.timestamp)
    const key = `${d.getFullYear()}-${d.getMonth()}-${d.getDate()}`
    const last = groups[groups.length - 1]
    if (last?.key === key) last.entries.push(e)
    else groups.push({ key, at: e.timestamp, entries: [e] })
  }
  return groups
}

// The area's stage and section keys.
export const areaParts = entry => String(entry.area || '').split('.')

// The locale key an action is worded by when its kind and verb would read
// wrong: a draft's namespace is cloned from the live one as the draft is made,
// and a notification is sent to someone rather than created.
const PHRASES = {
  'compose:namespace clone': 'branched',
  'system:notification create': 'notificationSent',
}

export const phraseOf = entry => PHRASES[`${typeOf(entry.resource)} ${entry.action}`] || ''

// A request's service level warning or breach as worded: the locale key
// (with 'Nobody' when no one was told), the clock, who was told and the
// request's title; null for any other entry.
export const slaWords = entry => {
  const sla = entry.sla
  if (!sla) return null
  const key = entry.action === 'slaBreached' ? 'breached' : 'warned'
  const userIDs = (sla.notifiedIDs || []).map(String).filter(Boolean)
  return {
    key: userIDs.length ? key : `${key}Nobody`,
    clock: sla.clock === 'respond' ? 'respond' : 'resolve',
    userIDs,
    request: String(sla.request || ''),
  }
}

// The log's own description, empty when it is a template left unfilled.
export const described = entry => {
  const text = String(entry.description || '')
  return /\{\w+\}/.test(text) ? '' : text
}
