import { runDuration } from '../Session/runs'

/**
 * Facts about the runs of a Corredor script, read off the `ScriptRun` shape
 * `automationRuns` lists and the run summary a run or test answers with.
 */

// What started a run, as the server records it
export const SCRIPT_RUN_KINDS = ['manual', 'event', 'scheduled', 'iterator', 'test']

// How a run ended; a script run is stored once it has ended
export const SCRIPT_RUN_STATUSES = ['completed', 'failed', 'aborted']

const STATUS_SEVERITY = {
  completed: 'success',
  failed: 'danger',
  aborted: 'warn',
}

export function scriptRunSeverity(status) {
  return STATUS_SEVERITY[status] || 'secondary'
}

// The events a script can be tested with, by what it runs against
export const TEST_EVENTS = {
  system: ['onManual', 'onInterval', 'onTimestamp'],
  record: [
    'onManual',
    'beforeCreate',
    'beforeUpdate',
    'beforeDelete',
    'afterCreate',
    'afterUpdate',
    'afterDelete',
  ],
}

// The resource type a manual trigger names, by the target it runs against
const TARGET_RESOURCE = {
  system: 'system',
  record: 'compose:record',
}

/**
 * The most recent run of each script, by script name.
 */
export function lastRunsByScript(runs) {
  const last = new Map()

  ;(runs || []).forEach(run => {
    if (!run?.script) return
    const seen = last.get(run.script)
    if (!seen || new Date(run.createdAt) > new Date(seen.createdAt)) last.set(run.script, run)
  })

  return last
}

/**
 * How long a run took, from when it was created to when it completed.
 */
export function scriptRunDuration(run) {
  if (!run) return ''
  if (typeof run.durationMs === 'number') {
    return runDuration({ startedAt: new Date(0), completedAt: new Date(run.durationMs) })
  }
  return runDuration({ startedAt: run.createdAt, completedAt: run.completedAt })
}

/**
 * Whether the script runs inside Corredor, where the server can run it.
 */
export function isServerScript(script) {
  return String(script?.name || '').startsWith('/server-scripts/')
}

/**
 * What a manual trigger of the script runs against: `system`, `record`, both
 * or neither. Only those are what a person can start from here.
 */
export function manualTargets(script) {
  const targets = new Set()

  ;(script?.triggers || []).forEach(trigger => {
    if (!(trigger?.eventTypes || []).includes('onManual')) return
    Object.entries(TARGET_RESOURCE).forEach(([target, resource]) => {
      if ((trigger?.resourceTypes || []).includes(resource)) targets.add(target)
    })
  })

  return ['system', 'record'].filter(target => targets.has(target))
}

/**
 * The modes the panel offers for a script: `run` when a manual trigger lets
 * the server start it, `test` for any server script the caller may test.
 */
export function scriptModes(script, { canTest } = {}) {
  if (!isServerScript(script)) return []

  const modes = []
  if (manualTargets(script).length) modes.push('run')
  if (canTest) modes.push('test')
  return modes
}

/**
 * What a mode can run the script against.
 */
export function modeTargets(script, mode) {
  return mode === 'run' ? manualTargets(script) : ['system', 'record']
}

/**
 * The events a mode can hand the script, for a target: a run is always the
 * manual event, a test any event of the target.
 */
export function modeEvents(mode, target) {
  return mode === 'run' ? ['onManual'] : TEST_EVENTS[target] || []
}

/**
 * The namespace and module a record trigger narrows to, by slug and handle.
 */
export function recordConstraints(script) {
  const found = { namespace: '', module: '' }

  ;(script?.triggers || []).forEach(trigger => {
    if (!(trigger?.resourceTypes || []).includes('compose:record')) return
    ;(trigger?.constraints || []).forEach(({ name, op, value }) => {
      if (!(name in found) || found[name]) return
      if (op && op !== '=' && op !== 'eq') return
      if (Array.isArray(value) && value.length === 1) found[name] = String(value[0])
    })
  })

  return found
}

/**
 * The arguments typed as JSON, or why they are not an object. Nothing typed is
 * no arguments.
 */
export function parseArgs(text) {
  const trimmed = String(text || '').trim()
  if (!trimmed) return { args: undefined, error: '' }

  let parsed
  try {
    parsed = JSON.parse(trimmed)
  } catch (e) {
    return { args: undefined, error: e.message }
  }

  if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
    return { args: undefined, error: 'not-an-object' }
  }

  return { args: parsed, error: '' }
}

/**
 * A run's result as indented JSON, or empty when it has none. The stored run
 * keeps it as a JSON string; a response hands it over as a value.
 */
export function formatResult(result) {
  if (result === undefined || result === null || result === '') return ''

  if (typeof result === 'string') {
    try {
      return JSON.stringify(JSON.parse(result), null, 2)
    } catch {
      return result
    }
  }

  return JSON.stringify(result, null, 2)
}

/**
 * A record's values one row per field, a multi-value field's values together.
 */
export function recordValueRows(record) {
  const rows = new Map()

  ;(record?.values || []).forEach(({ name, value }) => {
    if (!rows.has(name)) rows.set(name, [])
    rows.get(name).push(value)
  })

  return [...rows.entries()].map(([name, values]) => ({
    name,
    value: values.filter(v => v !== undefined && v !== null && v !== '').join(', '),
  }))
}

/**
 * The run the console shows, from a stored run or a run summary, with what the
 * summary leaves out filled in from the request that made it.
 */
export function consoleRun(run, extra = {}) {
  if (!run) return null

  return {
    runID: run.runID || '',
    script: run.script || extra.script || '',
    kind: run.kind || extra.kind || '',
    status: run.status || '',
    eventType: run.eventType || extra.eventType || '',
    resourceType: run.resourceType || extra.resourceType || '',
    traceID: run.traceID || '',
    runAs: run.runAs || '',
    createdBy: run.createdBy || '',
    createdAt: run.createdAt || '',
    duration: scriptRunDuration(run),
    logs: Array.isArray(run.logs) ? run.logs : [],
    error: run.error || '',
    stack: run.stack || '',
    result: formatResult(run.result !== undefined ? run.result : extra.result),
  }
}

/**
 * The script's own page, a run of it opened when one is given.
 */
export function scriptRoute(name, runID) {
  return {
    name: 'automation.scripts.detail',
    params: { script: name },
    query: runID ? { run: runID } : {},
  }
}
