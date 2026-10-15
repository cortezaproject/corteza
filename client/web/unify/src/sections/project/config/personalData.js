// Govern › Data Governance › Personal data: vocabulary and the mapping
// between an API row and the flat field group the register edits. Keys are
// persisted; labels resolve under `project.console.personalData`.

export const PD_BASES = [
  'consent',
  'contract',
  'legal-obligation',
  'vital-interests',
  'public-task',
  'legitimate-interests',
]

// What a purpose must hold to be complete; the purpose text itself is the
// title and is not counted.
export const PURPOSE_PARTS = ['basis', 'necessity', 'transparency', 'retention']

export const newPurposeId = () => `pur-${Math.random().toString(36).slice(2, 8)}`

export const blankPurpose = () => ({
  id: newPurposeId(),
  purpose: '',
  basis: '',
  necessity: '',
  transparency: '',
  retention: '',
})

export const blankGroup = () => ({
  id: null,
  name: '',
  picks: [],
  purposes: [],
  createdAt: null,
  updatedAt: null,
  updatedBy: '',
})

const id = v => (v && v !== '0' ? String(v) : '')

export const personalDataGroupFromApi = raw => {
  const m = raw.meta || {}
  return {
    id: String(raw.projectPersonalDataGroupID),
    name: raw.name || '',
    picks: (m.picks || []).map(p => ({
      moduleID: String(p.moduleID || ''),
      fields: [...(p.fields || [])],
    })),
    purposes: (m.purposes || []).map(p => ({
      id: p.id || newPurposeId(),
      purpose: p.purpose || '',
      basis: p.basis || '',
      necessity: p.necessity || '',
      transparency: p.transparency || '',
      retention: p.retention || '',
    })),
    createdAt: raw.createdAt || null,
    updatedAt: raw.updatedAt || null,
    updatedBy: id(raw.updatedBy),
  }
}

// The request body of a create or update: every field, so an emptied one
// clears on the server, which stores the meta wholesale. Picks with no field
// left are dropped.
export const personalDataGroupPayload = g => ({
  name: g.name.trim(),
  picks: g.picks.filter(p => p.fields.length),
  purposes: g.purposes,
  updatedAt: g.updatedAt,
})

// How many parts of a purpose are still missing.
export const purposeMissing = p => PURPOSE_PARTS.filter(k => !String(p[k] || '').trim()).length

// The fields a group picks, as "<moduleID>\u001f<field>" keys.
export const pickKeys = g =>
  new Set(g.picks.flatMap(p => p.fields.map(f => `${p.moduleID}\u001f${f}`)))

// The group with `field` of `module` picked or not.
export const togglePick = (g, moduleID, field, on) => {
  const picks = g.picks.map(p => ({ ...p, fields: [...p.fields] }))
  let pick = picks.find(p => p.moduleID === moduleID)
  if (!pick) {
    if (!on) return { ...g, picks }
    pick = { moduleID, fields: [] }
    picks.push(pick)
  }
  const has = pick.fields.includes(field)
  if (on && !has) pick.fields.push(field)
  if (!on && has) pick.fields = pick.fields.filter(f => f !== field)
  return { ...g, picks: picks.filter(p => p.fields.length) }
}

// Fields counted once across the groups, and the modules they sit on.
export const pickedFields = groups => {
  const byModule = new Map()
  for (const g of groups)
    for (const p of g.picks) {
      const set = byModule.get(p.moduleID) || new Set()
      p.fields.forEach(f => set.add(f))
      byModule.set(p.moduleID, set)
    }
  return [...byModule].map(([moduleID, set]) => ({ moduleID, fields: [...set] }))
}

export const fieldCount = groups => pickedFields(groups).reduce((n, m) => n + m.fields.length, 0)

// The personal data declared on the modules a system includes: per module,
// its fields counted once and the purposes declared on groups that pick it.
export const personalDataOn = (moduleIDs, groups) => {
  const held = new Set(moduleIDs)
  return pickedFields(groups)
    .filter(m => held.has(m.moduleID))
    .map(m => ({
      moduleID: m.moduleID,
      fields: m.fields,
      purposes: [
        ...new Set(
          groups
            .filter(g => g.picks.some(p => p.moduleID === m.moduleID && p.fields.length))
            .flatMap(g => g.purposes.map(p => p.purpose.trim()).filter(Boolean)),
        ),
      ],
    }))
}

export const personalDataGroupMatches = (g, query = '') => {
  const q = String(query || '')
    .trim()
    .toLowerCase()
  if (!q) return true
  return [g.name, ...g.picks.flatMap(p => p.fields), ...g.purposes.map(p => p.purpose)].some(v =>
    String(v || '')
      .toLowerCase()
      .includes(q),
  )
}

// The version's Personal data answers, each empty while unanswered.
export const personalDataAnswers = project => {
  const d = project?.config?.dataGovernance || {}
  return {
    personalData: d.personalData || '',
    controller: d.controller || '',
    processor: d.processor || '',
  }
}
