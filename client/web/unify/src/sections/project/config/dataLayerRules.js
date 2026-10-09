import { userFields } from './dataLayer'

// Build › Data Layer rules: a field's sanitizers, validators and formatters
// (`expressions`), its required flag and its uniqueness, read as presets where
// an expression is one and as custom rules otherwise.

export const RULE_TABS = ['sanitization', 'validation', 'formatting']

const TEXT_KINDS = ['String', 'Email', 'Select', 'Url']

// A sanitizer or formatter preset: one expression over `value`.
const TRANSFORMS = {
  trim: 'trim(value)',
  upper: 'toUpper(value)',
  lower: 'toLower(value)',
}

export const SANITIZER_PRESETS = ['trim', 'upper', 'lower']
export const FORMATTER_PRESETS = ['upper', 'lower', 'trim']

// The record key an expression reads another field by.
const ref = name => `values.${name}`

const escape = s => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')

const NUMBER = '(-?\\d+(?:\\.\\d+)?)'

// A validator preset: which kinds it suits, which other fields it can point
// at, and its `test` (true refuses the value) built from and matched back to
// its parameters.
const VALIDATORS = {
  locked: {
    kinds: ['String', 'Email', 'Select', 'Url', 'Number', 'DateTime'],
    test: () => 'oldValue != "" && value != oldValue',
    match: (test, _field) => (test === 'oldValue != "" && value != oldValue' ? {} : null),
  },
  positive: {
    kinds: ['Number'],
    test: f => `${ref(f.name)} <= 0`,
    match: (test, f) => (test === `${ref(f.name)} <= 0` ? {} : null),
  },
  range: {
    kinds: ['Number'],
    params: ['min', 'max'],
    test: (f, { min, max }) => `${ref(f.name)} < ${min} || ${ref(f.name)} > ${max}`,
    match: (test, f) => {
      const r = escape(ref(f.name))
      const m = new RegExp(`^${r} < ${NUMBER} \\|\\| ${r} > ${NUMBER}$`).exec(test)
      return m ? { min: Number(m[1]), max: Number(m[2]) } : null
    },
  },
  after: {
    kinds: ['DateTime'],
    other: 'DateTime',
    test: (f, { other }) => `${ref(f.name)} <= ${ref(other)}`,
    match: (test, f) => {
      const m = new RegExp(`^${escape(ref(f.name))} <= values\\.([A-Za-z][\\w-]*)$`).exec(test)
      return m ? { other: m[1] } : null
    },
  },
  onlyIf: {
    kinds: ['String', 'Email', 'Select', 'Url', 'Number', 'DateTime'],
    other: 'Bool',
    test: (_f, { other }) => `value != "" && !${ref(other)}`,
    match: test => {
      const m = /^value != "" && !values\.([A-Za-z][\w-]*)$/.exec(test)
      return m ? { other: m[1] } : null
    },
  },
}

export const VALIDATOR_PRESETS = Object.keys(VALIDATORS)

export const presetParams = preset => VALIDATORS[preset]?.params || []
export const presetOther = preset => VALIDATORS[preset]?.other || ''

// The presets of `tab` that suit `field`. Required is not among them: it is
// the field's own flag, offered on its own.
export const presetsFor = (tab, field) => {
  if (!field) return []
  if (tab === 'validation')
    return VALIDATOR_PRESETS.filter(p => VALIDATORS[p].kinds.includes(field.kind))
  if (!TEXT_KINDS.includes(field.kind)) return []
  return tab === 'sanitization' ? SANITIZER_PRESETS : FORMATTER_PRESETS
}

// The fields `preset` can point at besides `field`.
export const otherFieldsFor = (preset, field, module) => {
  const kind = presetOther(preset)
  if (!kind) return []
  return userFields(module).filter(f => f.name !== field.name && f.kind === kind)
}

export const transformExpr = preset => TRANSFORMS[preset]

export const validatorTest = (preset, field, params = {}) => VALIDATORS[preset].test(field, params)

const transformPreset = expr => Object.keys(TRANSFORMS).find(k => TRANSFORMS[k] === expr) || ''

const validatorPreset = (test, field) => {
  for (const preset of VALIDATOR_PRESETS) {
    const params = VALIDATORS[preset].match(test, field)
    if (params) return { preset, params }
  }
  return { preset: '', params: {} }
}

const KEY = { sanitization: 'sanitizers', validation: 'validators', formatting: 'formatters' }

const listOf = (field, tab) => field.expressions?.[KEY[tab]] || []

// The rules of `tab` on one field. A rule is a preset when its expression is
// one, custom otherwise; on Validation a required field leads with a
// `required` rule unless `required` is false.
export const fieldRules = (field, tab, { required = true } = {}) => {
  const own = listOf(field, tab).map((entry, index) => {
    if (tab !== 'validation') {
      return { field, index, expr: entry, preset: transformPreset(entry), params: {} }
    }
    const { preset, params } = validatorPreset(entry?.test || '', field)
    return { field, index, expr: entry?.test || '', error: entry?.error || '', preset, params }
  })
  if (required && tab === 'validation' && field.isRequired) {
    own.unshift({ field, index: -1, expr: '', preset: 'required', params: {}, required: true })
  }
  return own
}

// Every rule of `tab` on `module`, field by field in field order.
export const rulesOf = (module, tab) => userFields(module).flatMap(field => fieldRules(field, tab))

// A field's rule lists as `{ sanitizers, validators, formatters }`, copied.
export const ruleListsOf = field =>
  Object.fromEntries(
    Object.values(KEY).map(key => [
      key,
      JSON.parse(JSON.stringify(field?.expressions?.[key] || [])),
    ]),
  )

export const ruleCount = (module, tab) => rulesOf(module, tab).length

const withExpressions = field => {
  if (!field.expressions) field.expressions = {}
  return field.expressions
}

// Adds a rule to `field`: a sanitizer or formatter expression, or a validator
// `{ test, error }`.
export const addRule = (field, tab, rule) => {
  const ex = withExpressions(field)
  const key = KEY[tab]
  ex[key] = [...(ex[key] || []), tab === 'validation' ? { ...rule } : rule]
}

// Replaces the rule at `index` of `field`.
export const setRule = (field, tab, index, rule) => {
  const ex = withExpressions(field)
  const key = KEY[tab]
  const next = [...(ex[key] || [])]
  next[index] = tab === 'validation' ? { ...next[index], ...rule } : rule
  ex[key] = next
}

export const removeRule = (field, tab, index) => {
  const ex = withExpressions(field)
  const key = KEY[tab]
  ex[key] = (ex[key] || []).filter((_, i) => i !== index)
}

// Whether a rule as typed can be stored: the server parses every expression on
// every record save, so a blank one fails them all, and a validator without a
// message refuses a record with nothing to show for it.
export const isCompleteRule = (tab, rule) =>
  tab === 'validation'
    ? !!String(rule?.test || '').trim() && !!String(rule?.error || '').trim()
    : !!String(rule || '').trim()

// --- uniqueness -----------------------------------------------------------

// Exact is the field's own `isUnique`; the other modes are a strict
// duplicate-detection rule on the module holding just this field.
export const UNIQUE_MODES = ['exact', 'ignore-case', 'fuzzy-match', 'sounds-like']

const dedupRules = module => module.config?.recordDeDup?.rules || []

const isFieldRule = (rule, name) =>
  !!rule?.strict && rule.constraints?.length === 1 && rule.constraints[0].attribute === name

// How `field` must be unique within `module`, or '' when it need not be.
export const uniqueMode = (module, field) => {
  if (field.options?.isUnique) return 'exact'
  const rule = dedupRules(module).find(r => isFieldRule(r, field.name))
  if (!rule) return ''
  const modifier = rule.constraints[0].modifier
  return modifier === 'case-sensitive' || !UNIQUE_MODES.includes(modifier) ? 'exact' : modifier
}

// Makes `field` unique within `module` by `mode`, or not at all for ''.
export const setUniqueMode = (module, field, mode) => {
  const rules = dedupRules(module).filter(r => !isFieldRule(r, field.name))
  if (field.options) field.options.isUnique = mode === 'exact'
  if (mode && mode !== 'exact') {
    rules.push({
      name: '',
      strict: true,
      errorMessage: '',
      constraints: [{ attribute: field.name, modifier: mode, multiValue: 'equal' }],
    })
  }
  if (!module.config) module.config = {}
  module.config.recordDeDup = { ...(module.config.recordDeDup || {}), rules }
}

// --- renames --------------------------------------------------------------

// Points every preset and uniqueness rule that names field `from` at `to`.
// Custom rules are left as written.
export const renameInRules = (module, from, to) => {
  if (!from || from === to) return
  for (const r of dedupRules(module)) {
    for (const c of r.constraints || []) if (c.attribute === from) c.attribute = to
  }
  const before = new Map(userFields(module).map(f => [f, f.name === to ? from : f.name]))
  for (const field of userFields(module)) {
    const was = { ...field, name: before.get(field) }
    ;(field.expressions?.validators || []).forEach((v, i) => {
      const { preset, params } = validatorPreset(v.test || '', was)
      if (!preset) return
      const next = { ...params }
      if (next.other === from) next.other = to
      field.expressions.validators[i] = { ...v, test: validatorTest(preset, field, next) }
    })
  }
}

// What a module save compares of a field's rules and of the module's
// uniqueness rules.
export const rulesSnapshot = field => ({
  isRequired: !!field.isRequired,
  isUnique: !!field.options?.isUnique,
  sanitizers: field.expressions?.sanitizers || [],
  validators: (field.expressions?.validators || []).map(v => [v.test, v.error]),
  formatters: field.expressions?.formatters || [],
})

export const dedupSnapshot = module => dedupRules(module)
