import { compose, NoID } from '@planetcrust/human-js'
import { moduleTile, resourceKind } from '@planetcrust/human-vue'
import {
  allowsMulti,
  FIELD_KINDS,
  fieldNameFor,
  guessKind,
  isNameLike,
  kindIcon,
  kindLabelKey,
  moduleHandleFor,
  moduleSnapshot,
  nameFieldOf,
  selectValues,
  sortModules,
  targetModuleID,
  userFields,
  withKind,
  withSelectValues,
} from '../../config/dataLayer'
import { listAll } from '@/utils/listAll'

// Flow 3.1, Data Layer: a brief of what the system manages, the modules it
// keeps (existing ones ticked to edit their fields, new ones named here), the
// fields of each, and applying creates the new modules and folds the field
// edits into the existing ones.

const BASE = 'project.console.companion.dataLayer'

// The draft's modules: an existing one is keyed by its moduleID, a new one
// by `new-N` until it is created. Each row is a field: an existing field
// carries its record key in `fieldName`, a new one has none yet. A row's
// `target` is the key of the module a relation points at, its `options` the
// values a choice field offers.

const folded = text =>
  String(text || '')
    .trim()
    .toLowerCase()

const sameText = (a, b) => folded(a) === folded(b)

const isNew = entry => !entry.moduleID

const optionsOf = field => (field.kind === 'Select' ? selectValues(field) : [])

const baseRow = field => ({
  key: `f:${field.name}`,
  label: field.label || field.name,
  kind: field.kind,
  multi: !!field.isMulti,
  target: targetModuleID(field),
  options: optionsOf(field),
  fieldName: field.name,
})

const sameList = (a = [], b = []) => a.length === b.length && a.every((v, i) => v === b[i])

// Choice values as typed: trimmed, blanks and repeats left out.
const cleanOptions = list =>
  (list || []).map(v => String(v || '').trim()).filter((v, i, all) => v && all.indexOf(v) === i)

const upsert = (list, module) => {
  const at = list.findIndex(m => m.moduleID === module.moduleID)
  if (at < 0) return [...list, module]
  return list.map((m, i) => (i === at ? module : m))
}

// Whether a field's row carries no edit.
const unedited = (r, f) =>
  r.kind === f.kind &&
  !!r.multi === !!f.isMulti &&
  r.target === targetModuleID(f) &&
  sameList(r.options, optionsOf(f))

// `entry` as an existing entry of `module`: the module's fields as rows, each
// keeping the edits `entry` made to it; a new row whose label matches a field
// with no edits yet becomes that field's row; other new rows stay new.
export const adoptEntry = (entry, module) => {
  const fields = userFields(module)
  const rows = entry?.rows || []
  const claimed = new Map()
  for (const r of rows) {
    if (r.fieldName && fields.some(f => f.name === r.fieldName)) claimed.set(r.fieldName, r)
  }
  const matched = new Set()
  const fresh = []
  for (const r of rows.filter(r => !r.fieldName)) {
    const f = fields.find(
      f =>
        !matched.has(f.name) &&
        sameText(f.label || f.name, r.label) &&
        (!claimed.has(f.name) || unedited(claimed.get(f.name), f)),
    )
    if (!f) {
      fresh.push(r)
      continue
    }
    matched.add(f.name)
    claimed.set(f.name, { ...r, key: `f:${f.name}`, label: f.label || f.name, fieldName: f.name })
  }
  return {
    key: module.moduleID,
    moduleID: module.moduleID,
    name: module.name,
    on: !!entry?.on,
    rows: [...fields.map(f => claimed.get(f.name) || baseRow(f)), ...fresh],
  }
}

// The draft with the entry `key` made the existing module `module`; relations
// that pointed at the old key point at the module's ID.
export const adopt = (draft, key, module) => {
  const id = module.moduleID
  const mine = draft.modules.filter(e => e.key === id || e.key === key)
  const next = adoptEntry({ on: mine.some(e => e.on), rows: mine.flatMap(e => e.rows) }, module)
  const at = draft.modules.findIndex(e => e.key === id || e.key === key)
  const modules = draft.modules.filter(e => !mine.includes(e))
  modules.splice(at < 0 ? modules.length : at, 0, next)
  return {
    ...draft,
    live: upsert(draft.live || [], module),
    modules: modules.map(e => ({
      ...e,
      rows: e.rows.map(r => (r.target === key ? { ...r, target: id } : r)),
    })),
  }
}

// The draft as it opens: the namespace's modules read fresh, each keeping
// the tick and field edits of the previous draft; new modules of the previous
// draft kept, unless one of that name now exists, which it becomes.
export const seedDraft = (modules, previous = {}, purpose = '') => {
  const live = sortModules(modules)
  const prev = previous.modules || []
  let draft = {
    brief: previous.brief || '',
    purpose: String(purpose || '').trim(),
    modIdx: previous.modIdx || 0,
    seq: previous.seq || 0,
    live,
    modules: live.map(m =>
      adoptEntry(
        prev.find(e => e.key === m.moduleID),
        m,
      ),
    ),
  }
  draft.modules.push(...prev.filter(isNew))
  for (const e of prev.filter(isNew)) {
    const match = live.find(m => sameText(m.name, e.name))
    if (match) draft = adopt(draft, e.key, match)
  }
  return draft
}

// The draft after a partial apply: every module a step saved becomes the
// existing module it now is, so a retry neither creates it again nor adds
// its new fields twice.
export const rebaseDraft = (draft, result) =>
  (result?.applied || [])
    .filter(s => s.value?.moduleID)
    .reduce((d, s) => adopt(d, s.key, s.value), draft)

// --- reading the draft ----------------------------------------------------------

export const entryByKey = (draft, key) => draft.modules.find(e => e.key === key) || null

export const pickedModules = draft => draft.modules.filter(e => e.on)

export const newModules = draft => pickedModules(draft).filter(isNew)

// The modules a relation may point at: every existing one and the new ones
// ticked.
export const targetEntries = draft => draft.modules.filter(e => !isNew(e) || e.on)

// The module the fields step shows.
export const currentIndex = draft =>
  Math.min(Math.max(draft.modIdx || 0, 0), Math.max(pickedModules(draft).length - 1, 0))

export const currentModule = draft => pickedModules(draft)[currentIndex(draft)] || null

// The moduleID a relation's target resolves to: an existing module's ID, a
// created one's from `made`, nothing for a new module not ticked. A target
// that is no module of the draft is an ID kept as it was.
export const resolver =
  (draft, made = {}) =>
  key => {
    if (!key) return ''
    const entry = entryByKey(draft, key)
    if (!entry) return key
    if (!isNew(entry)) return entry.moduleID
    if (!entry.on) return ''
    return made[key]?.moduleID || ''
  }

// Before anything is created, a ticked new module resolves to a stand-in, so
// a relation to it reads as a change.
const pendingResolver = draft => key => {
  const entry = key && entryByKey(draft, key)
  if (entry && isNew(entry) && entry.on) return `pending:${key}`
  return resolver(draft)(key)
}

const liveModule = (draft, entry) =>
  (draft.live || []).find(m => m.moduleID === entry.moduleID) || null

// A new field; a relation shows the records it points at by `labelField`,
// a choice field offers `options`.
const makeField = ({ name, label, kind, multi, moduleID, labelField, options }) => {
  const f = compose.ModuleFieldMaker({
    kind,
    label,
    name,
    isMulti: allowsMulti(kind) && !!multi,
    ...(kind === 'Record' && (moduleID || labelField)
      ? { options: { ...(moduleID ? { moduleID } : {}), ...(labelField ? { labelField } : {}) } }
      : {}),
  })
  if (kind === 'Select') f.options.options = withSelectValues(f, options || [])
  return f
}

// The field a module of the draft is known by: an existing module's own, a
// new one's from `planned`, a created one's from `made`.
const nameFieldResolver =
  (draft, made = {}, planned = {}) =>
  moduleID => {
    const created = Object.values(made).find(m => m?.moduleID === moduleID)
    const live = (draft.live || []).find(m => m.moduleID === moduleID)
    if (created || live) return nameFieldOf(created || live)
    return planned[moduleID] || ''
  }

// `module` with an existing entry's field edits folded in: a field's new
// kind, Multiple, relation target (shown by `nameField(target)`) and choice
// values, and each new field appended. Existing fields are never removed.
// Null when nothing changes.
export const foldInto = (module, entry, resolve, nameField = () => '') => {
  const next = module.clone()
  for (const r of entry.rows) {
    if (r.fieldName) {
      const at = next.fields.findIndex(f => !f.isSystem && f.name === r.fieldName)
      if (at < 0) continue
      let f = next.fields[at]
      if (f.kind !== r.kind) {
        f = withKind(f, r.kind)
        next.fields.splice(at, 1, f)
      }
      if (allowsMulti(r.kind)) f.isMulti = !!r.multi
      if (r.kind === 'Record') {
        const id = resolve(r.target)
        if (id !== targetModuleID(f)) {
          f.options.moduleID = id || NoID
          f.options.labelField = (id && nameField(id)) || ''
        }
      }
      if (r.kind === 'Select' && !sameList(r.options, selectValues(f)))
        f.options.options = withSelectValues(f, r.options || [])
    } else if (r.label.trim()) {
      const moduleID = resolve(r.target)
      next.fields.push(
        makeField({
          name: fieldNameFor(r.label.trim(), next),
          label: r.label.trim(),
          kind: r.kind,
          multi: r.multi,
          moduleID,
          labelField: moduleID ? nameField(moduleID) : '',
          options: r.options,
        }),
      )
    }
  }
  return moduleSnapshot(next) === moduleSnapshot(module) ? null : next
}

// Whether an existing entry's rows change `module`: a new field named, or
// an existing field's kind, Multiple or relation target changed.
export const hasEdits = (module, entry, resolve) =>
  entry.rows.some(r => {
    if (!r.fieldName) return !!r.label.trim()
    const f = userFields(module).find(f => f.name === r.fieldName)
    if (!f) return false
    return (
      f.kind !== r.kind ||
      (allowsMulti(r.kind) && !!f.isMulti !== !!r.multi) ||
      (r.kind === 'Record' && resolve(r.target) !== targetModuleID(f)) ||
      (r.kind === 'Select' && !sameList(r.options, selectValues(f)))
    )
  })

// Existing modules ticked whose fields this draft changes.
export const touchedModules = draft =>
  pickedModules(draft).filter(e => {
    if (isNew(e)) return false
    const m = liveModule(draft, e)
    return !!m && hasEdits(m, e, pendingResolver(draft))
  })

// The rows a new module is created with: its named rows, after a text field
// labelled `firstField` unless one of them already names its records.
const namedRows = (entry, firstField) => {
  const rows = entry.rows.filter(r => r.label.trim())
  const named = rows.some(r => r.kind === 'String' && isNameLike(r.label))
  return named ? rows : [{ label: firstField, kind: 'String', options: [] }, ...rows]
}

// How many fields a module will have once applied.
const fieldCount = (e, firstField = 'Name') =>
  isNew(e) ? namedRows(e, firstField).length : e.rows.length

// The create requests of the new modules, in order, each with its relations
// to other new modules left for a second pass. A module gets a text field
// labelled `firstField` first unless one of its fields names its records,
// and each relation shows its target's records by the field they are known
// by.
export const createPlan = (draft, { namespaceID, firstField }) => {
  const taken = [...(draft.live || [])]
  const resolve = resolver(draft)
  const plans = newModules(draft).map(entry => {
    const payload = new compose.Module({
      namespaceID,
      name: entry.name,
      handle: moduleHandleFor(entry.name, taken),
    })
    taken.push(payload)
    const rows = namedRows(entry, firstField).map(r => ({
      ...r,
      name: fieldNameFor(r.label.trim(), payload),
    }))
    for (const r of rows)
      payload.fields.push(makeField({ name: r.name, label: r.label.trim(), kind: r.kind }))
    return { entry, payload, rows }
  })
  const nameOfKey = Object.fromEntries(plans.map(p => [p.entry.key, nameFieldOf(p.payload)]))
  const nameOfLive = nameFieldResolver(draft)
  return plans.map(({ entry, payload, rows }) => {
    const links = []
    payload.fields = rows.map(r => {
      const moduleID = r.kind === 'Record' ? resolve(r.target) : ''
      const target = r.kind === 'Record' && r.target ? entryByKey(draft, r.target) : null
      const pending = target && isNew(target) && target.on
      if (pending) links.push({ fieldName: r.name, target: r.target })
      return makeField({
        name: r.name,
        label: r.label.trim(),
        kind: r.kind,
        multi: r.multi,
        moduleID,
        labelField: pending ? nameOfKey[r.target] : moduleID ? nameOfLive(moduleID) : '',
        options: r.options,
      })
    })
    return { key: entry.key, name: entry.name, payload, links }
  })
}

// A relation's "Module → Target" line for each ticked module.
export const relationLines = draft => {
  const lines = []
  for (const e of pickedModules(draft)) {
    for (const r of e.rows) {
      if (r.kind !== 'Record' || !r.target) continue
      const target = entryByKey(draft, r.target)
      if (!target || (isNew(target) && !target.on)) continue
      const line = `${e.name} → ${target.name}`
      if (!lines.includes(line)) lines.push(line)
    }
  }
  return lines
}

// What applying will leave in the banner.
export const resultNote = (t, draft) => {
  const created = newModules(draft).map(e => e.name)
  const touched = touchedModules(draft).map(e => e.name)
  if (created.length) {
    const head = t(
      `${BASE}.result.created`,
      { count: created.length, names: created.join(', ') },
      created.length,
    )
    return touched.length
      ? t(`${BASE}.result.createdAndUpdated`, { created: head, updated: touched.join(', ') })
      : t(`${BASE}.result.createdOnly`, { created: head })
  }
  if (touched.length) return t(`${BASE}.result.updated`, { updated: touched.join(', ') })
  return t(`${BASE}.result.none`)
}

// The module a finished apply opens: the first created, else the first
// updated.
export const landingOf = result => {
  const applied = result?.applied || []
  const pick = type => applied.find(s => s.type === type && s.value?.moduleID)
  return String((pick('create') || pick('update'))?.value?.moduleID || '')
}

// --- edits ---------------------------------------------------------------------

const withEntry = (draft, key, change) => ({
  modules: draft.modules.map(e => (e.key === key ? { ...e, ...change(e) } : e)),
})

export const toggleModule = (draft, key) => ({
  ...withEntry(draft, key, e => ({ on: !e.on })),
  modIdx: 0,
})

// A module of the person's own, ticked; refused when blank or when a module
// of that name is already offered.
export const addModule = (draft, name) => {
  const text = String(name || '').trim()
  if (!text || draft.modules.some(e => sameText(e.name, text))) return {}
  const seq = (draft.seq || 0) + 1
  return {
    seq,
    modIdx: 0,
    modules: [
      ...draft.modules,
      { key: `new-${seq}`, moduleID: '', name: text, on: true, rows: [] },
    ],
  }
}

// A field of the person's own on module `key`, its kind guessed from the
// name; refused when blank or when the module has a field of that name.
export const addRow = (draft, key, label) => {
  const text = String(label || '').trim()
  const entry = entryByKey(draft, key)
  if (!text || !entry || entry.rows.some(r => sameText(r.label, text))) return {}
  const seq = (draft.seq || 0) + 1
  const row = {
    key: `r${seq}`,
    label: text,
    kind: guessKind(text),
    multi: false,
    target: '',
    options: [],
    fieldName: '',
  }
  return { seq, ...withEntry(draft, key, e => ({ rows: [...e.rows, row] })) }
}

// One change to row `i` of module `key`. An existing field keeps its name; a
// kind that cannot hold several values drops Multiple, only a relation keeps
// a target and only a choice field its options.
export const editRow = (draft, key, i, change) =>
  withEntry(draft, key, e => ({
    rows: e.rows.map((r, j) => {
      if (j !== i) return r
      const next = { ...r, ...change }
      if (r.fieldName) next.label = r.label
      if (!allowsMulti(next.kind)) next.multi = false
      if (next.kind !== 'Record') next.target = ''
      next.options = next.kind === 'Select' ? cleanOptions(next.options) : []
      return next
    }),
  }))

// Only a new field can be removed here; existing ones are removed on the
// module's own page.
export const removeRow = (draft, key, i) =>
  withEntry(draft, key, e => ({ rows: e.rows.filter((r, j) => j !== i || !!r.fieldName) }))

// --- steps ---------------------------------------------------------------------

export const STEPS = ['purpose', 'modules', 'fields', 'review']

const why = (t, step) => ({
  title: t(`${BASE}.why.${step}.title`),
  plain: [t(`${BASE}.why.${step}.plain`), t(`${BASE}.why.${step}.plainExtra`)],
  technical: [t(`${BASE}.why.${step}.technical`)],
})

const moduleCard = (t, draft, e) => {
  const labels = e.rows.map(r => r.label).filter(Boolean)
  return {
    key: e.key,
    label: e.name,
    note: !isNew(e)
      ? t(`${BASE}.modules.existsNote`)
      : labels.length
        ? labels.join(', ')
        : t(`${BASE}.modules.noFields`),
    tag: isNew(e) ? t(`${BASE}.tags.yours`) : t(`${BASE}.tags.exists`),
    tone: isNew(e) ? 'purple' : 'neutral',
    on: e.on,
    locked: false,
  }
}

const kindOptions = t =>
  FIELD_KINDS.map(value => ({ value, label: t(kindLabelKey(value)), icon: kindIcon(value) }))

const fieldRows = (t, draft, entry) => {
  const targets = targetEntries(draft).map(e => ({
    value: e.key,
    label: e.name,
    ...moduleTile((draft.live || []).find(m => m.moduleID === e.moduleID)),
  }))
  return entry.rows.map((r, i) => ({
    key: r.key,
    tag: t(`${BASE}.fields.tag`, { n: i + 1 }),
    label: r.label,
    locked: !!r.fieldName,
    kind: r.kind,
    target: targets.some(o => o.value === r.target) ? r.target : '',
    targets: r.kind === 'Record' ? targets : [],
    options: r.kind === 'Select' ? r.options || [] : [],
    multi: !!r.multi,
    multiAllowed: allowsMulti(r.kind),
    removable: !r.fieldName,
  }))
}

const fieldsNote = (t, entry) =>
  [
    entry && !isNew(entry) ? t(`${BASE}.fields.existingNote`) : t(`${BASE}.fields.nameNote`),
    t(`${BASE}.fields.note`),
  ]
    .filter(Boolean)
    .join(' ')

const reviewRows = (t, draft) => {
  const none = t(`${BASE}.review.none`)
  const picked = pickedModules(draft)
  const created = newModules(draft)
  const relations = relationLines(draft)
  return [
    {
      key: 'brief',
      label: t(`${BASE}.review.brief`),
      value: draft.brief.trim() || t(`${BASE}.review.notStated`),
      step: 1,
    },
    {
      key: 'modules',
      label: t(`${BASE}.review.modules`),
      value: picked.map(e => e.name).join(', ') || none,
      step: 2,
    },
    {
      key: 'new',
      label: t(`${BASE}.review.newModules`),
      value: created.map(e => e.name).join(', ') || t(`${BASE}.review.noneNew`),
      step: 2,
    },
    {
      key: 'fields',
      label: t(`${BASE}.review.fields`),
      value: picked.map(e => `${e.name} (${fieldCount(e)})`).join(' · ') || none,
      step: 3,
    },
    {
      key: 'relations',
      label: t(`${BASE}.review.relations`),
      value: relations.join(', ') || none,
      step: 3,
    },
  ]
}

// A field row that would be saved without a name.
const blankRow = draft => pickedModules(draft).some(e => e.rows.some(r => !r.label.trim()))

// The choice fields that offer no option yet, by label.
const choicesWithoutOptions = draft =>
  pickedModules(draft).flatMap(e =>
    e.rows.filter(r => r.kind === 'Select' && !(r.options || []).length).map(r => r.label.trim()),
  )

const fieldsGate = (t, draft) => {
  if (blankRow(draft)) return t(`${BASE}.fields.gate`)
  const bare = choicesWithoutOptions(draft)
  return bare.length ? t(`${BASE}.fields.optionsGate`, { fields: bare.join(', ') }) : ''
}

// One step as the shell renders it. `ctx` carries the draft, `set` to
// change it and `t`.
export const buildStep = (n, { draft, set, t }) => {
  const step = STEPS[n - 1] || 'review'
  const text = key => t(`${BASE}.steps.${step}.${key}`)
  const base = { title: text('title'), blurb: text('blurb'), why: why(t, step), gate: false }

  if (step === 'purpose')
    return {
      ...base,
      kind: 'prompt',
      props: {
        value: draft.brief,
        label: t(`${BASE}.prompt.label`),
        placeholder: t(`${BASE}.prompt.placeholder`),
        ideasLead: t(`${BASE}.prompt.ideasLead`),
        ideas: draft.purpose ? [{ key: 'purpose', label: t(`${BASE}.prompt.purpose`) }] : [],
      },
      on: {
        input: value => set({ brief: value }),
        idea: () => set({ brief: draft.purpose }),
      },
    }

  if (step === 'modules')
    return {
      ...base,
      kind: 'cards',
      gate: !pickedModules(draft).length,
      gateNote: t(`${BASE}.modules.gate`),
      props: {
        cards: draft.modules.map(e => moduleCard(t, draft, e)),
        add: {
          placeholder: t(`${BASE}.modules.addPlaceholder`),
          label: t(`${BASE}.modules.add`),
        },
      },
      on: {
        toggle: key => set(toggleModule(draft, key)),
        add: name => set(addModule(draft, name)),
      },
    }

  if (step === 'fields') {
    const picked = pickedModules(draft)
    const idx = currentIndex(draft)
    const entry = currentModule(draft)
    const gateNote = fieldsGate(t, draft)
    return {
      ...base,
      kind: 'rows',
      gate: !!gateNote,
      gateNote,
      props: {
        pager: entry
          ? {
              step: t(`${BASE}.fields.pager`, { n: idx + 1, total: picked.length }),
              title: entry.name,
              canPrev: idx > 0,
              canNext: idx < picked.length - 1,
              prevLabel: t(`${BASE}.fields.prev`),
              nextLabel:
                idx < picked.length - 1 ? t(`${BASE}.fields.next`) : t(`${BASE}.fields.last`),
            }
          : null,
        note: entry ? fieldsNote(t, entry) : t(`${BASE}.fields.noModules`),
        rows: entry ? fieldRows(t, draft, entry) : [],
        kinds: kindOptions(t),
        add: entry
          ? { placeholder: t(`${BASE}.fields.addPlaceholder`), label: t(`${BASE}.fields.add`) }
          : null,
        labels: {
          name: t(`${BASE}.fields.name`),
          locked: t(`${BASE}.fields.locked`),
          kind: t(`${BASE}.fields.kind`),
          target: t(`${BASE}.fields.target`),
          noTarget: t(`${BASE}.fields.noTarget`),
          multi: t(`${BASE}.fields.multi`),
          remove: t(`${BASE}.fields.remove`),
          options: t(`${BASE}.fields.options`),
          optionsPlaceholder: t(`${BASE}.fields.optionsPlaceholder`),
        },
      },
      on: entry
        ? {
            prev: () => set({ modIdx: Math.max(idx - 1, 0) }),
            next: () => set({ modIdx: Math.min(idx + 1, picked.length - 1) }),
            label: (i, label) => set(editRow(draft, entry.key, i, { label })),
            kind: (i, kind) => set(editRow(draft, entry.key, i, { kind })),
            target: (i, target) => set(editRow(draft, entry.key, i, { target: target || '' })),
            multi: (i, multi) => set(editRow(draft, entry.key, i, { multi: !!multi })),
            options: (i, options) => set(editRow(draft, entry.key, i, { options })),
            remove: i => set(removeRow(draft, entry.key, i)),
            add: label => set(addRow(draft, entry.key, label)),
          }
        : {},
    }
  }

  return {
    ...base,
    kind: 'review',
    props: {
      rows: reviewRows(t, draft),
      empties: [
        t(`${BASE}.review.none`),
        t(`${BASE}.review.notStated`),
        t(`${BASE}.review.noneNew`),
      ],
    },
    on: {},
  }
}

const namespaceOf = project => String(project?.config?.namespaceID || '')

const hasNamespace = project => !!namespaceOf(project) && namespaceOf(project) !== NoID

// Apply steps for the shell to run in order: create each new module, then
// point relations between new modules at the IDs they were given, then fold
// the field edits into each existing module ticked, read fresh first. Each
// step's value is the module it saved.
export const applySteps = (draft, { project, composeAPI, t }) => {
  const namespaceID = namespaceOf(project)
  const made = {}
  const resolve = resolver(draft, made)
  const creates = createPlan(draft, {
    namespaceID,
    firstField: t('project.console.dataLayer.firstField'),
  })

  const createSteps = creates.map(c => ({
    type: 'create',
    key: c.key,
    label: t(`${BASE}.apply.create`, { name: c.name }),
    run: async () => {
      made[c.key] = new compose.Module(await composeAPI.moduleCreate(c.payload))
      return made[c.key]
    },
  }))

  const linkSteps = creates
    .filter(c => c.links.length)
    .map(c => ({
      type: 'link',
      key: c.key,
      label: t(`${BASE}.apply.link`, { name: c.name }),
      run: async () => {
        const next = made[c.key].clone()
        for (const l of c.links) {
          const f = next.fields.find(f => f.name === l.fieldName)
          if (f) f.options.moduleID = resolve(l.target) || NoID
        }
        made[c.key] = new compose.Module(await composeAPI.moduleUpdate(next))
        return made[c.key]
      },
    }))

  const nameField = nameFieldResolver(draft, made)
  const updateSteps = touchedModules(draft).map(e => ({
    type: 'update',
    key: e.key,
    label: t(`${BASE}.apply.update`, { name: e.name }),
    run: async () => {
      const fresh = new compose.Module(
        await composeAPI.moduleRead({ namespaceID, moduleID: e.moduleID }),
      )
      const next = foldInto(fresh, e, resolve, nameField)
      return next ? new compose.Module(await composeAPI.moduleUpdate(next)) : fresh
    },
  }))

  return [...createSteps, ...linkSteps, ...updateSteps]
}

export default {
  key: '3.1',
  stage: 'build',
  section: 'dataLayer',
  icon: resourceKind('compose:module').icon,
  hue: resourceKind('compose:module').hue,
  steps: STEPS.map(key => ({
    label: `${BASE}.steps.${key}.label`,
    subtitle: `${BASE}.steps.${key}.subtitle`,
  })),
  applyLabel: `${BASE}.applyLabel`,
  result: (draft, { t }) => resultNote(t, draft),

  // Offered on a draft version that has a data namespace.
  available: ({ project, editable }) => !!editable && hasNamespace(project),

  async seed({ project, composeAPI }, previous) {
    const { set = [] } = await listAll(composeAPI, 'moduleList', {
      namespaceID: namespaceOf(project),
      limit: 1000,
    })
    const modules = (set || []).map(raw => new compose.Module(raw))
    return seedDraft(modules, previous, project?.meta?.description)
  },

  build: buildStep,

  rebase: (draft, ctx, result) => rebaseDraft(draft, result),

  applySteps,

  // Once applied: the first module created, else the first updated, opens.
  afterApply(result, { openPanel }) {
    const id = landingOf(result)
    if (id && openPanel) openPanel(id)
  },
}
