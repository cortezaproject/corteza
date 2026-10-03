// Policies: vocabulary and the mapping between an API row and the flat
// record the register edits. Keys are persisted; labels resolve under
// `project.console.policies`.

export const POLICY_CATEGORIES = [
  'use-conduct',
  'data',
  'oversight',
  'assessments',
  'security',
  'procurement',
]

export const POLICY_STATUSES = ['draft', 'active', 'archived']

export const POLICY_KINDS = ['text', 'pdf']

// Icon of each policy format, for its tile, its pill and the format filter.
export const POLICY_KIND_ICON = { text: 'pi pi-file', pdf: 'pi pi-file-pdf' }

export const policyKindIcon = kind => POLICY_KIND_ICON[kind] || POLICY_KIND_ICON.text

const id = v => (v && v !== '0' ? String(v) : '')

export const blankPolicy = (appVersion = '') => ({
  id: null,
  title: '',
  category: POLICY_CATEGORIES[0],
  status: 'draft',
  kind: 'text',
  version: '',
  body: '',
  appVersion,
  ownerID: '',
  clauses: [],
  history: [],
  fileName: '',
  fileSize: '',
  createdAt: null,
  updatedAt: null,
  createdBy: '',
  updatedBy: '',
})

export const policyFromApi = raw => {
  const m = raw.meta || {}
  return {
    id: String(raw.projectPolicyID),
    title: raw.title || '',
    category: raw.category || POLICY_CATEGORIES[0],
    status: raw.status || 'draft',
    kind: raw.kind || 'text',
    version: raw.version || '',
    body: raw.body || '',
    appVersion: m.appVersion || '',
    ownerID: id(raw.ownerID),
    clauses: m.clauses || [],
    history: (m.history || []).map(h => ({
      version: h.version || '',
      appVersion: h.appVersion || '',
      at: h.at || null,
      by: id(h.by),
      note: h.note || '',
    })),
    fileName: m.fileName || '',
    fileSize: m.fileSize || '',
    createdAt: raw.createdAt || null,
    updatedAt: raw.updatedAt || null,
    createdBy: id(raw.createdBy),
    updatedBy: id(raw.updatedBy) || id(raw.createdBy),
  }
}

// The version filter's options: every project version some policy applies
// to, in version order, each with its state in `versions` ('' when the chain
// does not hold it).
export const policyVersionOptions = (policies, versions = []) => {
  const number = label => parseInt(String(label).replace(/^v/i, ''), 10) || 0
  return [...new Set(policies.map(p => p.appVersion).filter(Boolean))]
    .sort((a, b) => number(a) - number(b) || a.localeCompare(b))
    .map(label => ({ label, state: versions.find(v => v.label === label)?.state || '' }))
}

// Whether a policy passes the register's version and format filters and its
// search.
export const policyMatches = (p, { version = '', kind = '' } = {}, query = '') => {
  if (version && p.appVersion !== version) return false
  if (kind && p.kind !== kind) return false
  const q = query.trim().toLowerCase()
  return !q || `${p.title} ${p.body} ${p.fileName}`.toLowerCase().includes(q)
}

// The numbered clause headings of a body: lines like "1. Scope" or "2) Use".
export const clausesOf = body =>
  String(body || '')
    .split('\n')
    .map(line => line.match(/^\s*\d+[.)]\s+(.+?)\s*$/))
    .filter(Boolean)
    .map(m => m[1])

// "0.1" → "0.2"; a policy with no history starts at 0.1.
export const bumpVersion = v => {
  if (!v) return '0.1'
  const [major, minor] = String(v).split('.')
  return `${major || '0'}.${(parseInt(minor || '0', 10) || 0) + 1}`
}

// The fields a person edits on a policy: what an autosave compares.
export const POLICY_CONTENT = ['title', 'category', 'status', 'appVersion', 'ownerID', 'body']

// What an autosave compares, or null while the policy has no title.
export const policySnapshot = p =>
  p?.title?.trim() ? JSON.stringify(POLICY_CONTENT.map(k => p[k] || '')) : null

// The record an autosave writes: the content with the clause list read off
// the body, the version and history as they stand.
export const policyContent = draft => ({ ...draft, clauses: clausesOf(draft.body) })

// The record a saved version writes: the content, the next version and a
// history entry for it on top.
export const policyVersion = (draft, { by, at, note }) => {
  const history = draft.history || []
  const version = bumpVersion(history[0]?.version)
  return {
    ...policyContent(draft),
    version,
    history: [{ version, appVersion: draft.appVersion, at, by, note }, ...history],
  }
}

export const policyPayload = p => ({
  title: p.title,
  category: p.category,
  status: p.status,
  kind: p.kind,
  version: p.version,
  body: p.body,
  appVersion: p.appVersion,
  ownerID: p.ownerID || '0',
  clauses: p.clauses,
  history: p.history.map(h => ({ ...h, by: h.by || '0' })),
  fileName: p.fileName,
  fileSize: p.fileSize,
  ...(p.updatedAt ? { updatedAt: p.updatedAt } : {}),
})

// `text` on one line, cut at the last whole word within `max` characters
// with an ellipsis; a first word longer than `max` is cut where it reaches it.
export const wordExcerpt = (text, max) => {
  const flat = String(text || '')
    .replace(/\s+/g, ' ')
    .trim()
  if (flat.length <= max) return flat
  const cut = flat.slice(0, max + 1)
  const end = cut.lastIndexOf(' ')
  return `${(end > 0 ? cut.slice(0, end) : flat.slice(0, max)).replace(/[\s,;:.]+$/, '')}…`
}
