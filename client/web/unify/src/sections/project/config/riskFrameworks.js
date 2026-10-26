import { handleFrom as handleOf } from '@planetcrust/human-js'
import { HUES } from '@planetcrust/human-vue'
import {
  AI_HARM_VECTORS,
  BENEFIT_ENABLERS,
  BENEFIT_VECTORS,
  FUNDAMENTAL_RIGHTS,
  IMPACTED_PARTIES,
  RIGHTS_CHAPTERS,
  TRIGGER_CONDITIONS,
  VULNERABLE_GROUPS,
} from './friaTaxonomies'

// Risk frameworks and scenarios. A scenario is written against one framework
// (`meta.framework`, a handle): the built-in Fundamental Rights framework
// (`rights`), whose options are the FRIA taxonomies and are stored by key, or
// a custom framework of the project, whose options are stored by label.

export const RIGHTS = 'rights'

export const SCENARIO_KINDS = ['harm', 'benefit']

export const SEVERITIES = ['low', 'medium', 'high', 'critical']

// Icon and hue of each scenario kind, for its tile, its pill, the kind
// filter and the create buttons.
export const SCENARIO_KIND_ICON = {
  harm: 'pi pi-exclamation-triangle',
  benefit: 'pi pi-arrow-up-right',
}
export const SCENARIO_KIND_HUE = { harm: 'red', benefit: 'green' }

export const scenarioKindIcon = kind => SCENARIO_KIND_ICON[kind] || 'pi pi-circle'
export const scenarioKindHue = kind => SCENARIO_KIND_HUE[kind] || 'gray'

// The icons a custom framework picks from; the built-in rights framework
// carries the shield.
export const FRAMEWORK_ICONS = [
  'sitemap',
  'sun',
  'globe',
  'building-columns',
  'briefcase',
  'users',
  'heart',
  'shield',
  'bolt',
  'chart-line',
  'lock',
  'book',
  'flag',
  'home',
  'truck',
  'sparkles',
].map(name => `pi pi-${name}`)

export const frameworkIcon = f => (f?.builtin ? 'pi pi-shield' : f?.icon || 'pi pi-sitemap')

// A framework's palette hue, or '' for none; a stored colour outside the
// palette reads as none.
export const frameworkHue = f => (f?.color && HUES[f.color] ? f.color : '')

export const SEVERITY_TONE = {
  harm: { low: 'minimal', medium: 'limited', high: 'high', critical: 'blocked' },
  benefit: { low: 'minimal', medium: 'live', high: 'live', critical: 'live' },
}

const id = v => (v && v !== '0' ? String(v) : '')

const fromKeys = (list, t, blurbKey = 'descriptionKey') =>
  list.map(o => ({
    key: o.key,
    label: t(o.labelKey),
    blurb: o[blurbKey] ? t(o[blurbKey]) : '',
  }))

const fromLabels = list =>
  (list || [])
    .filter(o => o?.label)
    .map(o => ({ key: o.label, label: o.label, blurb: o.blurb || o.note || '' }))

// The options a scenario of `kind` picks from under framework `fw` (null is
// the built-in one). Every option carries the `key` a scenario stores.
export const frameworkOptions = (fw, kind, t = k => k) => {
  const harm = kind !== 'benefit'
  if (!fw || fw.handle === RIGHTS) {
    return {
      triggers: fromKeys(harm ? TRIGGER_CONDITIONS : BENEFIT_ENABLERS, t),
      vectors: fromKeys(harm ? AI_HARM_VECTORS : BENEFIT_VECTORS, t),
      parties: fromKeys(IMPACTED_PARTIES, t),
      groups: fromKeys(VULNERABLE_GROUPS, t, 'sublabelKey'),
      chapters: RIGHTS_CHAPTERS.map(c => ({
        key: c.key,
        label: c.charterTitle ? `${c.charterTitle} · ${t(c.labelKey)}` : t(c.labelKey),
      })),
      values: FUNDAMENTAL_RIGHTS.map(r => ({
        key: r.key,
        label: t(r.labelKey),
        blurb: r.article || '',
        chapter: r.chapter,
      })),
    }
  }
  return {
    triggers: fromLabels(harm ? fw.triggersHarm : fw.triggersBenefit),
    vectors: fromLabels(harm ? fw.vectorsHarm : fw.vectorsBenefit),
    parties: (fw.parties || []).filter(Boolean).map(p => ({ key: p, label: p, blurb: '' })),
    groups: fromLabels(fw.groups),
    chapters: (fw.chapters || []).filter(Boolean).map(c => ({ key: c, label: c })),
    values: (fw.values || [])
      .filter(v => v?.label)
      .map(v => ({ key: v.label, label: v.label, blurb: v.ref || '', chapter: v.chapter || '' })),
  }
}

// `options` plus a raw entry for every selected key that is not one of them,
// so a stored value never disappears from the editor.
export const withSelected = (options, selected = []) => [
  ...options,
  ...selected
    .filter(k => !options.some(o => o.key === k))
    .map(k => ({ key: k, label: k, blurb: '', unknown: true })),
]

// --- frameworks ---------------------------------------------------------------

export const blankFramework = () => ({
  id: null,
  handle: '',
  name: '',
  short: '',
  subtitle: '',
  icon: '',
  color: '',
  chapters: [],
  values: [],
  parties: [],
  groups: [],
  triggersHarm: [],
  vectorsHarm: [],
  triggersBenefit: [],
  vectorsBenefit: [],
  framingHarm: '',
  framingBenefit: '',
  createdAt: null,
  updatedAt: null,
})

export const frameworkFromApi = raw => {
  const m = raw.meta || {}
  return {
    id: String(raw.projectRiskFrameworkID),
    handle: raw.handle || '',
    name: raw.name || '',
    short: m.short || '',
    subtitle: m.subtitle || '',
    icon: m.icon || '',
    color: m.color || '',
    chapters: m.chapters || [],
    values: m.values || [],
    parties: m.parties || [],
    groups: m.groups || [],
    triggersHarm: m.triggersHarm || [],
    vectorsHarm: m.vectorsHarm || [],
    triggersBenefit: m.triggersBenefit || [],
    vectorsBenefit: m.vectorsBenefit || [],
    framingHarm: m.framingHarm || '',
    framingBenefit: m.framingBenefit || '',
    createdAt: raw.createdAt || null,
    updatedAt: raw.updatedAt || null,
  }
}

export const frameworkPayload = f => ({
  handle: f.handle.trim(),
  name: f.name.trim(),
  short: f.short.trim(),
  subtitle: f.subtitle.trim(),
  icon: f.icon || '',
  color: f.color || '',
  chapters: f.chapters,
  values: f.values,
  parties: f.parties,
  groups: f.groups,
  triggersHarm: f.triggersHarm,
  vectorsHarm: f.vectorsHarm,
  triggersBenefit: f.triggersBenefit,
  vectorsBenefit: f.vectorsBenefit,
  framingHarm: f.framingHarm,
  framingBenefit: f.framingBenefit,
  ...(f.updatedAt ? { updatedAt: f.updatedAt } : {}),
})

// The framework editor writes each list as lines of text: a plain line per
// chapter or party, "label — blurb" per option or group, and
// "chapter | label | ref" per value.
const lines = text =>
  String(text || '')
    .split('\n')
    .map(l => l.trim())
    .filter(Boolean)

const split = (line, sep) => {
  const at = line.search(sep)
  return at < 0 ? [line, ''] : [line.slice(0, at).trim(), line.slice(at).replace(sep, '').trim()]
}

const DASH = /\s+[—–-]{1,2}\s+/

export const toLines = {
  plain: list => (list || []).join('\n'),
  options: list =>
    (list || []).map(o => (o.blurb ? `${o.label} — ${o.blurb}` : o.label)).join('\n'),
  groups: list => (list || []).map(g => (g.note ? `${g.label} — ${g.note}` : g.label)).join('\n'),
  values: list =>
    (list || [])
      .map(v =>
        !v.chapter && !v.ref
          ? v.label
          : [v.chapter || '', v.label, ...(v.ref ? [v.ref] : [])].join(' | '),
      )
      .join('\n'),
}

export const fromLines = {
  plain: text => lines(text),
  options: text =>
    lines(text).map(l => {
      const [label, blurb] = split(l, DASH)
      return blurb ? { label, blurb } : { label }
    }),
  groups: text =>
    lines(text).map(l => {
      const [label, note] = split(l, DASH)
      return note ? { label, note } : { label }
    }),
  values: text =>
    lines(text).map(l => {
      const parts = l.split('|').map(p => p.trim())
      if (parts.length === 1) return { label: parts[0] }
      const [chapter, label, ref] = parts
      return { ...(chapter ? { chapter } : {}), label, ...(ref ? { ref } : {}) }
    }),
}

// The editor's form: the framework with every list as text.
export const frameworkToForm = f => ({
  ...f,
  chapters: toLines.plain(f.chapters),
  values: toLines.values(f.values),
  parties: toLines.plain(f.parties),
  groups: toLines.groups(f.groups),
  triggersHarm: toLines.options(f.triggersHarm),
  vectorsHarm: toLines.options(f.vectorsHarm),
  triggersBenefit: toLines.options(f.triggersBenefit),
  vectorsBenefit: toLines.options(f.vectorsBenefit),
})

export const frameworkFromForm = form => {
  const values = fromLines.values(form.values)
  // A value's chapter is a chapter, listed or not.
  const chapters = [...fromLines.plain(form.chapters)]
  for (const v of values) if (v.chapter && !chapters.includes(v.chapter)) chapters.push(v.chapter)
  return {
    ...form,
    chapters,
    values,
    parties: fromLines.plain(form.parties),
    groups: fromLines.groups(form.groups),
    triggersHarm: fromLines.options(form.triggersHarm),
    vectorsHarm: fromLines.options(form.vectorsHarm),
    triggersBenefit: fromLines.options(form.triggersBenefit),
    vectorsBenefit: fromLines.options(form.vectorsBenefit),
  }
}

// A handle suggested from a framework name (lower snake case), at most 48
// characters; empty while the name is.
export const handleFrom = name =>
  handleOf(name) && handleOf(name, 'framework').slice(0, 48).replace(/_+$/, '')

// --- scenarios ----------------------------------------------------------------

// A scenario's severity filter key: its kind and severity, since each kind
// words the same severity differently.
export const severityKey = s => `${s.kind}-${s.severity}`

// Whether a scenario passes the register's kind and severity filters (any of
// the chosen severities) and its search.
export const scenarioMatches = (s, { kind = '', severity = [] } = {}, query = '') => {
  if (kind && s.kind !== kind) return false
  if (severity.length && !severity.includes(severityKey(s))) return false
  const q = query.trim().toLowerCase()
  return !q || `${s.title} ${s.description}`.toLowerCase().includes(q)
}

export const blankScenario = (framework = RIGHTS, kind = 'harm') => ({
  id: null,
  aiSystemID: '',
  title: '',
  description: '',
  severity: '',
  kind,
  framework,
  triggerTypes: [],
  triggerDescription: '',
  impactedParties: [],
  vulnerableGroups: [],
  vulnerableGroupsNotes: '',
  rights: [],
  harmVectors: [],
  harmVectorsDescription: '',
  createdAt: null,
  updatedAt: null,
})

export const scenarioFromApi = raw => {
  const m = raw.meta || {}
  return {
    id: String(raw.projectFriaScenarioID),
    aiSystemID: id(raw.aiSystemID),
    title: raw.title || '',
    description: m.description || '',
    severity: raw.severity || '',
    kind: m.kind === 'benefit' ? 'benefit' : 'harm',
    framework: m.framework || RIGHTS,
    triggerTypes: m.triggerTypes || [],
    triggerDescription: m.triggerDescription || '',
    impactedParties: m.impactedParties || [],
    vulnerableGroups: m.vulnerableGroups || [],
    vulnerableGroupsNotes: m.vulnerableGroupsNotes || '',
    rights: m.rights || [],
    harmVectors: m.harmVectors || [],
    harmVectorsDescription: m.harmVectorsDescription || '',
    createdAt: raw.createdAt || null,
    updatedAt: raw.updatedAt || null,
  }
}

// Every field, never a sparse patch: the update replaces meta wholesale.
export const scenarioPayload = s => ({
  aiSystemID: s.aiSystemID || '0',
  title: s.title.trim(),
  severity: s.severity,
  description: s.description,
  kind: s.kind,
  framework: s.framework || RIGHTS,
  triggerTypes: [...s.triggerTypes],
  triggerDescription: s.triggerDescription,
  impactedParties: [...s.impactedParties],
  vulnerableGroups: [...s.vulnerableGroups],
  vulnerableGroupsNotes: s.vulnerableGroupsNotes,
  rights: [...s.rights],
  harmVectors: [...s.harmVectors],
  harmVectorsDescription: s.harmVectorsDescription,
  ...(s.updatedAt ? { updatedAt: s.updatedAt } : {}),
})
