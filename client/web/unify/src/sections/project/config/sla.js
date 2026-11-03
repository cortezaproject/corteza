// A Manage request's service level: the clocks the server fixed for it, read
// at a moment. The server sets the deadlines, moves them later after a pause
// and records the first response; this only says where each clock stands.

// The share of a target after which a clock is near breach.
export const WARN = 0.75

export const POLICIES = ['standard', 'statutory_30d', 'statutory_72h', 'due_date']

const CLOSED = ['resolved', 'closed']
const MINUTE = 60 * 1000

// A request's service level as the API returns it, or null without one.
export const slaFromApi = raw => {
  const policy = raw.meta?.slaPolicy || ''
  if (!policy) return null
  return {
    policy,
    respondMins: Number(raw.meta?.respondMins) || 0,
    resolveMins: Number(raw.meta?.resolveMins) || 0,
    respondBy: raw.respondBy || '',
    resolveBy: raw.resolveBy || '',
    respondedAt: raw.respondedAt || '',
    pausedAt: raw.pausedAt || '',
  }
}

const ms = v => (v ? new Date(v).getTime() : NaN)

// One clock of request `r` at `now`: `respond` or `resolve`. Null when the
// request has no such deadline. `state` is ok, near, breached, paused, met or
// late; `minutes` is the time left, or past the deadline once breached or
// late; `pct` is the share of the target used, for a bar.
export const slaClock = (r, which, now = Date.now()) => {
  const sla = r?.sla
  const respond = which === 'respond'
  const deadline = ms(respond ? sla?.respondBy : sla?.resolveBy)
  if (!sla || Number.isNaN(deadline)) return null

  const target = (respond ? sla.respondMins : sla.resolveMins) * MINUTE
  const doneAt = respond
    ? ms(sla.respondedAt)
    : CLOSED.includes(r.status)
      ? ms(r.resolvedAt) || now
      : NaN
  const done = !Number.isNaN(doneAt)
  const paused = !done && !!sla.pausedAt
  const at = done ? doneAt : paused ? ms(sla.pausedAt) : now
  const left = deadline - at

  const pct = target > 0 ? Math.min(1, Math.max(0, 1 - left / target)) : left > 0 ? 0 : 1
  const state = done
    ? left < 0
      ? 'late'
      : 'met'
    : paused
      ? 'paused'
      : left <= 0
        ? 'breached'
        : pct >= WARN
          ? 'near'
          : 'ok'
  return {
    which,
    state,
    pct,
    targetMins: Math.round(target / MINUTE),
    minutes: Math.max(0, Math.round(Math.abs(left) / MINUTE)),
  }
}

// The clocks a request shows: a due date alone under a due-date policy, else
// its first response and its resolution.
export const slaClocks = (r, now = Date.now()) =>
  (r?.sla?.policy === 'due_date' ? ['resolve'] : ['respond', 'resolve'])
    .map(which => slaClock(r, which, now))
    .filter(Boolean)

// The clock that runs now: the first response until it is given, then the
// resolution.
export const activeClock = (r, now = Date.now()) => {
  const clocks = slaClocks(r, now)
  const respond = clocks.find(c => c.which === 'respond')
  if (respond && respond.state !== 'met' && respond.state !== 'late') return respond
  return clocks.find(c => c.which === 'resolve') || null
}

// A number of minutes as its two largest units: 45m, 3h 10m, 2d 4h.
export const durationParts = mins => {
  const m = Math.max(0, Math.round(mins))
  if (m < 60) return [{ unit: 'm', n: m }]
  if (m < 1440)
    return [
      { unit: 'h', n: Math.floor(m / 60) },
      { unit: 'm', n: m % 60 },
    ].filter((p, i) => i === 0 || p.n)
  return [
    { unit: 'd', n: Math.floor(m / 1440) },
    { unit: 'h', n: Math.floor((m % 1440) / 60) },
  ].filter((p, i) => i === 0 || p.n)
}

// The pill tone each state is drawn in.
export const SLA_TONE = {
  ok: 'positive',
  near: 'attention',
  breached: 'negative',
  paused: 'neutral',
  met: 'positive',
  late: 'negative',
}

// The bar colour each state is drawn in.
export const SLA_BAR = {
  ok: 'bg-green-500',
  near: 'bg-amber-500',
  breached: 'bg-red-500',
  paused: 'bg-surface-400',
  met: 'bg-green-500',
  late: 'bg-red-500',
}

// Whether a request's running clock is near its breach or past it: open,
// not paused, at the warning share of its target or beyond.
export const isHot = (r, now = Date.now()) => {
  const c = activeClock(r, now)
  return !!c && (c.state === 'near' || c.state === 'breached')
}

// Nearest service level first: a running clock before a paused one, the
// most of its target used first; requests without a clock last.
export const bySla =
  (now = Date.now()) =>
  (a, b) => {
    const rank = r => {
      const c = activeClock(r, now)
      if (!c || c.state === 'met' || c.state === 'late') return [2, 0]
      return [c.state === 'paused' ? 1 : 0, -c.pct - (c.state === 'breached' ? c.minutes : 0)]
    }
    const [x, y] = [rank(a), rank(b)]
    return x[0] - y[0] || x[1] - y[1]
  }
