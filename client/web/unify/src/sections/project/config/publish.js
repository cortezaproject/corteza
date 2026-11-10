import { typeOf } from './changelog'

// Publishing a draft: what its deployment plan changes, grouped the way the
// console is, what happens to the live data, and the mappings publish is sent.
// The plan is the server's: changes (op, kind, name, module, detail, risk,
// records) and the suggested per-module field mappings.

// Where a changed resource lives in the console, as [stage, section].
const AREA = {
  module: ['build', 'dataLayer'],
  field: ['build', 'dataLayer'],
  page: ['build', 'pages'],
  'page-layout': ['build', 'pages'],
  chart: ['build', 'pages'],
  automation: ['build', 'automations'],
  workflow: ['build', 'automations'],
  agent: ['build', 'agents'],
  'knowledge-base': ['build', 'agents'],
  chatbot: ['build', 'chatbots'],
  app: ['build', 'customApp'],
  role: ['build', 'roles'],
  connection: ['build', 'connections'],
}

export const areaOf = kind => AREA[kind] || ['build', '']

// The plan's changes grouped by section, in the order they first appear.
export const groupChanges = changes => {
  const groups = []
  for (const c of changes || []) {
    const [stage, section] = areaOf(c.kind)
    const key = `${stage}.${section}`
    let g = groups.find(x => x.key === key)
    if (!g) groups.push((g = { key, stage, section, changes: [] }))
    g.changes.push(c)
  }
  return groups
}

export const needsCare = changes => (changes || []).filter(c => c.risk === 'dangerous')

// Data whose destination is gone: a removed field or module with records
// behind it. A retyped field is converted on its own and only reported.
export const lostData = changes =>
  (changes || []).filter(c => c.op === 'removed' && ['field', 'module'].includes(c.kind))

// New fields of a module that removed data could be carried into.
export const newFieldsOf = (plan, module) =>
  (plan?.changes || [])
    .filter(c => c.op === 'added' && c.kind === 'field' && c.module === module)
    .map(c => c.name)

// What happens to data on its own: copied as is, converted to a new type,
// or a new field starting empty.
export const automaticDecisions = plan =>
  (plan?.suggestedMappings || []).flatMap(m =>
    (m.fields || []).map(f => ({
      module: m.module,
      field: f.targetField,
      op: f.op,
      source: f.sourceField || '',
    })),
  )

// A decision key for a removed field or module.
export const decisionKey = c => (c.kind === 'field' ? `${c.module}.${c.name}` : c.module || c.name)

// Whether every removed field or module has been decided: carried into a new
// field, or let go. Removed modules can only be let go.
export const allDecided = (plan, decisions) =>
  lostData(plan?.changes).every(c => {
    const d = decisions?.[decisionKey(c)]
    return d === 'drop' || (c.kind === 'field' && !!d)
  })

// The mappings to publish with: the suggested ones, with every removed field
// carried into the new field it was decided to go to.
export const mappingsFor = (plan, decisions) =>
  (plan?.suggestedMappings || []).map(m => {
    const carried = lostData(plan.changes)
      .filter(c => c.kind === 'field' && c.module === m.module)
      .map(c => ({ from: c.name, to: decisions?.[decisionKey(c)] }))
      .filter(x => x.to && x.to !== 'drop')
    return {
      module: m.module,
      fields: (m.fields || []).map(f => {
        const into = carried.find(x => x.to === f.targetField)
        return into ? { sourceField: into.from, targetField: f.targetField, op: 'copy' } : { ...f }
      }),
    }
  })

// Change log entries the plan does not compare — everything but the data
// structure, the sign-off traffic and the draft's own start.
const PLAN_TYPES = ['compose:module', 'compose:module-field']
const NOT_CONFIG = [
  'raiseGateRequest',
  'editGateRequest',
  'signGateRequest',
  'sendBackGateRequest',
  'createRevision',
]

export const otherConfigChanges = entries =>
  (entries || []).filter(
    e => !PLAN_TYPES.includes(typeOf(e.resource)) && !NOT_CONFIG.includes(e.action),
  )

// What a draft changes against the live version: the plan's changes and the
// configuration changes the change log holds beyond them, `atLeast` when the
// log was read from a full page. A first version has nothing to compare.
export const changeSummary = (plan, log, { first = false, page = Infinity } = {}) => ({
  first,
  count: first ? 0 : (plan?.changes || []).length + otherConfigChanges(log).length,
  atLeast: !first && (log || []).length >= page,
})

// What going live waits on, first first: the right to publish, the data
// decisions of step 2, then the gates still to sign (`count`; 0 when the
// viewer cannot see them). Empty `reason` when nothing is in the way.
export const waitingOn = ({ canPublish, decided, ready, gates, gatesHidden }) => {
  if (!canPublish) return { reason: 'noRight', count: 0 }
  if (!decided) return { reason: 'data', count: 0 }
  if (ready) return { reason: '', count: 0 }
  if (gatesHidden) return { reason: 'approval', count: 0 }
  return { reason: 'gates', count: (gates || []).filter(g => g.state !== 'signed').length }
}
