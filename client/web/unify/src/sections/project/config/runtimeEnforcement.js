// Govern › Runtime Enforcement: mapping between an API row and the blacklist
// the register edits. Labels resolve under `project.console.runtimeEnforcement`.
import { parseEntry } from './aiSystems'
import { textMatches } from './registerFilters'

export const STATUSES = ['active', 'draft', 'paused']
export const ACTIONS = ['block', 'rephrase']
export const MATCHINGS = ['stem', 'exact']

// The StatusPill tone of each state.
export const STATUS_TONE = { active: 'live', draft: 'draft', paused: 'governance' }

// The entry kinds a run is checked for: those that hold agentic conversations.
export const CHECKED_KINDS = ['agent', 'chatbot']

// How many terms a card shows before "+n more".
export const CARD_TERMS = 4

// How many terms a list row shows before "+n more".
export const LIST_TERMS = 3

const id = v => (v && v !== '0' ? String(v) : '')

export const blankEnforcement = () => ({
  id: '',
  title: '',
  status: 'draft',
  action: 'block',
  matching: 'stem',
  aiSystemID: '',
  riskScenarioID: '',
  resourceRef: '',
  ownerID: '',
  terms: [],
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
  action: raw.action || 'block',
  matching: raw.matching || 'stem',
  aiSystemID: id(raw.aiSystemID),
  riskScenarioID: id(raw.riskScenarioID),
  resourceRef: raw.resourceRef || '',
  ownerID: id(raw.ownerID),
  terms: Array.isArray(raw.meta?.terms) ? raw.meta.terms.map(String) : [],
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
  action: e.action,
  matching: e.matching,
  aiSystemID: e.aiSystemID || '0',
  riskScenarioID: e.riskScenarioID || '0',
  resourceRef: e.resourceRef,
  ownerID: e.ownerID || '0',
  terms: [...e.terms],
  message: e.message,
  revealTerm: e.revealTerm,
  source: e.source,
  fileName: e.source === 'file' ? e.fileName : '',
  notes: e.notes,
  icon: e.icon || '',
  color: e.color || '',
})

export const enforcementSnapshot = e => JSON.stringify(enforcementPayload(e))

// A copy to start from: a draft with the same blacklist that has never fired.
export const duplicateOf = (e, title) => ({
  ...blankEnforcement(),
  ...e,
  id: '',
  title,
  status: 'draft',
  fires: 0,
  terms: [...e.terms],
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

// The agents and chatbots among an AI system's entries, by their ref.
export const checkedEntries = system =>
  (system?.entries || [])
    .map(ref => ({ ref, entry: parseEntry(ref) }))
    .filter(({ entry }) => entry && CHECKED_KINDS.includes(entry.kind))
    .map(({ ref, entry }) => ({ ref, kind: entry.kind, id: entry.id }))

export const enforcementMatches = (e, { aiSystemID = '', status = '' } = {}, query = '') =>
  (!aiSystemID || e.aiSystemID === aiSystemID) &&
  (!status || e.status === status) &&
  textMatches(query, e.title, e.terms.join(' '))
