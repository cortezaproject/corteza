// Govern › Data Governance › Classification: the levels a field may hold and
// the mapping between an API row and the flat classification the card edits.
// Labels resolve under `project.console.fieldClassification`.

// The levels in order of sensitivity; `unclassified` is a field with no row.
export const FC_LEVELS = ['unclassified', 'public', 'internal', 'confidential', 'restricted']

// The hue of each level's dot.
export const LEVEL_HUE = {
  unclassified: 'gray',
  public: 'green',
  internal: 'blue',
  confidential: 'orange',
  restricted: 'red',
}

export const fieldClassificationFromApi = raw => ({
  id: String(raw.projectFieldClassificationID),
  moduleID: String(raw.moduleID),
  fieldName: raw.fieldName || '',
  level: raw.level || 'unclassified',
  updatedAt: raw.updatedAt || null,
})

export const fieldClassificationPayload = c => ({
  moduleID: c.moduleID,
  fieldName: c.fieldName,
  level: c.level,
  updatedAt: c.updatedAt,
})

const key = (moduleID, fieldName) => `${moduleID}\u001f${fieldName}`

// Every field of every module as a row the card shows: its module, the field,
// its level (unclassified without a classification) and the classification
// behind it.
export const classificationRows = (modules, classifications) => {
  const byKey = new Map(classifications.map(c => [key(c.moduleID, c.fieldName), c]))
  return modules.flatMap(m =>
    m.fields.map(f => {
      const c = byKey.get(key(m.id, f.name)) || null
      return { module: m, field: f, level: c ? c.level : 'unclassified', classification: c }
    }),
  )
}

// Rows grouped by level, in level order, or by module, in module order; a
// group with no rows is left out.
export const groupRows = (rows, by) => {
  if (by === 'module') {
    const groups = new Map()
    for (const r of rows) {
      if (!groups.has(r.module.id))
        groups.set(r.module.id, { key: r.module.id, module: r.module, rows: [] })
      groups.get(r.module.id).rows.push(r)
    }
    return [...groups.values()]
  }
  return FC_LEVELS.map(level => ({
    key: level,
    level,
    rows: rows.filter(r => r.level === level),
  })).filter(g => g.rows.length)
}

// The modules any declared knowledge base is built on.
export const knowledgeBaseModules = entries => new Set(entries.flatMap(e => e.moduleIDs))
