// LLM providers as a project sees them (`projectListAiProviders`): each active
// provider the project can reach, with whether the project permits it,
// whether it is the default a new agent starts on, how many of the version's
// agents run on it, and whether a permitted one is gone (`missing`).

export const aiProviderID = p => String(p?.llmProviderID || '')

export const sortAiProviders = list =>
  [...(list || [])].sort((a, b) =>
    String(a.name || '').localeCompare(String(b.name || ''), undefined, { sensitivity: 'base' }),
  )

export const permittedAiProviders = list => sortAiProviders((list || []).filter(p => p.permitted))

export const defaultAiProviderID = list => aiProviderID((list || []).find(p => p.default))

// The permit list after ticking or unticking `id`.
export const toggleAiPermit = (list, id, on) => {
  const ids = (list || []).filter(p => p.permitted).map(aiProviderID)
  const next = on ? [...ids, String(id)] : ids.filter(x => x !== String(id))
  return [...new Set(next)]
}

// The default after the permit list changes to `permits`: kept while still
// permitted, else the first permitted provider when it is the only one,
// else none.
export const defaultAfter = (permits, current) => {
  if (current && permits.includes(current)) return current
  return permits.length === 1 ? permits[0] : ''
}

export const aiProviderCounts = list => ({
  permitted: (list || []).filter(p => p.permitted).length,
  total: (list || []).length,
})

// The providers an agent picker of a project offers, from the full list
// (`llmProviderList`) and the project's permits: only the permitted. The
// provider an agent already runs on stays, so editing it never drops it.
export const pickableProviders = (all, permitted, keepID = '') => {
  const allowed = new Set((permitted || []).map(aiProviderID))
  if (keepID) allowed.add(String(keepID))
  return (all || []).filter(p => allowed.has(String(p.llmProviderID)))
}
