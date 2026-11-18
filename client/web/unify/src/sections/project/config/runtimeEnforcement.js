// Govern › Runtime Enforcement: mapping between an API row and the check the
// register edits. Labels resolve under `project.console.runtimeEnforcement`.
import { parseEntry } from './aiSystems'
import { textMatches } from './registerFilters'

export const STATUSES = ['active', 'draft', 'paused']
export const STAGES = ['input', 'toolCall', 'toolResult', 'output']
export const KINDS = ['terms', 'regex', 'pii', 'classifier']
export const ACTIONS = ['block', 'rephrase', 'redact', 'flag']
export const MATCHINGS = ['stem', 'exact']

// The built-in personal-data detectors of kind pii.
export const DETECTORS = ['email', 'phone', 'iban', 'card']

// The Llama Guard categories a classifier check can count, by the names the
// server reports them under.
export const GUARD_CATEGORIES = [
  'violent_crimes',
  'non_violent_crimes',
  'sex_related_crimes',
  'child_sexual_exploitation',
  'defamation',
  'specialized_advice',
  'privacy',
  'intellectual_property',
  'indiscriminate_weapons',
  'hate',
  'suicide_self_harm',
  'sexual_content',
  'elections',
  'code_interpreter_abuse',
]

// The StatusPill tone of each state.
export const STATUS_TONE = { active: 'live', draft: 'draft', paused: 'governance' }

// The entry kinds a run is checked for: those that hold agentic conversations.
export const CHECKED_KINDS = ['agent', 'chatbot']

// How many terms a card shows before "+n more".
export const CARD_TERMS = 4

// How many terms a list row shows before "+n more".
export const LIST_TERMS = 3

const id = v => (v && v !== '0' ? String(v) : '')
const strings = v => (Array.isArray(v) ? v.map(String) : [])

// The actions a stage and kind allow, as the server holds them: only a reply
// can be rephrased, and a tool call or a classifier's verdict has nothing to
// redact.
export const actionsFor = (stage, kind) =>
  ACTIONS.filter(a => {
    if (a === 'rephrase') return stage === 'output'
    if (a === 'redact') return stage !== 'toolCall' && kind !== 'classifier'
    return true
  })

// Whether an action shows the user a notice in place of what was checked.
export const noticeAction = action => action === 'block' || action === 'rephrase'

// What a check looks for, as plain entries: the terms, the patterns, the
// detectors, or the classifier's categories.
export const checksOf = e => {
  switch (e.kind) {
    case 'regex':
      return e.patterns
    case 'pii':
      return e.detectors
    case 'classifier':
      return e.classifierCategories
  }
  return e.terms
}

// Whether the check has what its kind needs before it can fire. A classifier
// with no categories counts any unsafe verdict, so it needs only its provider.
export const hasChecks = e =>
  e.kind === 'classifier' ? !!e.classifierProviderID : checksOf(e).length > 0

export const blankEnforcement = () => ({
  id: '',
  title: '',
  status: 'draft',
  stage: 'output',
  kind: 'terms',
  action: 'block',
  matching: 'stem',
  aiSystemID: '',
  riskScenarioID: '',
  resourceRef: '',
  ownerID: '',
  terms: [],
  patterns: [],
  detectors: [],
  classifierProviderID: '',
  classifierCategories: [],
  message: '',
  revealTerm: false,
  source: 'text',
  fileName: '',
  notes: '',
  fires: 0,
  createdAt: '',
  updatedAt: '',
})

export const enforcementFromApi = raw => ({
  id: String(raw.projectRuntimeEnforcementID),
  title: raw.title || '',
  status: raw.status || 'draft',
  stage: raw.stage || 'output',
  kind: raw.kind || 'terms',
  action: raw.action || 'block',
  matching: raw.matching || 'stem',
  aiSystemID: id(raw.aiSystemID),
  riskScenarioID: id(raw.riskScenarioID),
  resourceRef: raw.resourceRef || '',
  ownerID: id(raw.ownerID),
  terms: strings(raw.meta?.terms),
  patterns: strings(raw.meta?.patterns),
  detectors: strings(raw.meta?.detectors),
  classifierProviderID: id(raw.meta?.classifierProviderID),
  classifierCategories: strings(raw.meta?.classifierCategories),
  message: raw.meta?.message || '',
  revealTerm: !!raw.meta?.revealTerm,
  source: raw.meta?.source === 'file' ? 'file' : 'text',
  fileName: raw.meta?.fileName || '',
  notes: raw.meta?.notes || '',
  icon: raw.meta?.icon || '',
  color: raw.meta?.color || '',
  fires: Number(raw.fires) || 0,
  createdAt: raw.createdAt || '',
  updatedAt: raw.updatedAt || '',
})

// The request body of a create or update. The hit count is the server's.
export const enforcementPayload = e => ({
  title: e.title.trim(),
  status: e.status,
  stage: e.stage,
  kind: e.kind,
  action: e.action,
  matching: e.matching,
  aiSystemID: e.aiSystemID || '0',
  riskScenarioID: e.riskScenarioID || '0',
  resourceRef: e.resourceRef,
  ownerID: e.ownerID || '0',
  terms: [...e.terms],
  patterns: [...e.patterns],
  detectors: [...e.detectors],
  classifierProviderID: e.classifierProviderID || '0',
  classifierCategories: [...e.classifierCategories],
  message: e.message,
  revealTerm: e.revealTerm,
  source: e.source,
  fileName: e.source === 'file' ? e.fileName : '',
  notes: e.notes,
  icon: e.icon || '',
  color: e.color || '',
})

export const enforcementSnapshot = e => JSON.stringify(enforcementPayload(e))

// A copy to start from: a draft with the same checks that has never fired.
export const duplicateOf = (e, title) => ({
  ...blankEnforcement(),
  ...e,
  id: '',
  title,
  status: 'draft',
  fires: 0,
  terms: [...e.terms],
  patterns: [...(e.patterns || [])],
  detectors: [...(e.detectors || [])],
  classifierCategories: [...(e.classifierCategories || [])],
  createdAt: '',
  updatedAt: '',
})

// Terms as typed or read from a list: one per line, comma or semicolon,
// trimmed, without blanks or a repeat in another case. The server keeps the
// same set.
export const parseTerms = text => {
  const seen = new Set()
  const out = []
  for (const raw of String(text || '').split(/[\n,;]+/)) {
    const t = raw.trim()
    const k = t.toLowerCase()
    if (t && !seen.has(k)) {
      seen.add(k)
      out.push(t)
    }
  }
  return out
}

// Patterns as typed: one per line, trimmed, without blanks or an exact
// repeat. A comma or semicolon belongs to the expression.
export const parsePatterns = text => [
  ...new Set(
    String(text || '')
      .split('\n')
      .map(p => p.trim())
      .filter(Boolean),
  ),
]

// A pattern compiled the way the browser can, to try it on a sample: a
// leading (?i) becomes the i flag. Null when the browser cannot read it; the
// server checks it as RE2 on save.
export const patternRegExp = pattern => {
  const insensitive = pattern.startsWith('(?i)')
  try {
    return new RegExp(insensitive ? pattern.slice(4) : pattern, insensitive ? 'gi' : 'g')
  } catch {
    return null
  }
}

// What each pattern finds in a sample: its matches, or invalid.
export const tryPatterns = (patterns, sample) =>
  patterns.map(pattern => {
    const re = patternRegExp(pattern)
    if (!re) return { pattern, invalid: true, matches: [] }
    const matches = sample ? [...sample.matchAll(re)].map(m => m[0]).filter(Boolean) : []
    return { pattern, invalid: false, matches }
  })

// Whether an LLM provider is set up as a Llama Guard a classifier can ask.
export const isClassifierProvider = p => p?.config?.guard?.provider === 'llama-guard'

// The agents and chatbots among an AI system's entries, by their ref.
export const checkedEntries = system =>
  (system?.entries || [])
    .map(ref => ({ ref, entry: parseEntry(ref) }))
    .filter(({ entry }) => entry && CHECKED_KINDS.includes(entry.kind))
    .map(({ ref, entry }) => ({ ref, kind: entry.kind, id: entry.id }))

export const enforcementMatches = (e, { aiSystemID = '', status = '' } = {}, query = '') =>
  (!aiSystemID || e.aiSystemID === aiSystemID) &&
  (!status || e.status === status) &&
  textMatches(query, e.title, checksOf(e).join(' '))
