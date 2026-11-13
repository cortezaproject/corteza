import { NoID } from '@planetcrust/human-js'
import { slugOf, uniqueHandle } from './agents'

// Build › Automations: what an automation card states about a TAQ or a
// workflow. Wording comes back as keys under `project.console.automations`
// with their params; the register translates them.

const hasID = id => !!id && String(id) !== NoID

export const taqName = taq => String(taq?.meta?.short || taq?.handle || '').trim()

// The triggers a TAQ holds, without deleted ones.
export const taqTriggers = taq => (taq?.triggers || []).filter(t => t && !t.deletedAt)

// The first value a trigger's constraint `name` holds, or ''.
export const constraintValue = (trigger, name) =>
  String(
    (trigger?.constraints || []).find(c => c?.name === name)?.values?.[0]?.['@value'] ?? '',
  ).trim()

// A module named by `ref`: its name, else its handle, else the reference as
// given. `by` is `id` or `handle` when the reference is known to be one; any
// other value matches either.
export const moduleLabel = (ref, modules = [], by = '') => {
  const byID = x => String(x.moduleID) === ref
  const byHandle = x => !!x.handle && x.handle === ref
  const match = by === 'id' ? byID : by === 'handle' ? byHandle : x => byID(x) || byHandle(x)
  const m = modules.find(match)
  return String(m?.name || m?.handle || ref)
}

// The module a TAQ trigger watches: its `module` constraint, an ID or a handle.
export const taqModuleRef = trigger => ({ value: constraintValue(trigger, 'module'), by: '' })

// Workflow trigger constraints that name a module, as the compose event
// matchers read them.
const MODULE_BY = {
  module: 'handle',
  'module.handle': 'handle',
  id: 'id',
  'module.id': 'id',
  moduleID: 'id',
}

// The module a workflow trigger watches: the first constraint naming one,
// with its first value; an empty value when none does.
export const workflowModuleRef = trigger => {
  const c = (trigger?.constraints || []).find(c => MODULE_BY[c?.name] && c.values?.length)
  if (!c) return { value: '', by: '' }
  const v = c.values[0]
  const value = String((v && typeof v === 'object' ? v['@value'] : v) ?? '').trim()
  return { value, by: MODULE_BY[c.name] }
}

const LIFECYCLE = /^(before|after)(Create|Update|Delete|Undelete|Suspend|Unsuspend)$/
const WEBHOOK = 'corteza::system:connection-webhook/'

// What starts the automation through one trigger: `{ key, params }`, the key
// under `triggers`. `moduleRef` reads the module a record trigger watches.
export const triggerSummary = (trigger, modules = [], moduleRef = taqModuleRef) => {
  const resourceType = String(trigger?.resourceType || '')
  const resource = resourceType.replace(/^corteza::/, '')
  const eventType = String(trigger?.eventType || '')
  switch (eventType) {
    case 'onManual':
      return { key: 'manual' }
    case 'onInterval':
      return { key: 'interval' }
    case 'onTimestamp':
      return { key: 'timestamp' }
    case 'onAgentic':
      return { key: 'agent' }
    case 'onBeforeStep':
      return { key: 'chatbotBefore' }
    case 'onAfterStep':
      return { key: 'chatbotAfter' }
  }
  const lifecycle = LIFECYCLE.exec(eventType)
  if (lifecycle && resource === 'compose:record') {
    const [, when, verb] = lifecycle
    const { value, by } = moduleRef(trigger)
    return value
      ? { key: `record.${when}`, params: { verb, module: moduleLabel(value, modules, by) } }
      : { key: `anyRecord.${when}`, params: { verb } }
  }
  if (lifecycle && resource === 'system:user') {
    return { key: `user.${lifecycle[1]}`, params: { verb: lifecycle[2] } }
  }
  if (resourceType.startsWith(WEBHOOK)) return { key: 'webhook', params: { event: eventType } }
  return { key: 'other', params: { event: eventType } }
}

// What starts the automation: its one trigger, `several` with a count, or
// `none`.
export const startSummary = (taq, modules = []) => {
  const triggers = taqTriggers(taq)
  if (!triggers.length) return { key: 'none' }
  if (triggers.length > 1) return { key: 'several', params: { count: triggers.length } }
  return triggerSummary(triggers[0], modules)
}

// The excerpt a TAQ with no description gets, under `excerpt`: none when it
// has no trigger, manual when every trigger is a button or agent run,
// unattended otherwise.
export const excerptKey = taq => {
  const triggers = taqTriggers(taq)
  if (!triggers.length) return 'none'
  return triggers.every(t => t.eventType === 'onManual') ? 'manual' : 'unattended'
}

// The user the automation runs as, or '' when it runs as whoever starts it.
export const runAsID = taq => (hasID(taq?.runAs) ? String(taq.runAs) : '')

// What a card or row says about a TAQ.
export const automationFacts = (taq, modules = []) => ({
  name: taqName(taq),
  description: String(taq?.meta?.description || '').trim(),
  enabled: taq?.enabled !== false,
  start: startSummary(taq, modules),
  excerpt: excerptKey(taq),
  runAs: runAsID(taq),
  labels: taq?.labels || {},
})

// Rows in creation order by their `key` ID; IDs grow with creation.
const byCreation = (rows, key) =>
  [...rows].sort((a, b) => {
    const [x, y] = [String(a[key] || ''), String(b[key] || '')]
    return x.length - y.length || (x < y ? -1 : x > y ? 1 : 0)
  })

export const sortAutomations = taqs => byCreation(taqs, 'automationID')

// --- workflows ---------------------------------------------------------------

export const workflowName = wf => String(wf?.meta?.name || wf?.handle || '').trim()

export const isSubWorkflow = wf => !!wf?.meta?.subWorkflow

// The triggers of `wf` among a project's trigger rows, without deleted ones.
export const workflowTriggers = (wf, triggers = []) =>
  triggers.filter(t => t && !t.deletedAt && String(t.workflowID) === String(wf?.workflowID ?? ''))

// What starts the workflow: its one trigger, `several` with a count, being
// called by another workflow when it is a sub-workflow with no trigger, or
// `none`.
export const workflowStart = (wf, triggers = [], modules = []) => {
  if (!triggers.length) return { key: isSubWorkflow(wf) ? 'subWorkflow' : 'none' }
  if (triggers.length > 1) return { key: 'several', params: { count: triggers.length } }
  return triggerSummary(triggers[0], modules, workflowModuleRef)
}

// The excerpt a workflow with no description gets, under
// `workflows.excerpt`: as for a TAQ, with `subWorkflow` for a sub-workflow
// with no trigger.
export const workflowExcerptKey = (wf, triggers = []) => {
  if (!triggers.length) return isSubWorkflow(wf) ? 'subWorkflow' : 'none'
  return triggers.every(t => t.eventType === 'onManual') ? 'manual' : 'unattended'
}

// What a card or row says about a workflow, given the project's trigger rows.
export const workflowFacts = (wf, triggers = [], modules = []) => {
  const own = workflowTriggers(wf, triggers)
  return {
    name: workflowName(wf),
    description: String(wf?.meta?.description || '').trim(),
    enabled: !!wf?.enabled,
    subWorkflow: isSubWorkflow(wf),
    start: workflowStart(wf, own, modules),
    excerpt: workflowExcerptKey(wf, own),
    runAs: runAsID(wf),
    labels: wf?.labels || {},
  }
}

export const sortWorkflows = wfs => byCreation(wfs, 'workflowID')

// What New TAQ creates: a disabled, empty TAQ of the project named `name`,
// described by `description` and drawn with the preset `icon` and `color`
// when given, with a handle no TAQ of the project holds.
export const newTaqPayload = ({
  projectID,
  name,
  description = '',
  icon = '',
  color = '',
  taqs = [],
}) => ({
  projectID: String(projectID),
  handle: uniqueHandle(slugOf(name, 'taq'), taqs),
  enabled: false,
  meta: {
    short: name,
    description,
    ...(icon ? { icon: { type: 'name', value: icon } } : {}),
    ...(color ? { color } : {}),
  },
})

// What New workflow creates: a disabled, empty workflow of the project, the
// same way, owned by `ownedBy` and run as whoever starts it.
export const newWorkflowPayload = ({
  projectID,
  name,
  description = '',
  icon = '',
  color = '',
  ownedBy,
  workflows = [],
}) => ({
  projectID: String(projectID),
  handle: uniqueHandle(slugOf(name, 'workflow'), workflows),
  enabled: false,
  runAs: '0',
  ownedBy: String(ownedBy),
  meta: {
    name,
    description,
    ...(icon ? { icon } : {}),
    ...(color ? { color } : {}),
  },
})
