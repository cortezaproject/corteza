import { compose, NoID } from '@planetcrust/human-js'
import { dedupSnapshot, rulesSnapshot } from './dataLayerRules'

// Build › Data Layer: the compose modules of a project revision's namespace
// and their fields, as the console shows and edits them.

// Field kinds in the order the kind picker lists them.
export const FIELD_KINDS = [
  'String',
  'Number',
  'DateTime',
  'Bool',
  'Record',
  'Select',
  'Email',
  'File',
  'User',
  'Url',
  'Geometry',
]

const KIND_ICONS = {
  String: 'pi pi-align-left',
  Number: 'pi pi-hashtag',
  DateTime: 'pi pi-calendar',
  Bool: 'pi pi-check-square',
  Record: 'pi pi-link',
  Select: 'pi pi-list',
  Email: 'pi pi-envelope',
  File: 'pi pi-paperclip',
  User: 'pi pi-user',
  Url: 'pi pi-globe',
  Geometry: 'pi pi-map-marker',
}

export const kindIcon = kind => KIND_ICONS[kind] || 'pi pi-question-circle'

// i18n key of a kind's chip label; an unknown kind has none.
export const kindLabelKey = kind =>
  FIELD_KINDS.includes(kind) ? `project.console.dataLayer.kinds.${kind}` : ''

// Whether a field of `kind` can hold several values (lib/js capabilities).
export const allowsMulti = kind =>
  FIELD_KINDS.includes(kind) && !!compose.ModuleFieldMaker({ kind }).cap.multi

// The module's own fields, system fields left out.
export const userFields = module => (module?.fields || []).filter(f => !f.isSystem)

// The fields of `module` named in `names`, in that order, as chips show them;
// a name the module no longer holds shows as itself.
export const namedFields = (module, names) =>
  names.map(name => (module?.fields || []).find(f => f.name === name) || { name, kind: '' })

export const targetModuleID = field => {
  const id = String(field?.options?.moduleID || '')
  return id && id !== NoID ? id : ''
}

// A relation is a Record field pointed at a module.
export const isRelation = field => field.kind === 'Record' && !!targetModuleID(field)

export const relationCount = module => userFields(module).filter(isRelation).length

export const kindCount = module => new Set(userFields(module).map(f => f.kind)).size

const fieldLabel = f => f.label || f.name

// A Record field's target as `{ field, target }` labels, one per relation,
// the target named by its module (its ID when the module is not in `modules`).
export const relationTargets = (module, modules = []) =>
  userFields(module)
    .filter(isRelation)
    .map(f => {
      const id = targetModuleID(f)
      const target = modules.find(m => String(m.moduleID) === id)
      return { field: fieldLabel(f), target: target?.name || id }
    })

// Module icons by a word in the module's name or handle; the first match
// wins, so a "Ticket message" is a message.
const MODULE_ICON_WORDS = [
  [/customer|client|contact|person|people|member|user|employee|applicant|student/, 'pi pi-user'],
  [/team|group|department/, 'pi pi-users'],
  [/message|comment|note|reply|conversation|chat/, 'pi pi-comments'],
  [/ticket|case|incident|issue|request/, 'pi pi-ticket'],
  [/article|knowledge|doc|page|policy|guide/, 'pi pi-book'],
  [/order|cart|purchase|sale/, 'pi pi-shopping-cart'],
  [/product|item|inventory|stock|asset/, 'pi pi-box'],
  [/invoice|payment|refund|expense|budget|price/, 'pi pi-wallet'],
  [/event|meeting|booking|appointment|shift|leave/, 'pi pi-calendar'],
  [/task|todo|action/, 'pi pi-check-square'],
  [/project|deal|opportunity|lead/, 'pi pi-briefcase'],
  [/company|account|organi[sz]ation|supplier|vendor/, 'pi pi-building'],
  [/location|address|site|place/, 'pi pi-map-marker'],
  [/email|mail/, 'pi pi-envelope'],
]

export const DEFAULT_MODULE_ICON = 'pi pi-database'

// Icons a module can be given in its panel: the guessed ones and the default.
export const MODULE_ICONS = [
  DEFAULT_MODULE_ICON,
  ...new Set(MODULE_ICON_WORDS.map(([, icon]) => icon)),
]

// The module's meta with its stored icon and hue set; an empty value clears
// it, so the module falls back to the guessed one.
export const withModuleUi = (meta, { icon, hue } = {}) => {
  const ui = { ...(meta?.ui || {}) }
  for (const [key, value] of Object.entries({ icon, hue })) {
    if (value === undefined) continue
    if (value) ui[key] = value
    else delete ui[key]
  }
  return { ...(meta || {}), ui }
}

// Hues a module without a stored one is given; red is left out, it reads as
// an error.
const MODULE_HUES = [
  'indigo',
  'teal',
  'violet',
  'orange',
  'blue',
  'emerald',
  'rose',
  'amber',
  'purple',
  'green',
]

const hashOf = text => [...text].reduce((h, c) => (h * 31 + c.charCodeAt(0)) >>> 0, 7)

// A module's icon and hue: its stored `meta.ui.icon` / `meta.ui.hue` when
// set, otherwise an icon guessed from its name and a hue drawn from its
// handle, which every version of the project shares.
export const moduleIdentity = (module, isHue = () => false) => {
  const ui = module?.meta?.ui || {}
  const words = `${module?.name || ''} ${module?.handle || ''}`.toLowerCase()
  const guessed = MODULE_ICON_WORDS.find(([re]) => re.test(words))?.[1] || DEFAULT_MODULE_ICON
  const seed = String(module?.handle || module?.name || module?.moduleID || '')
  return {
    icon: typeof ui.icon === 'string' && ui.icon.startsWith('pi pi-') ? ui.icon : guessed,
    hue: isHue(ui.hue) ? ui.hue : MODULE_HUES[hashOf(seed) % MODULE_HUES.length],
  }
}

// The first `max` field labels joined, with a trailing ellipsis when there
// are more; empty when the module has no fields.
export const fieldExcerpt = (module, max = 5) => {
  const labels = userFields(module).map(fieldLabel)
  const shown = labels.slice(0, max).join(', ')
  return labels.length > max ? `${shown}, …` : shown
}

// Names the server refuses for a field: the record's system fields and the
// record query language's keywords (any case).
const RESERVED_FIELD_NAMES = [
  'new',
  'old',
  'id',
  'ID',
  'recordID',
  'tenantID',
  'projectID',
  'namespaceID',
  'moduleID',
  'revision',
  'meta',
  'ownedBy',
  'createdAt',
  'createdBy',
  'createdByAgent',
  'updatedAt',
  'updatedBy',
  'deletedAt',
  'deletedBy',
]
const QL_KEYWORDS = [
  'NULL',
  'TRUE',
  'FALSE',
  'IS',
  'LIKE',
  'NOT',
  'AND',
  'OR',
  'XOR',
  'IN',
  'BETWEEN',
  'DESC',
  'ASC',
  'INTERVAL',
]

export const isReservedFieldName = name =>
  RESERVED_FIELD_NAMES.includes(name) || QL_KEYWORDS.includes(name.toUpperCase())

export const HANDLE_PATTERN = /^[A-Za-z][0-9A-Za-z_\-.]*[A-Za-z0-9]$/

// A handle-safe identifier from free text: accents dropped, each word
// capitalised and joined, anything else removed. Empty when nothing usable
// is left.
export const toIdentifier = text => {
  const words = String(text || '')
    .normalize('NFD')
    .replace(/[̀-ͯ]/g, '')
    .split(/[^0-9A-Za-z]+/)
    .filter(Boolean)
  const joined = words.map(w => w[0].toUpperCase() + w.slice(1)).join('')
  const trimmed = joined.replace(/^[^A-Za-z]+/, '')
  const id = trimmed.charAt(0).toUpperCase() + trimmed.slice(1)
  return HANDLE_PATTERN.test(id) ? id : ''
}

// `base`, or `base2`, `base3`, … — the first one not `taken` (compared
// without case) and not refused by `reserved`.
export const uniqueIdentifier = (base, taken = [], reserved = () => false) => {
  const used = new Set(taken.map(n => String(n).toLowerCase()))
  const free = n => !used.has(n.toLowerCase()) && !reserved(n)
  if (free(base)) return base
  for (let i = 2; ; i++) if (free(`${base}${i}`)) return `${base}${i}`
}

// A new field's record key from its label, unique within the module. Set
// once at creation; the label is what changes afterwards.
export const fieldNameFor = (label, module) =>
  uniqueIdentifier(
    toIdentifier(label) || 'Field',
    userFields(module).map(f => f.name),
    isReservedFieldName,
  )

// A new module's handle from its name, unique within the namespace.
export const moduleHandleFor = (name, modules) =>
  uniqueIdentifier(toIdentifier(name) || 'Module', modules.map(m => m.handle).filter(Boolean))

// The smallest n ≥ 1 for which `nameOf(n)` is not a module's name yet.
export const nextModuleNumber = (modules, nameOf) => {
  const names = new Set(modules.map(m => m.name))
  let n = 1
  while (names.has(nameOf(n))) n++
  return n
}

// Modules in creation order; IDs grow with creation, so they settle ties
// within the same second.
const byID = (a, b) => {
  const [x, y] = [String(a.moduleID || ''), String(b.moduleID || '')]
  return x.length - y.length || (x < y ? -1 : x > y ? 1 : 0)
}

export const sortModules = modules =>
  [...modules].sort((a, b) => new Date(a.createdAt || 0) - new Date(b.createdAt || 0) || byID(a, b))

// A text field labelled `label`, keyed uniquely within `module`.
export const newField = (label, module) =>
  compose.ModuleFieldMaker({ kind: 'String', label, name: fieldNameFor(label, module) })

// The create request of a new module named `name`, with one text field.
export const newModulePayload = ({ namespaceID, name, fieldLabel, modules }) => {
  const draft = new compose.Module({ namespaceID, name, handle: moduleHandleFor(name, modules) })
  draft.fields = [newField(fieldLabel, draft)]
  return draft
}

// `field` remade as `kind`: same key, label, required flag, rules, uniqueness
// and id; Multiple kept only when the new kind allows it; the old kind's other
// options dropped.
export const withKind = (field, kind) => {
  const next = compose.ModuleFieldMaker({
    fieldID: field.fieldID,
    name: field.name,
    label: field.label,
    kind,
    isRequired: field.isRequired,
    isMulti: allowsMulti(kind) && !!field.isMulti,
    expressions: JSON.parse(JSON.stringify(field.expressions || {})),
  })
  if (field.options?.isUnique) next.options.isUnique = true
  return next
}

export const selectValues = field => (field?.options?.options || []).map(o => o.value)

// Select options for `values`, keeping the text and style of values already there.
export const withSelectValues = (field, values) => {
  const known = new Map((field.options.options || []).map(o => [o.value, o]))
  return values.map(value => known.get(value) || field.createSelectOption({ value, text: value }))
}

// A Select option as people read it: its text, its value without one.
export const optionLabel = option => option?.text || option?.value || ''

// A Select field's options as `{ value, text }`, text filled from the value.
export const selectOptions = field =>
  (field?.options?.options || []).map(o => ({ value: o.value, text: optionLabel(o) }))

// The stored value for an option labelled `label`: lower snake case, numbered
// when another option already holds it.
export const optionValueFor = (label, taken = []) => {
  const base =
    String(label || '')
      .normalize('NFD')
      .replace(/[\u0300-\u036f]/g, '')
      .toLowerCase()
      .split(/[^0-9a-z]+/)
      .filter(Boolean)
      .join('_') || 'option'
  return uniqueIdentifier(base, taken)
}

// Select options for `options` (`{ value, text }`), keeping the style of
// values already there.
export const withSelectOptions = (field, options) => {
  const known = new Map((field.options.options || []).map(o => [o.value, o]))
  return options.map(({ value, text }) => {
    const was = known.get(value)
    return was ? { ...was, text } : field.createSelectOption({ value, text })
  })
}

// Kinds whose default the panel sets: a single typed value.
export const DEFAULT_KINDS = ['String', 'Number', 'Bool', 'Select', 'Email', 'Url']

// A field's default as one stored string; empty without one.
export const defaultOf = field =>
  (field?.defaultValue || []).map(v => v.value).find(v => v !== '' && v != null) ?? ''

// The default value list for `value`; empty clears it.
export const defaultValueFor = value =>
  value === '' || value == null ? [] : [{ name: '', value: String(value) }]

// What the field's default reads as: an option's label, Yes or No for a
// checkbox (`yesNo`), the value otherwise; empty without one.
export const defaultLabel = (field, yesNo = v => v) => {
  const value = defaultOf(field)
  if (value === '') return ''
  if (field.kind === 'Bool') return yesNo(value === '1')
  if (field.kind === 'Select') {
    return optionLabel((field.options?.options || []).find(o => o.value === value)) || value
  }
  return value
}

// The expression that calculates the field's value; empty when it is typed in.
export const calculatedOf = field => field?.expressions?.value || ''

// What a module save compares: its name, description, stored icon and hue,
// the fields as edited (required, options, default, calculation and rules),
// and its uniqueness rules.
export const moduleSnapshot = module =>
  JSON.stringify({
    name: module.name,
    description: module.meta?.description || '',
    icon: module.meta?.ui?.icon || '',
    hue: module.meta?.ui?.hue || '',
    fields: userFields(module).map(f => ({
      name: f.name,
      label: f.label,
      kind: f.kind,
      isMulti: f.isMulti,
      moduleID: targetModuleID(f),
      isRequired: !!f.isRequired,
      options: f.kind === 'Select' ? selectOptions(f) : undefined,
      default: defaultOf(f),
      calculated: calculatedOf(f),
      rules: rulesSnapshot(f),
    })),
    dedup: dedupSnapshot(module),
  })

// A field kind guessed from the name a person gives a field: dates and
// times, yes/no flags, numbers, e-mail addresses, web addresses, files and
// references to other records; Text otherwise.
export const guessKind = name => {
  const n = String(name || '').toLowerCase()
  if (/(\bat$|_at\b|date|dob|birth|time|when|deadline|due)/.test(n)) return 'DateTime'
  if (/(^is[_ ]|^has[_ ]|^approved$|active|complete|confirmed|enabled|verified|flag)/.test(n))
    return 'Bool'
  if (/(e-?mail)/.test(n)) return 'Email'
  if (
    /((?<!ac)count|score|amount|number|qty|quantity|total|caseload|strength|\bage\b|threshold|price|value|\bdays?\b)/.test(
      n,
    )
  )
    return 'Number'
  if (/(website|\burl\b|\blink\b|homepage)/.test(n)) return 'Url'
  if (/(photo|image|picture|attachment|document|\bfile\b|scan\b)/.test(n)) return 'File'
  if (/([_ ]id$|^id$|[_ ]ref$)/.test(n)) return 'Record'
  return 'String'
}

// Whether a field's label says it names its record: a name, title or subject.
export const isNameLike = label => /\b(name|title|subject)\b/i.test(String(label || ''))

// The field a module's records are known by: its first text field whose
// label names them, else its first text field; empty when it has none.
export const nameFieldOf = module => {
  const text = userFields(module).filter(f => f.kind === 'String')
  return (text.find(f => isNameLike(f.label || f.name)) || text[0])?.name || ''
}

// The key a field gets when its label changes: a new field still keyed from
// the label it was created with takes its key from the new label while the
// module holds no records; every other field keeps its key.
export const relabelledFieldName = (field, label, module, { hasRecords, defaultLabel }) => {
  const auto = toIdentifier(defaultLabel)
  if (hasRecords || !auto || !new RegExp(`^${auto}\\d*$`).test(field.name)) return field.name
  const base = toIdentifier(label)
  if (!base) return field.name
  const others = { fields: userFields(module).filter(f => f !== field) }
  return fieldNameFor(label, others)
}
