// A version's change log: where each recorded change belongs in the console,
// what it is called, and its before → after lines. Entries are the server's:
// resource ("corteza::system:project-policy/12"), action, description (the
// action log's own line), delta ([{ key, old: [..], new: [..] }]).

// The resource type of an entry, without the "corteza::" prefix and its IDs.
export const typeOf = resource =>
  String(resource || '')
    .replace(/^corteza::/, '')
    .split('/')[0]

// Section of each resource type, as [stage, section].
const AREA = {
  'system:project-policy': ['context', 'policies'],
  'system:project-sensitive-data': ['context', 'sensitiveData'],
  'system:project-fria-scenario': ['context', 'riskScenarios'],
  'system:project-risk-framework': ['context', 'riskScenarios'],
  'compose:module': ['build', 'dataLayer'],
  'compose:module-field': ['build', 'dataLayer'],
  'compose:page': ['build', 'pages'],
  'compose:page-layout': ['build', 'pages'],
  'compose:chart': ['build', 'pages'],
  'compose:namespace': ['build', ''],
  'system:agent': ['build', 'agents'],
  'system:knowledge-base': ['build', 'agents'],
  'system:chatbot': ['build', 'chatbots'],
  'automation:ng-automation': ['build', 'automations'],
  'automation:workflow': ['build', 'automations'],
  'automation:trigger': ['build', 'automations'],
  'system:role': ['build', 'roles'],
  'system:application': ['build', 'customApp'],
  'system:user': ['build', 'users'],
}

// The project's own actions, by the section they act in.
const PROJECT_AREA = {
  updateGates: ['setup', 'gates'],
  raiseGateRequest: ['setup', 'gates'],
  signGateRequest: ['setup', 'gates'],
  sendBackGateRequest: ['setup', 'gates'],
  addMember: ['setup', 'members'],
  removeMember: ['setup', 'members'],
  updateRole: ['setup', 'members'],
  resetRole: ['setup', 'members'],
  setConnections: ['setup', 'connections'],
  savePrivacyNotice: ['build', 'users'],
  publishPrivacyNotice: ['build', 'users'],
  recordPrivacyAcceptance: ['build', 'users'],
  createEndUser: ['build', 'users'],
  publish: ['publish', 'publish'],
  createRevision: ['publish', 'publish'],
}

export const isProjectAction = entry => typeOf(entry.resource) === 'system:project'

export const areaOf = entry =>
  isProjectAction(entry)
    ? PROJECT_AREA[entry.action] || ['setup', '']
    : AREA[typeOf(entry.resource)] || ['build', '']

export const areaKey = entry => areaOf(entry).filter(Boolean).join('.')

// The name the action log gave the resource: its description after the verb.
// Empty when that is only an ID or a handle the console made up.
export const nameOf = entry => {
  const rest = String(entry.description || '')
    .split(' ')
    .slice(1)
    .join(' ')
    .trim()
  return !rest || /^\d+$/.test(rest) || /^proj_\d+_/.test(rest) ? '' : rest
}

// One line per changed key: its name and the value before and after. A value
// too long to read in a line says only that it changed.
const LONG = 80

const show = v => {
  const list = [].concat(v ?? [])
  return list.length === 1 ? String(list[0] ?? '') : list.map(String).join(', ')
}

export const deltaLines = entry =>
  (entry.delta || [])
    .filter(d => !['updatedAt', 'updatedBy', 'createdAt', 'createdBy'].includes(d.key))
    .map(d => {
      const before = show(d.old)
      const after = show(d.new)
      return {
        key: d.key,
        long: before.length > LONG || after.length > LONG,
        before,
        after,
      }
    })

// Filters: by section and by who made the change.
export const passes = (entry, filter) =>
  (!filter.area || areaKey(entry) === filter.area) &&
  (!filter.actor || String(entry.actorID) === String(filter.actor))
