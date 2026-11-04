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
  'system:project-knowledge-register': ['govern', 'knowledgeBases'],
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
  editGateRequest: ['setup', 'gates'],
  signGateRequest: ['setup', 'gates'],
  sendBackGateRequest: ['setup', 'gates'],
  addMember: ['setup', 'members'],
  removeMember: ['setup', 'members'],
  updateRole: ['setup', 'members'],
  resetRole: ['setup', 'members'],
  setConnections: ['setup', 'connections'],
  savePrivacyNotice: ['context', 'privacyNotice'],
  publishPrivacyNotice: ['context', 'privacyNotice'],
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

// The name the action log gave the resource: its description after the verb,
// and after the "failed: " a failed action's description starts with. Empty
// when that is only an ID or a handle the console made up, and for an entry
// that names no single resource, such as a workflow run.
export const nameOf = entry => {
  if (!String(entry.resource || '').includes('/')) return ''
  const rest = String(entry.description || '')
    .replace(/^failed: /, '')
    .split(' ')
    .slice(1)
    .join(' ')
    .trim()
  return !rest || /^\d+$/.test(rest) || /^proj_\d+_/.test(rest) ? '' : rest
}

// One line per changed key: its name and the value before and after. A value
// too long to read in a line says only that it changed. Bookkeeping, IDs and
// keys whose value did not change are left out. A module's fields are named
// ("phone" › label), and a field that came or went is one line for the whole
// field (`field: 'added' | 'removed'`).
const LONG = 80

const BOOKKEEPING = ['updatedAt', 'updatedBy', 'createdAt', 'createdBy', 'deletedAt', 'deletedBy']

const show = v => {
  const list = [].concat(v ?? [])
  return list.length === 1 ? String(list[0] ?? '') : list.map(String).join(', ')
}

const isBookkeeping = key => {
  const last = key.split('.').pop()
  return BOOKKEEPING.includes(last) || /ID$/.test(last) || /IDs$/.test(last)
}

// A module field's key split into the field and the rest. Fields are keyed
// by name; entries logged before that keyed them by position, named through
// their own "name" key where it changed.
const FIELD = /^fields\.([^.]+)\.(.+)$/

const positionNames = delta => {
  const out = {}
  for (const d of delta) {
    const m = /^fields\.(\d+)\.name$/.exec(d.key)
    if (m) out[m[1]] = show(d.new) || show(d.old)
  }
  return out
}

// Keys the console words itself rather than listing: who a membership change
// was about, and which project roles or which end-user role.
export const MEMBER_KEYS = ['member', 'role', 'roleName']

export const deltaLines = entry => {
  const delta = entry.delta || []
  const byPosition = positionNames(delta)
  const lines = delta
    .filter(d => !isBookkeeping(d.key) && !MEMBER_KEYS.includes(d.key))
    .map(d => ({ key: d.key, before: show(d.old), after: show(d.new) }))
    .filter(d => d.before !== d.after)

  const out = []
  const fields = {}
  for (const l of lines) {
    const m = FIELD.exec(l.key)
    if (!m || (/^\d+$/.test(m[1]) && !byPosition[m[1]])) {
      out.push(l)
      continue
    }
    const name = byPosition[m[1]] || m[1]
    if (!fields[name]) out.push((fields[name] = { field: name, lines: [] }))
    fields[name].lines.push({ ...l, key: `"${name}" › ${m[2]}` })
  }

  return out
    .flatMap(l => {
      if (!l.field) return [l]
      if (l.lines.every(x => !x.before)) return [{ key: l.field, field: 'added' }]
      if (l.lines.every(x => !x.after)) return [{ key: l.field, field: 'removed' }]
      return l.lines
    })
    .map(d => ({
      ...d,
      long: (d.before || '').length > LONG || (d.after || '').length > LONG,
    }))
}

// Who a membership entry was about and the roles given or taken, when the
// log recorded them.
export const memberOf = entry => {
  const delta = entry.delta || []
  const member = delta.find(d => d.key === 'member')
  const role = delta.find(d => d.key === 'role')
  const roleName = delta.find(d => d.key === 'roleName')
  if (!member) return null
  return {
    userID: show(member.new),
    roles: [].concat(role?.new ?? role?.old ?? []).map(String),
    roleName: show(roleName?.new),
  }
}

// Filters: by section and by who made the change.
export const passes = (entry, filter) =>
  (!filter.area || areaKey(entry) === filter.area) &&
  (!filter.actor || String(entry.actorID) === String(filter.actor))
