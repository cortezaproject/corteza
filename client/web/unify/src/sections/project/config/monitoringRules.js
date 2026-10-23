// Govern › Monitoring Rules: mapping between an API row and the rule the
// register edits, and the event catalogue a step picks from. Labels resolve
// under `project.console.monitoringRules`.
import { textMatches } from './registerFilters'
import { actionFromApi, actionPayload, duplicateAction } from './ruleActions'

export const STATUSES = ['active', 'draft', 'paused']
export const UNITS = ['minutes', 'hours', 'days', 'weeks']

// What each pattern takes: a period, a count, more than one step, an order.
export const PATTERNS = {
  single: { window: false, count: false, multi: false, ordered: false },
  'single-window': { window: true, count: false, multi: false, ordered: false },
  count: { window: true, count: true, multi: true, ordered: false },
  'any-seq': { window: true, count: false, multi: true, ordered: false },
  'strict-seq': { window: true, count: false, multi: true, ordered: true },
}
export const PATTERN_KEYS = Object.keys(PATTERNS)

// The patterns split by whether they run inside a time period.
export const PATTERN_GROUPS = [
  { key: 'instant', patterns: PATTERN_KEYS.filter(p => !PATTERNS[p].window) },
  { key: 'windowed', patterns: PATTERN_KEYS.filter(p => PATTERNS[p].window) },
]

// The StatusPill tone of each state.
export const STATUS_TONE = { active: 'live', draft: 'draft', paused: 'governance' }

export const RULE_RESOURCE = 'corteza::system:project-monitoring-rule'
export const ENFORCEMENT_RESOURCE = 'corteza::system:project-runtime-enforcement'
export const MODULE_RESOURCE = 'corteza::compose:module'
export const ENFORCEMENT_TRIGGER = 'system:project-runtime-enforcement.trigger'

// The injection key of the catalogue's event titles, by event key.
export const EVENT_TITLES = Symbol('monitoringEventTitles')

// The event a new rule starts on.
export const DEFAULT_EVENT = 'compose:record.update'

const id = v => (v && v !== '0' ? String(v) : '')

const blankStep = (event = DEFAULT_EVENT) => ({ event, target: '', scope: '' })

export const blankRule = () => ({
  id: '',
  name: '',
  status: 'draft',
  pattern: 'single-window',
  riskScenarioID: '',
  ownerID: '',
  windowN: 24,
  windowUnit: 'hours',
  count: 2,
  steps: [blankStep()],
  notes: '',
  actions: [],
  fires: 0,
  createdAt: '',
  updatedAt: '',
})

export const ruleFromApi = raw => {
  const m = raw.meta || {}
  return {
    id: String(raw.projectMonitoringRuleID),
    name: raw.name || '',
    status: raw.status || 'draft',
    pattern: PATTERNS[raw.pattern] ? raw.pattern : 'single',
    riskScenarioID: id(raw.riskScenarioID),
    ownerID: id(raw.ownerID),
    windowN: Number(m.windowN) || 0,
    windowUnit: m.windowUnit || 'hours',
    count: Number(m.count) || 0,
    steps: (Array.isArray(m.steps) ? m.steps : []).map(s => ({
      event: s.event || '',
      target: s.target || '',
      scope: s.scope || '',
    })),
    notes: m.notes || '',
    actions: (Array.isArray(m.actions) ? m.actions : []).map(actionFromApi),
    fires: Number(raw.fires) || 0,
    createdAt: raw.createdAt || '',
    updatedAt: raw.updatedAt || '',
  }
}

// The request body of a create or update: what the pattern does not use is
// left out, the way the server stores it. The firing count is the server's.
export const rulePayload = r => {
  const p = PATTERNS[r.pattern] || PATTERNS.single
  return {
    name: r.name.trim(),
    status: r.status,
    pattern: r.pattern,
    riskScenarioID: r.riskScenarioID || '0',
    ownerID: r.ownerID || '0',
    windowN: p.window ? Number(r.windowN) || 0 : 0,
    windowUnit: p.window ? r.windowUnit : '',
    count: p.count ? Number(r.count) || 0 : 0,
    steps: r.steps.map(s => ({ event: s.event, target: s.target, scope: s.scope.trim() })),
    notes: r.notes,
    actions: r.actions.map(actionPayload),
  }
}

export const ruleSnapshot = r => JSON.stringify(rulePayload(r))

// A copy to start from: a draft with the same pattern that has never fired.
export const duplicateOf = (r, name) => ({
  ...blankRule(),
  ...r,
  id: '',
  name,
  status: 'draft',
  fires: 0,
  steps: r.steps.map(s => ({ ...s })),
  actions: r.actions.map(a => duplicateAction(a)),
  createdAt: '',
  updatedAt: '',
})

// The steps a pattern keeps when it is chosen: one for a single event, at
// least two for a sequence.
export const stepsForPattern = (steps, pattern) => {
  const p = PATTERNS[pattern] || PATTERNS.single
  if (!p.multi) return steps.slice(0, 1).length ? steps.slice(0, 1) : [blankStep()]
  if (pattern === 'count') return steps.length ? steps : [blankStep()]
  const out = steps.slice()
  while (out.length < 2) out.push(blankStep(out[0]?.event))
  return out
}

export const addStep = steps => [...steps, blankStep(steps[steps.length - 1]?.event)]

export const moveStep = (steps, i, by) => {
  const j = i + by
  if (j < 0 || j >= steps.length) return steps
  const out = steps.slice()
  ;[out[i], out[j]] = [out[j], out[i]]
  return out
}

// The kind a step's target may be: the module of a record event, the
// enforcement of an enforcement event; '' when the event takes none here.
export const targetKind = event => {
  if (String(event).startsWith('compose:record.')) return MODULE_RESOURCE
  if (String(event).startsWith('system:project-runtime-enforcement.')) return ENFORCEMENT_RESOURCE
  return ''
}

// A new event keeps the target only when it takes the same kind.
export const pickEvent = (step, event) => ({
  ...step,
  event,
  target: targetKind(event) && step.target.startsWith(`${targetKind(event)}/`) ? step.target : '',
})

export const targetID = target => String(target || '').split('/')[1] || ''

// "searchSensitive" → "Search sensitive", "project-runtime-enforcement" →
// "Project runtime enforcement".
const words = s => {
  const w = String(s || '')
    .replace(/([a-z])([A-Z])/g, '$1 $2')
    .replace(/[-_]+/g, ' ')
    .toLowerCase()
    .trim()
  return w.charAt(0).toUpperCase() + w.slice(1)
}

// The resource an event is about, "compose:record" of "compose:record.update".
export const eventResource = event => String(event || '').replace(/\.[^.]*$/, '')

// "Update · Record" for "compose:record.update": the name of an event the
// catalogue does not title.
const spelledLabel = event => {
  const e = String(event || '')
  const action = e.slice(e.lastIndexOf('.') + 1)
  const resource = eventResource(e).split(':')[1] || eventResource(e)
  return `${words(action)} · ${words(resource)}`
}

// The title of each event of the catalogue, by its key.
export const eventTitles = catalogue =>
  new Map((catalogue || []).map(e => [e.event, e.title || spelledLabel(e.event)]))

// What an event is called: its catalogue title, else a name spelled from it.
export const eventLabel = (event, titles = null) => titles?.get(event) || spelledLabel(event)

// The categories of the catalogue, as listed: a title more than one component
// uses carries the component, "Compose — Attachment Actions".
const categoryLabel = catalogue => {
  const components = new Map()
  for (const e of catalogue || []) {
    if (!components.has(e.category)) components.set(e.category, new Set())
    components.get(e.category).add(e.component)
  }
  return e =>
    components.get(e.category)?.size > 1 ? `${words(e.component)} — ${e.category}` : e.category
}

// A log message as read, each {{placeholder}} marked as a word filled in
// when logged: "updated {{record}}" → "updated ‹record›".
export const logLine = log =>
  String(log || '')
    .replace(/\{\{\s*([^}]+?)\s*\}\}/g, (_, k) => `‹${words(k).toLowerCase()}›`)
    .trim()

const COMPONENT_ICON = {
  compose: 'pi pi-database',
  system: 'pi pi-cog',
  automation: 'pi pi-bolt',
  federation: 'pi pi-share-alt',
}

// By resource name, whichever component logs it; the console's section icon
// where a section holds that resource.
const RESOURCE_ICON = {
  access_control: 'pi-lock',
  agent: 'pi-sparkles',
  'ai-conversation': 'pi-sparkles',
  'apigw-route': 'pi-directions',
  filter: 'pi-directions',
  application: 'pi-window-maximize',
  attachment: 'pi-paperclip',
  'auth-client': 'pi-briefcase',
  chart: 'pi-chart-bar',
  chatbot: 'pi-comments',
  'chatbot-session': 'pi-comments',
  'configured-connection': 'pi-link',
  'dal-sensitivity-level': 'pi-eye-slash',
  'project-sensitive-data': 'pi-eye-slash',
  'data-privacy-request': 'pi-user-minus',
  'knowledge-base': 'pi-book',
  'project-knowledge-register': 'pi-book',
  module: 'pi-table',
  record: 'pi-database',
  namespace: 'pi-box',
  'ng-automation': 'pi-bolt',
  trigger: 'pi-bolt',
  session: 'pi-play',
  workflow: 'pi-sitemap',
  notification: 'pi-bell',
  page: 'pi-th-large',
  'page-layout': 'pi-th-large',
  project: 'pi-folder',
  'project-ai-system': 'pi-microchip',
  'project-dpia': 'pi-clipboard',
  'project-fria-scenario': 'pi-exclamation-triangle',
  'project-risk-framework': 'pi-list-check',
  'project-policy': 'pi-file',
  'project-request': 'pi-inbox',
  'project-runtime-enforcement': 'pi-ban',
  queue: 'pi-server',
  reminder: 'pi-clock',
  report: 'pi-chart-line',
  'resource-translation': 'pi-language',
  role: 'pi-id-card',
  template: 'pi-file-edit',
  user: 'pi-user',
  'user-group': 'pi-users',
}

// The icon of a resource, "compose:record"; else its component's.
export const resourceIcon = resource => {
  const [component, name] = String(resource || '').split(':')
  const icon = RESOURCE_ICON[name]
  return icon ? `pi ${icon}` : COMPONENT_ICON[component] || 'pi pi-list'
}

// The kinds of action an event is, in the order they are offered.
export const ACTION_KINDS = ['create', 'update', 'delete', 'restore', 'read', 'other']

// What kind of action "lookup", "searchSensitive" or "memberAdd" is.
export const actionKind = action => {
  const a = String(action || '')
  if (['create', 'update', 'delete'].includes(a)) return a
  if (a === 'undelete') return 'restore'
  if (/^(lookup|search|get|find|list|describe)/.test(a)) return 'read'
  return 'other'
}

// Whether an event matches a search: its title, key, log message or category.
export const eventMatches = (item, query) =>
  textMatches(query, item.label, item.value, item.log, item.category)

// The catalogue by category, categories and events in name order; a category
// carries its resource's icon. Each event carries its title, log message,
// severity, kind of action and category; its key is the value.
export const eventGroups = catalogue => {
  const label = categoryLabel(catalogue)
  const byCategory = new Map()
  for (const e of catalogue || []) {
    const key = e.category
      ? label(e)
      : `${words(String(e.resource).split(':')[1] || e.resource)} actions`
    if (!byCategory.has(key)) byCategory.set(key, { resource: e.resource, events: [] })
    byCategory.get(key).events.push(e)
  }
  return [...byCategory.entries()]
    .map(([key, { resource, events }]) => ({
      key,
      label: key,
      icon: resourceIcon(resource),
      items: events
        .map(e => ({
          value: e.event,
          label: e.title || spelledLabel(e.event),
          log: e.log || '',
          severity: e.severity || '',
          kind: actionKind(e.action || e.event.slice(e.event.lastIndexOf('.') + 1)),
          category: key,
        }))
        .sort((a, b) => a.label.localeCompare(b.label)),
    }))
    .sort((a, b) => a.label.localeCompare(b.label))
}

// The steps of a rule, numbered from 1, whose target names something the
// version no longer holds; held is the set of IDs it holds, null while unknown.
export const goneSteps = (rule, held) =>
  held
    ? rule.steps.flatMap((s, i) => (s.target && !held.has(targetID(s.target)) ? [i + 1] : []))
    : []

// Whether a rule watches: active, with every step naming what the version
// holds.
export const ruleLive = (rule, held) => rule.status === 'active' && !goneSteps(rule, held).length

// The live rules of a version watching an enforcement: a step on its trigger
// that names it or no enforcement at all.
export const rulesWatching = (rules, enforcementID, held = null) =>
  (rules || []).filter(
    r =>
      ruleLive(r, held) &&
      r.steps.some(
        s =>
          s.event === ENFORCEMENT_TRIGGER &&
          (!s.target || s.target === `${ENFORCEMENT_RESOURCE}/${enforcementID}`),
      ),
  )

export const ruleMatches = (
  r,
  { riskScenarioID = '', pattern = '', aiSystemID = '' } = {},
  query = '',
  scenarioSystem = () => '',
  text = '',
) =>
  (!riskScenarioID || r.riskScenarioID === riskScenarioID) &&
  (!pattern || r.pattern === pattern) &&
  (!aiSystemID || scenarioSystem(r.riskScenarioID) === aiSystemID) &&
  textMatches(query, r.name, text)

// The windows the Evidence modal widens to, in minutes either side of a firing.
export const EVIDENCE_WINDOWS = [1, 2, 5, 10, 30]

// One firing of a rule as its history lists it.
export const firingFromApi = raw => ({
  id: String(raw.firingID),
  firedAt: raw.firedAt || '',
  events: Number(raw.events) || 0,
})

// One logged event as the Evidence modal shows it: when, relative to the
// firing in seconds, and what was logged.
export const evidenceEvent = (raw, firedAt) => ({
  actionID: String(raw.actionID || ''),
  step: Number.isInteger(raw.step) ? raw.step : -1,
  at: raw.at || '',
  offset: Math.round((Date.parse(raw.at) - Date.parse(firedAt)) / 1000) || 0,
  event: raw.event || '',
  resource: raw.resource || '',
  description: raw.description || '',
  severity: raw.severity || '',
  actorID: id(raw.actorID),
  traceID: raw.traceID || '',
  matched: !!raw.matched,
})

// A firing's evidence: its matched events grouped by the step each filled, in
// the rule's step order, an event under no step of the rule last; and what the
// project logged around it, oldest first.
export const evidenceFromApi = (raw, rule) => {
  const firing = raw.firing || {}
  const firedAt = firing.firedAt || ''
  const matches = ((firing.meta || {}).matches || []).map(m => evidenceEvent(m, firedAt))
  const steps = rule?.steps || []

  const groups = steps
    .map((s, i) => ({
      step: i,
      event: s.event,
      scope: s.scope,
      rows: matches.filter(m => m.step === i),
    }))
    .filter(g => g.rows.length)
  const loose = matches.filter(m => m.step < 0 || m.step >= steps.length)
  if (loose.length) groups.push({ step: -1, event: loose[0].event, scope: '', rows: loose })

  return {
    firedAt,
    events: Number(firing.events) || matches.length,
    groups,
    matched: matches.length,
    around: (raw.around || []).map(e => evidenceEvent(e, firedAt)),
    minutes: Number(raw.minutes) || 0,
    truncated: !!raw.truncated,
    actors: raw.actors || {},
  }
}

// How far an event sat from the firing, as the modal words it: a key under
// `evidence.offset` and its count.
export const offsetWords = seconds => {
  const s = Math.abs(seconds)
  if (!s) return { key: 'atTrigger', count: 0 }
  const side = seconds < 0 ? 'before' : 'after'
  return s < 60
    ? { key: `${side}Seconds`, count: s }
    : { key: `${side}Minutes`, count: Math.round(s / 60) }
}
