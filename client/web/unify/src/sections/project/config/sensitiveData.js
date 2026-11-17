// Sensitive Data Registry: vocabulary and the mapping between an API row and
// the flat entry the register edits. Keys are persisted; labels resolve under
// `project.console.sensitiveData`. A stored value outside these lists is kept
// and shown as written.
import { resourceKind } from '@planetcrust/human-vue'

export const SD_CATEGORIES = [
  'personal',
  'special-category',
  'financial',
  'credentials',
  'derived',
  'commercial',
]

// Icon of each data category, for its tile.
export const SD_CATEGORY_ICON = {
  personal: 'pi pi-user',
  'special-category': 'pi pi-heart',
  financial: 'pi pi-building-columns',
  credentials: 'pi pi-key',
  derived: 'pi pi-sparkles',
  commercial: 'pi pi-briefcase',
}

export const categoryIcon = category => SD_CATEGORY_ICON[category] || 'pi pi-eye-slash'

export const SD_LEVELS = ['public', 'internal', 'confidential', 'restricted']

export const SD_STATUSES = ['draft', 'under-review', 'active', 'retired']

// What an entry's status can move to from each status, the forward step first.
const SD_TRANSITIONS = {
  draft: [{ to: 'under-review', action: 'sendForReview', primary: true }],
  'under-review': [
    { to: 'active', action: 'markActive', primary: true },
    { to: 'draft', action: 'backToDraft' },
  ],
  active: [
    { to: 'retired', action: 'retire' },
    { to: 'draft', action: 'backToDraft' },
  ],
  retired: [{ to: 'draft', action: 'reopen' }],
}

// The status changes offered on an entry; an unknown status starts as a draft.
export const sdTransitions = status => SD_TRANSITIONS[status] || SD_TRANSITIONS.draft

const ofKind = (key, type) => {
  const { icon, hue } = resourceKind(type)
  return { key, icon, hue }
}

// Where sensitive data sits: a resource kind's look where the place is one,
// else its own glyph in blue.
export const LOCATION_KINDS = [
  ofKind('database-field', 'compose:module'),
  ofKind('uploaded-file', 'system:attachment'),
  { key: 'form', icon: 'pi pi-check-square', hue: 'blue' },
  { key: 'log', icon: 'pi pi-align-left', hue: 'blue' },
  ofKind('agent-memory', 'system:agent'),
  { key: 'prompt', icon: 'pi pi-pencil', hue: 'blue' },
  { key: 'output', icon: 'pi pi-reply', hue: 'blue' },
  ofKind('external-connection', 'system:connection'),
]

const UNKNOWN_LOCATION = { icon: 'pi pi-question-circle', hue: 'blue' }

// A location kind's icon and hue, matched by key or, for a kind stored as
// written, by its label through `labelOf`.
export const locationKindLook = (kind, labelOf = () => '') =>
  LOCATION_KINDS.find(k => k.key === kind || labelOf(k.key) === kind) || UNKNOWN_LOCATION

export const locationKindIcon = (kind, labelOf) => locationKindLook(kind, labelOf).icon

export const REGIONS = ['eu-central-1', 'eu-west-1', 'eu-north-1', 'us-east-1', 'On premises']

export const PERSISTENCE = ['persistent', 'cached', 'transient', 'archived']

export const DELETION = [
  'scheduled-hard-delete',
  'archive-then-delete',
  'secure-overwrite',
  'anonymise',
  'provider-deletion',
  'manual',
]

// Colour of a sensitivity level, as a StatusPill tone.
export const LEVEL_TONE = {
  public: 'live',
  internal: 'draft',
  confidential: 'governance',
  restricted: 'high',
}

export const STATUS_TONE = {
  draft: 'draft',
  'under-review': 'governance',
  active: 'live',
  retired: 'archive',
}

// `list` plus `value` when a record holds something outside it.
export const withValue = (list, value) => (value && !list.includes(value) ? [...list, value] : list)

const id = v => (v && v !== '0' ? String(v) : '')

export const newLocationId = () => `loc-${Math.random().toString(36).slice(2, 8)}`

export const blankLocation = () => ({
  id: newLocationId(),
  kind: LOCATION_KINDS[0].key,
  place: '',
  moduleID: '',
  field: '',
  region: '',
  persistence: PERSISTENCE[0],
})

export const blankEntry = () => ({
  id: null,
  name: '',
  category: SD_CATEGORIES[0],
  level: 'confidential',
  status: 'draft',
  ownerID: '',
  subject: '',
  description: '',
  purpose: '',
  source: '',
  reviewedAt: null,
  locations: [],
  roles: [],
  retention: '',
  deletion: '',
  controls: [],
  recipients: [],
  countries: [],
  createdAt: null,
  updatedAt: null,
  updatedBy: '',
})

export const sensitiveDataFromApi = raw => {
  const m = raw.meta || {}
  return {
    id: String(raw.projectSensitiveDataID),
    name: raw.name || '',
    category: raw.category || '',
    level: raw.level || '',
    status: raw.status || 'draft',
    ownerID: id(raw.ownerID),
    subject: m.subject || '',
    description: m.description || '',
    purpose: m.purpose || '',
    source: m.source || '',
    reviewedAt: m.reviewedAt || null,
    locations: (m.locations || []).map(l => ({
      id: l.id || newLocationId(),
      kind: l.kind || '',
      place: l.place || '',
      moduleID: id(l.moduleID),
      field: l.field || '',
      region: l.region || '',
      persistence: l.persistence || '',
    })),
    roles: m.roles || [],
    retention: m.retention || '',
    deletion: m.deletion || '',
    controls: m.controls || [],
    recipients: m.recipients || [],
    countries: m.countries || [],
    icon: m.icon || '',
    color: m.color || '',
    createdAt: raw.createdAt || null,
    updatedAt: raw.updatedAt || null,
    updatedBy: id(raw.updatedBy) || id(raw.createdBy),
  }
}

// The fields a save writes; also what decides whether an entry has changed.
export const sensitiveDataPayload = e => ({
  name: e.name.trim(),
  category: e.category,
  level: e.level,
  status: e.status,
  ownerID: e.ownerID || '0',
  subject: e.subject,
  description: e.description,
  purpose: e.purpose,
  source: e.source,
  ...(e.reviewedAt ? { reviewedAt: e.reviewedAt } : {}),
  locations: e.locations.map(l => ({ ...l })),
  roles: [...e.roles],
  retention: e.retention,
  deletion: e.deletion,
  controls: [...e.controls],
  recipients: [...e.recipients],
  countries: [...e.countries],
  icon: e.icon || '',
  color: e.color || '',
  ...(e.updatedAt ? { updatedAt: e.updatedAt } : {}),
})

// Whether an entry passes the register's category, status and level filters
// and its search, which also reads every location's place and field.
export const sensitiveDataMatches = (
  e,
  { category = '', status = '', level = '' } = {},
  query = '',
) => {
  if (category && e.category !== category) return false
  if (status && e.status !== status) return false
  if (level && e.level !== level) return false
  const q = query.trim().toLowerCase()
  return (
    !q ||
    [e.name, e.description, e.subject, e.purpose, ...e.locations.map(l => `${l.place} ${l.field}`)]
      .join(' ')
      .toLowerCase()
      .includes(q)
  )
}

const norm = v =>
  String(v || '')
    .toLowerCase()
    .replace(/[^a-z0-9]/g, '')

// Whether location `l` is field `field` of Data Layer module `module`: a
// database-field location naming the module by id and the field by name, or,
// written as text, a component naming the module (by name or handle, with or
// without a trailing "module") and a path — or one of the paths it lists,
// split by "/" or "," — ending in the field (by name or label).
export const isFieldLocation = (l, module, field) => {
  if (norm(l.kind) !== 'databasefield') return false
  const leaves = String(l.field || '')
    .split(/[/,]/)
    .map(p => norm(p.split('.').pop()))
    .filter(Boolean)
  if (l.moduleID)
    return l.moduleID === String(module.moduleID || module.id) && leaves.includes(norm(field.name))
  const place = norm(String(l.place || '').replace(/\s*module\s*$/i, ''))
  if (!place || ![module.name, module.handle].some(v => norm(v) === place)) return false
  const names = [field.name, field.label].map(norm).filter(Boolean)
  return leaves.some(leaf => names.includes(leaf))
}

// The register entry that classifies a Data Layer field: of the entries
// listing it as a location, the most sensitive; null when none does.
export const fieldSensitivity = (entries, module, field) =>
  entries
    .filter(e => e.locations.some(l => isFieldLocation(l, module, field)))
    .reduce(
      (best, e) => (!best || SD_LEVELS.indexOf(e.level) > SD_LEVELS.indexOf(best.level) ? e : best),
      null,
    )

// The register entries an AI system holds: those with a location in one of
// its components — a database field of one of its modules (`modules`, each
// { id, name, handle }), or any other location whose component names one of
// its agents or connections (`names`).
export const entriesInSystem = (entries, { modules = [], names = [] } = {}) => {
  const ids = new Set(modules.map(m => String(m.id)))
  const named = new Set(names.map(norm).filter(Boolean))
  const inSystem = l => {
    if (norm(l.kind) !== 'databasefield') return named.has(norm(l.place))
    if (l.moduleID) return ids.has(l.moduleID)
    const place = norm(String(l.place || '').replace(/\s*module\s*$/i, ''))
    return !!place && modules.some(m => [m.name, m.handle].some(v => norm(v) === place))
  }
  return entries.filter(e => e.locations.some(inSystem))
}
