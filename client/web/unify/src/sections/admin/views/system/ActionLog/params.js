// The time ranges the list offers, newest first; `custom` takes the from/to
// picked by hand, `any` sends no bounds.
export const RANGES = [
  { key: 'any' },
  { key: '1h', ms: 36e5 },
  { key: '24h', ms: 864e5 },
  { key: '7d', ms: 7 * 864e5 },
  { key: '30d', ms: 30 * 864e5 },
  { key: 'custom' },
]

// The from/to a filter's range stands for at `now`.
export function rangeBounds(filter, now = new Date()) {
  if (filter.range === 'custom') return { from: filter.from, to: filter.to }
  const preset = RANGES.find(r => r.key === filter.range)
  if (!preset?.ms) return { from: null, to: null }
  return { from: new Date(now.getTime() - preset.ms), to: null }
}

// How many events a page shows unless the viewer picks another.
export const PAGE_SIZE = 50

// The list request for the page's filters: only what is set, and the cursor
// when loading older events.
export function buildParams(filter, beforeActionID, now = new Date()) {
  const { from, to } = rangeBounds(filter, now)
  return {
    from: from ? from.toISOString() : undefined,
    to: to ? to.toISOString() : undefined,
    resource: filter.resource || undefined,
    action: filter.action || undefined,
    origin: filter.origin || undefined,
    // actorID can be null when cleared via Select's clear button
    actorID: filter.actorID ? [filter.actorID] : undefined,
    agentID: filter.agentID || undefined,
    authClientID: filter.authClientID || undefined,
    projectID: filter.projectID || undefined,
    traceID: filter.traceID || undefined,
    severity:
      filter.severity === null || filter.severity === undefined || filter.severity === ''
        ? undefined
        : String(filter.severity),
    beforeActionID: beforeActionID || undefined,
    limit: PAGE_SIZE,
  }
}
