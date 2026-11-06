// Comply submissions: a regulator-facing report generated from the project,
// one per obligation, AI system and version. The catalogue's text comes from
// the server; this holds how a submission is read and shown.

// The obligations filter's choices under each regime: by role or risk tier
// under the EU AI Act, by management system or Annex A under ISO/IEC 42001,
// by controller or processor under the GDPR, by the principle an evidence
// area serves under the UK framework.
const EU_ROLES = [
  'all',
  'provider',
  'deployer',
  'prohibited',
  'high',
  'limited',
  'minimal',
  'alltiers',
]
const ISO_ROLES = ['all', 'ms', 'annexa']
const GDPR_ROLES = ['all', 'controller', 'processor']
const UK_PRINCIPLES = ['safety', 'transparency', 'fairness', 'accountability', 'contestability']
const UK_ROLES = ['all', ...UK_PRINCIPLES]

// Each regime by its section: the key it is stored under, its area, its icon
// and the filters its obligations are sorted by.
export const REGIMES = {
  euAiAct: {
    key: 'euAiAct',
    regime: 'eu_ai_act',
    area: 'comply.euAiAct',
    icon: 'pi pi-building-columns',
    roles: EU_ROLES,
  },
  iso42001: {
    key: 'iso42001',
    regime: 'iso_42001',
    area: 'comply.iso42001',
    icon: 'pi pi-verified',
    roles: ISO_ROLES,
  },
  gdpr: {
    key: 'gdpr',
    regime: 'gdpr',
    area: 'comply.gdpr',
    icon: 'pi pi-shield',
    roles: GDPR_ROLES,
  },
  uk: {
    key: 'uk',
    regime: 'uk',
    area: 'comply.uk',
    icon: 'pi pi-building',
    roles: UK_ROLES,
  },
}

export const regimeOf = section => REGIMES[section] || REGIMES.euAiAct

// The regime a submission is stored under, by that key ("gdpr").
export const regimeByKey = regime =>
  Object.values(REGIMES).find(r => r.regime === regime) || REGIMES.euAiAct

// The statuses in the order a submission moves through them; overdue is a
// draft whose deadline passed.
export const STATUSES = ['auto', 'draft', 'overdue', 'review', 'submitted', 'ack']

export const STATUS_TONE = {
  auto: 'violet',
  draft: 'neutral',
  overdue: 'negative',
  review: 'attention',
  submitted: 'info',
  ack: 'positive',
}

// Statuses a person still owes work on.
export const ATTENTION = ['auto', 'draft', 'overdue']

// The status filter's choices: one group, then single statuses.
export const STATUS_FILTERS = ['attention', 'review', 'submitted', 'ack']

export const statusMatches = (status, filter) =>
  !filter || (filter === 'attention' ? ATTENTION.includes(status) : status === filter)

// The catalogue names icons and colours in the design's terms; the console
// draws PrimeIcons in its own hues.
export const OBLIGATION_ICONS = {
  'file-text': 'pi pi-file',
  stamp: 'pi pi-verified',
  database: 'pi pi-database',
  'line-chart': 'pi pi-chart-line',
  siren: 'pi pi-exclamation-triangle',
  wrench: 'pi pi-wrench',
  users: 'pi pi-users',
  'user-check': 'pi pi-user-edit',
  ban: 'pi pi-ban',
  'git-branch': 'pi pi-sitemap',
  'graduation-cap': 'pi pi-graduation-cap',
  megaphone: 'pi pi-megaphone',
  'refresh-cw': 'pi pi-refresh',
  feather: 'pi pi-pencil',
  eye: 'pi pi-eye',
  map: 'pi pi-map',
  contact: 'pi pi-id-card',
  'shield-alert': 'pi pi-shield',
  'list-checks': 'pi pi-list-check',
  target: 'pi pi-bullseye',
  handshake: 'pi pi-briefcase',
  'clipboard-check': 'pi pi-check-square',
  presentation: 'pi pi-desktop',
  list: 'pi pi-list',
  gavel: 'pi pi-hammer',
  scale: 'pi pi-cog',
  'clipboard-list': 'pi pi-clipboard',
  shield: 'pi pi-shield',
  lock: 'pi pi-lock',
  globe: 'pi pi-globe',
  timer: 'pi pi-clock',
  'check-square': 'pi pi-check-square',
  landmark: 'pi pi-building-columns',
  'life-buoy': 'pi pi-question-circle',
  'search-check': 'pi pi-search',
  'user-cog': 'pi pi-user-edit',
  'git-fork': 'pi pi-sitemap',
  'bar-chart-3': 'pi pi-chart-bar',
  boxes: 'pi pi-box',
  'help-circle': 'pi pi-question-circle',
  'message-square': 'pi pi-comment',
  'shopping-bag': 'pi pi-shopping-bag',
  stethoscope: 'pi pi-heart',
}

export const OBLIGATION_HUES = {
  '#1f4fd8': 'blue',
  '#1f6feb': 'blue',
  '#0f7a4a': 'emerald',
  '#4f46e5': 'indigo',
  '#0d9488': 'teal',
  '#c0301f': 'red',
  '#e07b2f': 'orange',
  '#6d31d6': 'violet',
  '#95610d': 'amber',
  '#5e6772': 'slate',
  '#7c3aed': 'violet',
  '#e6413a': 'red',
  '#16232e': 'slate',
}

export const obligationIcon = o => OBLIGATION_ICONS[o?.icon] || 'pi pi-file'

export const obligationHue = o => OBLIGATION_HUES[String(o?.color || '').toLowerCase()] || 'slate'

export const riskTone = risk =>
  risk === 'High-risk' || risk === 'Prohibited' ? 'negative' : 'neutral'

// Every filter choice any regime offers.
export const ROLE_FILTERS = [...new Set([...EU_ROLES, ...ISO_ROLES, ...GDPR_ROLES, ...UK_ROLES])]

export const roleMatches = (o, key) => {
  switch (key) {
    case 'all':
    case '':
    case undefined:
      return true
    case 'provider':
      return o.role.includes('Provider')
    case 'deployer':
      return o.role.includes('eployer')
    case 'prohibited':
      return o.risk === 'Prohibited'
    case 'high':
      return o.risk === 'High-risk' || o.risk === 'Classification'
    case 'limited':
      return o.risk === 'Limited risk'
    case 'ms':
      return o.risk === 'Management system'
    case 'annexa':
      return o.risk === 'Annex A'
    case 'controller':
      return o.role.includes('Controller')
    case 'processor':
      return o.role.includes('rocessor')
    case 'alltiers':
      return o.risk === 'All risk levels'
    case 'safety':
    case 'transparency':
    case 'fairness':
    case 'accountability':
    case 'contestability':
      return o.principle === key
    default:
      return o.risk === 'Minimal risk'
  }
}

// An obligation passes the regulator filter when none is picked or it answers
// to the one picked.
export const regulatorMatches = (o, key) => !key || o?.regulator === key

// Each regulator a regime names, with how many of its obligations answer to
// it and how many of its records still need a person.
export const regulatorCounts = (regulators, obligations, submissions) =>
  (regulators || []).map(r => {
    const owned = obligations.filter(o => o.regulator === r.key)
    const keys = new Set(owned.map(o => o.key))
    return {
      ...r,
      areas: owned.length,
      attention: submissions.filter(s => keys.has(s.obligation) && ATTENTION.includes(s.status))
        .length,
    }
  })

// A row is filled by its source, or by a person's text once accepted.
export const rowFilled = row => !!row.sourced || (!!row.written && !!row.acceptedAt)

// What a row shows: its sourced value, an accepted written answer, or a gap
// a person still has to write.
export const rowState = row => {
  if (row.sourced) return 'sourced'
  if (row.written && row.acceptedAt) return 'accepted'
  return 'gap'
}

export const sectionGaps = section => (section.rows || []).filter(r => !rowFilled(r)).length

export const coverageOf = sections => {
  const rows = (sections || []).flatMap(s => s.rows || [])
  const total = rows.length
  const filled = rows.filter(rowFilled).length
  return {
    total,
    filled,
    gaps: total - filled,
    pct: total ? Math.round((filled / total) * 100) : 0,
  }
}

// Where a row's source lives in the console. The change log is its own
// stage, outside Publish.
export const areaRoute = area => {
  const [stage, section] = String(area || '').split('.')
  if (!stage || !section) return null
  if (stage === 'publish' && section === 'changelog') return { stage: 'changelog', section }
  return { stage, section }
}

export const submissionFromApi = raw => ({
  id: String(raw.submissionID),
  projectID: String(raw.projectID),
  revisionID: String(raw.revisionID || ''),
  aiSystemID: Number(raw.aiSystemID) ? String(raw.aiSystemID) : '',
  requestID: Number(raw.requestID) ? String(raw.requestID) : '',
  regime: raw.regime,
  obligation: raw.obligation,
  status: raw.status,
  ref: raw.ref || '',
  scope: raw.meta?.scope || '',
  dueNote: raw.meta?.dueNote || '',
  sections: raw.meta?.sections || [],
  generatedAt: raw.meta?.generatedAt || raw.createdAt,
  dueAt: raw.dueAt || null,
  submittedAt: raw.submittedAt || null,
  acknowledgedAt: raw.acknowledgedAt || null,
  createdAt: raw.createdAt,
  createdBy: String(raw.createdBy || ''),
  updatedAt: raw.updatedAt || null,
  updatedBy: String(raw.updatedBy || ''),
  coverage: raw.coverage || coverageOf(raw.meta?.sections),
  next: raw.next || '',
  canUpdate: !!raw.canUpdate,
  canAdvance: !!raw.canAdvance,
  canDelete: !!raw.canDelete,
})

// The newest submission for an obligation.
export const latestOf = (subs, key) =>
  subs
    .filter(s => s.obligation === key)
    .reduce((a, s) => (!a || new Date(s.createdAt) > new Date(a.createdAt) ? s : a), null)

// What a submission's record says happened to it, oldest first, from its own
// timestamps.
export const trailOf = (sub, now = new Date()) => {
  const out = [{ key: 'generated', at: sub.createdAt, by: sub.createdBy }]
  if (sub.generatedAt && new Date(sub.generatedAt) - new Date(sub.createdAt) > 1000)
    out.push({ key: 'regenerated', at: sub.generatedAt })
  if (sub.submittedAt) out.push({ key: 'submitted', at: sub.submittedAt })
  if (sub.acknowledgedAt) out.push({ key: 'ack', at: sub.acknowledgedAt })
  if (sub.status === 'overdue' && sub.dueAt && new Date(sub.dueAt) < now)
    out.push({ key: 'overdue', at: sub.dueAt })
  return out.sort((a, b) => new Date(a.at) - new Date(b.at))
}

// The note under the advance button, by status.
export const advanceNote = status =>
  ['overdue', 'ack', 'submitted'].includes(status) ? status : 'other'

// A legal reference ("Art. 11 · Annex IV"), set as a dense identifier.
export const LEGAL_REF =
  'inline-flex items-center rounded-md bg-emphasis px-2 py-0.5 font-mono text-xs text-muted-color whitespace-normal break-words'
