import { resourceKind } from '@planetcrust/human-vue'

// The runs log speaks one vocabulary for every engine: a TAQ execution, a
// workflow session and a Corredor script run are each a run, in one of these
// statuses.
export const RUN_STATUSES = ['running', 'waiting', 'completed', 'failed', 'cancelled']

export const RUN_KINDS = ['taq', 'workflow', 'script']

// The RBAC type of each engine's automation
const KIND_TYPE = {
  taq: 'automation:ng-automation',
  workflow: 'automation:workflow',
  script: 'corredor:script',
}

export function runKindType(kind) {
  return KIND_TYPE[kind] || ''
}

export function runKindIcon(kind) {
  return resourceKind(KIND_TYPE[kind])?.icon || ''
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

// A script run's script page; a script is named by its handle and has no ID
function scriptPage(run, query = {}) {
  return { name: 'automation.scripts.detail', params: { script: run.automationHandle }, query }
}

// The automation's own editor, or a script's page
export function automationRoute(run) {
  if (run.kind === 'script') return scriptPage(run)
  return run.kind === 'taq'
    ? { name: 'automation.taq.edit', params: { automationID: run.automationID } }
    : { name: 'automation.workflows.edit', params: { workflowID: run.automationID } }
}

// The run's detail page; a script run opens on its script's page
export function runRoute(run) {
  if (run.kind === 'script') return scriptPage(run, { run: run.runID })
  return run.kind === 'taq'
    ? { name: 'automation.sessions.taq', params: { runID: run.runID } }
    : { name: 'automation.sessions.view', params: { sessionID: run.runID } }
}

export function automationLabel(run) {
  return run.automationName || run.automationHandle || run.automationID
}
