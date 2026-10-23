import { hue, resourceKind } from '@planetcrust/human-vue'

// The runs log speaks one vocabulary for both engines: a TAQ execution and a
// workflow session are both a run, in one of these statuses.
export const RUN_STATUSES = ['running', 'waiting', 'completed', 'failed', 'cancelled']

export const RUN_KINDS = ['taq', 'workflow']

// The RBAC type of each engine's automation
const KIND_TYPE = {
  taq: 'automation:ng-automation',
  workflow: 'automation:workflow',
}

export function runKindType(kind) {
  return KIND_TYPE[kind] || ''
}

export function runKindIcon(kind) {
  return resourceKind(KIND_TYPE[kind])?.icon || ''
}

// The text colour of the engine's icon
export function runKindTint(kind) {
  const k = resourceKind(KIND_TYPE[kind])
  return k ? hue(k.hue).text : 'text-muted-color'
}

const STATUS_SEVERITY = {
  running: 'info',
  waiting: 'warn',
  completed: 'success',
  failed: 'danger',
  cancelled: 'secondary',
}

export function runStatusSeverity(status) {
  return STATUS_SEVERITY[status] || 'secondary'
}

// How long a run took, or has taken so far when `now` is given; empty for a
// run still going without one.
export function runDuration(run, now) {
  if (!run?.startedAt) return ''
  const end = run.completedAt || now
  if (!end) return ''

  const ms = new Date(end) - new Date(run.startedAt)
  if (!(ms >= 0)) return ''
  if (ms < 1000) return `${ms} ms`
  if (ms < 60000) return `${(ms / 1000).toFixed(1)} s`

  const min = Math.floor(ms / 60000)
  const sec = Math.round((ms % 60000) / 1000)
  if (min < 60) return sec ? `${min} min ${sec} s` : `${min} min`

  const h = Math.floor(min / 60)
  return min % 60 ? `${h} h ${min % 60} min` : `${h} h`
}

// The automation's own editor
export function automationRoute(run) {
  return run.kind === 'taq'
    ? { name: 'automation.taq.edit', params: { automationID: run.automationID } }
    : { name: 'automation.workflows.edit', params: { workflowID: run.automationID } }
}

// The run's detail page
export function runRoute(run) {
  return run.kind === 'taq'
    ? { name: 'automation.sessions.taq', params: { runID: run.runID } }
    : { name: 'automation.sessions.view', params: { sessionID: run.runID } }
}

export function automationLabel(run) {
  return run.automationName || run.automationHandle || run.automationID
}
