import { NoID } from '@planetcrust/human-js'

// Build › Automations: what an automation card states about a TAQ. Wording
// comes back as keys under `project.console.automations` with their params;
// the register translates them.

const hasID = id => !!id && String(id) !== NoID

export const taqName = taq => String(taq?.meta?.short || taq?.handle || '').trim()

// The triggers a TAQ holds, without deleted ones.
export const taqTriggers = taq => (taq?.triggers || []).filter(t => t && !t.deletedAt)

// The first value a trigger's constraint `name` holds, or ''.
export const constraintValue = (trigger, name) =>
  String(
    (trigger?.constraints || []).find(c => c?.name === name)?.values?.[0]?.['@value'] ?? '',
  ).trim()

// A module named by ID or handle: its name, else its handle, else the
// reference as given.
export const moduleLabel = (ref, modules = []) => {
  const m = modules.find(x => String(x.moduleID) === ref || (x.handle && x.handle === ref))
  return String(m?.name || m?.handle || ref)
}

const LIFECYCLE = /^(before|after)(Create|Update|Delete|Undelete|Suspend|Unsuspend)$/
const WEBHOOK = 'corteza::system:connection-webhook/'

// What starts the automation through one trigger: `{ key, params }`, the key
// under `triggers`.
export const triggerSummary = (trigger, modules = []) => {
  const resourceType = String(trigger?.resourceType || '')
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
  if (lifecycle && resourceType === 'compose:record') {
    const [, when, verb] = lifecycle
    const ref = constraintValue(trigger, 'module')
    return ref
      ? { key: `record.${when}`, params: { verb, module: moduleLabel(ref, modules) } }
      : { key: `anyRecord.${when}`, params: { verb } }
  }
  if (lifecycle && resourceType === 'system:user') {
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
})

// TAQs in creation order; IDs grow with creation.
export const sortAutomations = taqs =>
  [...taqs].sort((a, b) => {
    const [x, y] = [String(a.automationID || ''), String(b.automationID || '')]
    return x.length - y.length || (x < y ? -1 : x > y ? 1 : 0)
  })
