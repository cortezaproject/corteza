// A Manage request's service level: the clocks the server fixed for it, read
// at a moment. The server sets the deadlines, moves them later after a pause
// and records the first response; this only says where each clock stands.

// The share of a target after which a clock is near breach, unless the desk
// sets another.
export const WARN = 0.75

// The standard policy's first response and resolution targets in minutes,
// by priority, unless the desk sets others.
export const DEFAULT_TARGETS = {
  critical: [15, 240],
  high: [30, 480],
  medium: [240, 1440],
  low: [480, 4800],
}

// The levels a request's impact and urgency take, highest first.
export const LEVELS = ['high', 'medium', 'low']

// The priorities by their number, P1 first.
export const PRIORITY_BY_NUMBER = ['critical', 'high', 'medium', 'low']

// The impact × urgency table a desk starts with: the row is the impact, the
// column the urgency, each cell a priority number from 1 to 4.
export const DEFAULT_MATRIX = [
  [1, 2, 3],
  [2, 3, 4],
  [3, 4, 4],
]

const validMatrix = m =>
  Array.isArray(m) &&
  m.length === 3 &&
  m.every(
    row =>
      Array.isArray(row) &&
      row.length === 3 &&
      row.every(p => Number.isInteger(p) && p >= 1 && p <= 4),
  )

// A priority's number ("critical" is 1).
export const priorityNumber = p => PRIORITY_BY_NUMBER.indexOf(p) + 1

// The priority an impact and an urgency give through a desk's table; '' when
// either is not a level.
export const priorityFor = (sla, impact, urgency) => {
  const [i, u] = [LEVELS.indexOf(impact), LEVELS.indexOf(urgency)]
  if (i < 0 || u < 0) return ''
  return PRIORITY_BY_NUMBER[slaSettings(sla).matrix[i][u] - 1]
}

// A desk's service level settings with every unset part at its default.
export const slaSettings = (sla = {}) => ({
  targets: Object.fromEntries(
    Object.entries(DEFAULT_TARGETS).map(([p, t]) => {
      const own = sla.targets?.[p]
      return [p, own?.[0] > 0 && own?.[1] > 0 ? [own[0], own[1]] : [...t]]
    }),
  ),
  warnPct: sla.warnPct >= 1 && sla.warnPct <= 99 ? sla.warnPct : WARN * 100,
  pauseCustomer: sla.pauseCustomer ?? true,
  pauseThirdParty: sla.pauseThirdParty ?? true,
  escalateTo: sla.escalateTo || '',
  matrix: validMatrix(sla.matrix)
    ? sla.matrix.map(row => [...row])
    : DEFAULT_MATRIX.map(row => [...row]),
})

export const slaWarnShare = sla => slaSettings(sla).warnPct / 100

// Minutes as a Go duration for a duration input, and back.
export const minutesToDuration = mins => (mins % 60 ? `${mins}m` : `${mins / 60}h`)
const UNIT_MINUTES = { s: 1 / 60, m: 1, h: 60, d: 1440 }
export const durationToMinutes = value => {
  let total = 0
  for (const [, n, unit] of String(value || '').matchAll(/(\d+(?:\.\d+)?)([smhd])/g))
    total += Number(n) * UNIT_MINUTES[unit]
  return Math.round(total)
}

// The triage advisor's settings with what is missing filled in: off, not
// reading privacy requests, on the default provider and its own model.
export const advisorSettings = (a = {}) => ({
  on: !!a?.on,
  privacy: !!a?.privacy,
  providerID: String(a?.providerID || ''),
  model: String(a?.model || ''),
})

// The decision targets a gate request can run to: a normal change in
// calendar days, an emergency in hours.
export const APPROVAL_NORMAL_DAYS = [1, 2, 3, 5, 10]
export const APPROVAL_EMERGENCY_HOURS = [1, 2, 4, 8]

// The approval decision targets with what is missing filled in: 3 days and
// 4 hours.
export const approvalTargets = (a = {}) => ({
  normalDays: APPROVAL_NORMAL_DAYS.includes(a?.normalDays) ? a.normalDays : 3,
  emergencyHours: APPROVAL_EMERGENCY_HOURS.includes(a?.emergencyHours) ? a.emergencyHours : 4,
})

// An LLM provider's name as the desk shows it.
export const providerName = p =>
  String(p?.meta?.short || p?.handle || p?.provider || p?.llmProviderID || '').trim()

// The intake channels a desk starts with, as the server's DefaultDeskChannels:
// a live-contact channel is one where the agent spoke to the requester.
export const DEFAULT_CHANNELS = [
  { id: 'phone', name: 'Phone call', enabled: true, liveContact: true },
  { id: 'walk_in', name: 'Walk-in', enabled: true, liveContact: true },
  { id: 'email', name: 'Email', enabled: true, liveContact: false },
  { id: 'chat', name: 'Chat', enabled: true, liveContact: false },
]

// The desk's intake channels, or the defaults while none are saved.
export const intakeChannels = intake =>
  intake?.channels?.length
    ? intake.channels.map(c => ({
        id: c.id,
        name: c.name,
        enabled: !!c.enabled,
        liveContact: !!c.liveContact,
      }))
    : DEFAULT_CHANNELS.map(c => ({ ...c }))

// A new channel's ID from its name as the server gives it: lower case, each
// run of other characters one underscore, numbered when taken.
export const channelID = (name, taken = new Set()) => {
  const base =
    String(name || '')
      .toLowerCase()
      .replace(/[^a-z0-9]+/g, '_')
      .replace(/^_+|_+$/g, '') || 'channel'
  let id = base
  for (let n = 2; taken.has(id); n++) id = `${base}_${n}`
  return id
}

// The channels with a new one's ID filled in from its name.
export const channelsWithIDs = channels => {
  const taken = new Set(channels.map(c => c.id).filter(Boolean))
  return channels.map(c => {
    if (c.id || !String(c.name || '').trim()) return c
    const id = channelID(c.name.trim(), taken)
    taken.add(id)
    return { ...c, id }
  })
}

// What a save changes in the intake channels, as the server logs it: each
// channel added, renamed, switched on or off or for live contact, then each
// removed.
const intakeChanges = (old, next) => {
  const was = new Map(intakeChannels(old).map(c => [c.id, c]))
  const onOff = b => (b ? 'on' : 'off')
  const out = []
  for (const c of channelsWithIDs(intakeChannels(next))) {
    const f = `intake.${c.id}`
    const p = was.get(c.id)
    was.delete(c.id)
    if (!p) {
      out.push({ field: f, old: '', new: c.name.trim() })
      continue
    }
    if (p.name !== c.name.trim()) out.push({ field: `${f}.name`, old: p.name, new: c.name.trim() })
    if (p.enabled !== c.enabled)
      out.push({ field: `${f}.enabled`, old: onOff(p.enabled), new: onOff(c.enabled) })
    if (p.liveContact !== c.liveContact)
      out.push({ field: `${f}.liveContact`, old: onOff(p.liveContact), new: onOff(c.liveContact) })
  }
  for (const c of was.values()) out.push({ field: `intake.${c.id}`, old: c.name, new: '' })
  return out
}

// What a save of the desk's settings changes, as the server logs it: each
// field from old to new as text.
export const deskChanges = (old, next) => {
  const [a, b] = [slaSettings(old.sla), slaSettings(next.sla)]
  const out = []
  const add = (field, o, n) =>
    String(o) !== String(n) && out.push({ field, old: String(o), new: String(n) })
  for (const p of Object.keys(DEFAULT_TARGETS)) {
    add(`sla.targets.${p}.respond`, a.targets[p][0], b.targets[p][0])
    add(`sla.targets.${p}.resolve`, a.targets[p][1], b.targets[p][1])
  }
  add('sla.warnPct', a.warnPct, b.warnPct)
  add('sla.pauseCustomer', a.pauseCustomer, b.pauseCustomer)
  add('sla.pauseThirdParty', a.pauseThirdParty, b.pauseThirdParty)
  add('sla.escalateTo', a.escalateTo, b.escalateTo)
  LEVELS.forEach((impact, i) =>
    LEVELS.forEach((urgency, u) =>
      add(`sla.matrix.${impact}.${urgency}`, a.matrix[i][u], b.matrix[i][u]),
    ),
  )
  const queues = [
    ...new Set([...Object.keys(old.queues || {}), ...Object.keys(next.queues || {})]),
  ].sort()
  for (const q of queues) {
    add(`queues.${q}.ownerID`, old.queues?.[q]?.ownerID || '', next.queues?.[q]?.ownerID || '')
    add(`queues.${q}.reviewOn`, old.queues?.[q]?.reviewOn || '', next.queues?.[q]?.reviewOn || '')
  }
  const [x, y] = [advisorSettings(old.advisor), advisorSettings(next.advisor)]
  add('advisor.on', x.on, y.on)
  add('advisor.privacy', x.privacy, y.privacy)
  add('advisor.providerID', x.providerID, y.providerID)
  add('advisor.model', x.model, y.model)
  const [m, n] = [approvalTargets(old.approvals), approvalTargets(next.approvals)]
  add('approvals.normalDays', m.normalDays, n.normalDays)
  add('approvals.emergencyHours', m.emergencyHours, n.emergencyHours)
  if (next.intake) out.push(...intakeChanges(old.intake, next.intake))
  return out
}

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
export const slaClock = (r, which, now = Date.now(), warn = WARN) => {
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
        : pct >= warn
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
export const slaClocks = (r, now = Date.now(), warn = WARN) =>
  (r?.sla?.policy === 'due_date' ? ['resolve'] : ['respond', 'resolve'])
    .map(which => slaClock(r, which, now, warn))
    .filter(Boolean)

// The clock that runs now: the first response until it is given, then the
// resolution.
export const activeClock = (r, now = Date.now(), warn = WARN) => {
  const clocks = slaClocks(r, now, warn)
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

// The text colour each state is written in.
export const SLA_TEXT = {
  ok: 'text-green-700 dark:text-green-300',
  near: 'text-amber-700 dark:text-amber-300',
  breached: 'text-red-700 dark:text-red-300',
  paused: 'text-muted-color',
  met: 'text-green-700 dark:text-green-300',
  late: 'text-red-700 dark:text-red-300',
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
export const isHot = (r, now = Date.now(), warn = WARN) => {
  const c = activeClock(r, now, warn)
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

// The impact and urgency that give a priority through a desk's table: the
// pair it stands for when the table gives it there, otherwise the first cell
// that does, highest impact first.
const STANDS_FOR = {
  critical: ['high', 'high'],
  high: ['high', 'medium'],
  medium: ['medium', 'medium'],
  low: ['low', 'low'],
}
export const classFor = (sla, priority) => {
  const pair = STANDS_FOR[priority] || STANDS_FOR.medium
  if (priorityFor(sla, ...pair) === priority) return pair
  const m = slaSettings(sla).matrix
  for (let i = 0; i < 3; i++)
    for (let u = 0; u < 3; u++)
      if (PRIORITY_BY_NUMBER[m[i][u] - 1] === priority) return [LEVELS[i], LEVELS[u]]
  return pair
}
