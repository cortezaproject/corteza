// Govern › DPIA: mapping between an API row and the processing operation the
// register edits. Labels resolve under `project.console.dpia`.
import { parseEntry } from './aiSystems'

// The lawful bases of Art. 6(1), by their letter; '' is not yet recorded.
export const BASES = ['a', 'b', 'c', 'd', 'e', 'f']

// The StatusPill tone of each classification result; '' is not yet
// classified.
export const RESULT_TONE = {
  'out-of-scope': 'neutral',
  exempt: 'governance',
  required: 'high',
  recommended: 'limited',
  'not-required': 'live',
  '': 'neutral',
}

const strings = v => (Array.isArray(v) ? v.map(String) : [])

// The classification answers in the shape the server stores them.
export const dpiaClassification = (c = {}) => ({
  pdCats: strings(c?.pdCats),
  mand: strings(c?.mand),
  list: c?.list || '',
  crit: strings(c?.crit),
  exempt: c?.exempt || '',
})

export const blankDpia = () => ({
  id: '',
  name: '',
  purpose: '',
  subjects: '',
  basis: '',
  result: '',
  resources: [],
  classification: dpiaClassification(),
  icon: '',
  color: '',
  createdAt: '',
  updatedAt: '',
})

export const dpiaFromApi = raw => ({
  id: String(raw.projectDpiaID),
  name: raw.name || '',
  purpose: raw.meta?.purpose || '',
  subjects: raw.meta?.subjects || '',
  basis: raw.basis || '',
  result: raw.result || '',
  resources: strings(raw.meta?.resources),
  classification: dpiaClassification(raw.meta?.classification),
  icon: raw.meta?.icon || '',
  color: raw.meta?.color || '',
  createdAt: raw.createdAt || '',
  updatedAt: raw.updatedAt || '',
})

// The request body of a create or update. The result is the server's.
export const dpiaPayload = d => ({
  name: d.name.trim(),
  purpose: d.purpose,
  subjects: d.subjects,
  basis: d.basis,
  resources: [...d.resources],
  classification: dpiaClassification(d.classification),
  icon: d.icon || '',
  color: d.color || '',
})

// What a save compares: the payload, with the resources in a stable order.
export const dpiaSnapshot = d => {
  const p = dpiaPayload(d)
  return JSON.stringify({ ...p, resources: [...p.resources].sort() })
}

// How many of a process's resources are agents.
export const agentCount = resources => resources.filter(r => parseEntry(r)?.kind === 'agent').length

// Whether one of a process's resources is an agent.
export const hasAgent = resources => agentCount(resources) > 0

export const dpiaMatches = (d, query) => {
  const q = String(query || '')
    .trim()
    .toLowerCase()
  if (!q) return true
  return [d.name, d.purpose, d.subjects].some(v =>
    String(v || '')
      .toLowerCase()
      .includes(q),
  )
}
