import { rangeStart } from './eventLog'

// Setup › MCP History: how a recorded MCP session and its tool calls read.

// A session's status as a pill tone.
export const STATUS_TONES = {
  applied: 'positive',
  readOnly: 'neutral',
  denied: 'negative',
  failed: 'attention',
}

// How each kind of tool call is drawn: its tag and dot, in the console hues.
export const CALL_KINDS = {
  read: {
    tag: 'bg-surface-100 text-muted-color dark:bg-surface-800',
    dot: 'bg-surface-400',
    result: '',
  },
  write: {
    tag: 'bg-blue-50 text-blue-700 dark:bg-blue-950 dark:text-blue-300',
    dot: 'bg-blue-600 dark:bg-blue-400',
    result: '',
  },
  denied: {
    tag: 'bg-red-50 text-red-700 dark:bg-red-950 dark:text-red-300',
    dot: 'bg-red-600 dark:bg-red-400',
    result: 'text-red-700 dark:text-red-400',
  },
  failed: {
    tag: 'bg-orange-50 text-orange-700 dark:bg-orange-950 dark:text-orange-300',
    dot: 'bg-orange-600 dark:bg-orange-400',
    result: 'text-orange-700 dark:text-orange-400',
  },
}

export const callKind = outcome => CALL_KINDS[outcome] || CALL_KINDS.read

// The tools a session called, in the order first called, as one line.
export const toolChain = tools => (tools || []).join(' → ')

// Whole minutes between two ISO timestamps, at least zero.
export const durationMinutes = (from, to) => {
  const ms = new Date(to).getTime() - new Date(from).getTime()
  return Number.isFinite(ms) && ms > 0 ? Math.floor(ms / 6e4) : 0
}

// "14 min", "under a minute", "1 h 5 min", through t.
export const durationLabel = (t, from, to) => {
  const min = durationMinutes(from, to)
  if (min < 1) return t('project.console.mcpHistory.duration.underMinute')
  if (min < 60) return t('project.console.mcpHistory.duration.minutes', { min })
  const h = Math.floor(min / 60)
  const rest = min % 60
  return rest
    ? t('project.console.mcpHistory.duration.hoursMinutes', { h, min: rest })
    : t('project.console.mcpHistory.duration.hours', { h })
}

// "6 tool calls · 4 writes · 14 min · 3 changes", through t.
export const statsLine = (t, s) =>
  [
    t('project.console.mcpHistory.stats.calls', { count: s.callCount }, s.callCount),
    t('project.console.mcpHistory.stats.writes', { count: s.writeCount }, s.writeCount),
    durationLabel(t, s.startedAt, s.endedAt),
    s.changeCount
      ? t('project.console.mcpHistory.stats.changes', { count: s.changeCount }, s.changeCount)
      : t('project.console.mcpHistory.stats.noChanges'),
  ].join(' · ')

// "Claude Code · 2.3.0", or the name alone.
export const clientLabel = s => [s.clientName, s.clientVersion].filter(Boolean).join(' · ')

// A section key ("setup.cdn") or a stage alone ("manage"), split.
export const areaOf = key => {
  const [stage, section = ''] = String(key || '').split('.')
  return { stage, section }
}

// The statuses a session can amount to, in the order the filter lists them.
export const MCP_STATUSES = ['applied', 'readOnly', 'denied', 'failed']

// The query an MCP history page's filter asks the server for: a status, an
// MCP client, a person, a project (organisation-wide) and a period.
export const historyQuery = (filter, now = new Date()) => {
  const from = rangeStart(filter.range, now)
  return {
    ...(filter.status ? { status: [filter.status] } : {}),
    ...(filter.client ? { client: [filter.client] } : {}),
    ...(filter.person ? { userID: [filter.person] } : {}),
    ...(filter.project !== undefined && filter.project !== ''
      ? { projectID: [filter.project] }
      : {}),
    ...(from ? { from: from.toISOString() } : {}),
  }
}
