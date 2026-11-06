// The Compliance dashboard: one project's Comply records under every regime
// the viewer reads, read the way the Service Desk's Compliance mode shows
// them. Everything here is a pure function of the records already listed.
import { HUES } from '@planetcrust/human-vue'
import { ATTENTION, REGIMES } from './comply'

// Each regime the dashboard shows, in its order, in its own hue.
export const DASHBOARD_REGIMES = [
  { ...REGIMES.euAiAct, hue: 'blue' },
  { ...REGIMES.iso42001, hue: 'teal' },
  { ...REGIMES.uk, hue: 'red' },
  { ...REGIMES.gdpr, hue: 'purple' },
]

// A regime's ring, outermost status first: what the regulator has, what is
// with them, what is in review, what is drafted, what is late. Drafted is a
// pale neutral, so the coloured parts read as progress.
export const RING_PARTS = [
  { key: 'ack', statuses: ['ack'], color: HUES.green.stroke },
  { key: 'submitted', statuses: ['submitted'], color: HUES.blue.stroke },
  { key: 'review', statuses: ['review'], color: HUES.amber.stroke },
  { key: 'drafted', statuses: ['auto', 'draft'], color: '#c3c8ce' },
  { key: 'overdue', statuses: ['overdue'], color: HUES.rose.stroke },
]

const EMPTY_RING = 'var(--p-content-border-color, #e5e7eb) 0deg 360deg'

// Each ring part a regime's records fill, with how many.
export const ringParts = subs =>
  RING_PARTS.map(p => ({
    ...p,
    count: subs.filter(s => p.statuses.includes(s.status)).length,
  })).filter(p => p.count > 0)

// The ring's conic-gradient stops: each part its share of the circle.
export const ringStops = subs => {
  const total = subs.length
  if (!total) return EMPTY_RING
  let at = 0
  return ringParts(subs)
    .map(p => {
      const from = (at / total) * 360
      at += p.count
      const to = (at / total) * 360
      return `${p.color} ${from.toFixed(1)}deg ${to.toFixed(1)}deg`
    })
    .join(', ')
}

// Records a person still owes work on.
export const todoCount = subs => subs.filter(s => ATTENTION.includes(s.status)).length

// A record's items, those sourced from the project or written and accepted,
// and those still needing a person.
export const coverOf = s => {
  const total = Number(s.coverage?.total) || 0
  const filled = Math.min(total, Number(s.coverage?.filled) || 0)
  return {
    total,
    filled,
    gaps: total - filled,
    pct: total ? Math.round((filled / total) * 100) : 100,
  }
}

// Records, items sourced and items needing a person, across `subs`.
export const totalsOf = subs =>
  subs.reduce(
    (acc, s) => {
      const c = coverOf(s)
      acc.records++
      acc.items += c.total
      acc.sourced += c.filled
      acc.human += c.gaps
      return acc
    },
    { records: 0, items: 0, sourced: 0, human: 0 },
  )

const when = v => {
  const t = Date.parse(String(v || ''))
  return Number.isNaN(t) ? null : t
}

// Statuses whose deadline is still the project's to meet.
const OWED = ['auto', 'draft', 'review']

// The records with a deadline: those past it first, longest overdue first,
// then those still owed, soonest first.
export const deadlinesOf = (subs, now = Date.now()) => {
  const overdue = subs
    .filter(s => s.status === 'overdue')
    .sort((a, b) => (when(a.dueAt) ?? 0) - (when(b.dueAt) ?? 0))
  const upcoming = subs
    .filter(s => OWED.includes(s.status) && when(s.dueAt) !== null && when(s.dueAt) >= now)
    .sort((a, b) => when(a.dueAt) - when(b.dueAt))
  return [...overdue, ...upcoming]
}

// The records with items only a person can write, the most first.
export const gapsOf = subs =>
  subs.filter(s => coverOf(s).gaps > 0).sort((a, b) => coverOf(b).gaps - coverOf(a).gaps)

// What happened to the records, newest first: each generated, by whom, and
// each sent to and acknowledged by the regulator.
export const activityOf = (subs, limit = 6) =>
  subs
    .flatMap(s => [
      { kind: 'generated', at: s.createdAt, actorID: s.createdBy, sub: s },
      { kind: 'submitted', at: s.submittedAt, actorID: '', sub: s },
      { kind: 'ack', at: s.acknowledgedAt, actorID: '', sub: s },
    ])
    .filter(e => when(e.at) !== null)
    .sort((a, b) => when(b.at) - when(a.at))
    .slice(0, limit)

// The dashboard's menu, in the Service Desk's grouped shape.
export const COMPLIANCE_GROUPS = [
  { key: 'compliance' },
  { key: 'regimes', labelKey: 'project.console.compliance.groups.regimes' },
  { key: 'insights', labelKey: 'project.console.compliance.groups.insights' },
]

export const COMPLIANCE = {
  key: 'compliance',
  labelKey: 'project.console.compliance.title',
  icon: 'pi pi-list-check',
  hue: 'blue',
  nav: 'groups',
  groups: COMPLIANCE_GROUPS,
  sections: [
    {
      key: 'overview',
      group: 'compliance',
      labelKey: 'project.console.compliance.sections.overview',
      paneKey: 'project.console.compliance.sections.overviewPane',
      icon: 'pi pi-objects-column',
      hue: 'blue',
    },
    ...DASHBOARD_REGIMES.map(r => ({
      key: r.key,
      group: 'regimes',
      labelKey: `project.console.sections.${r.key}`,
      icon: r.icon,
      hue: r.hue,
      regime: r,
    })),
    {
      key: 'deadlines',
      group: 'insights',
      labelKey: 'project.console.compliance.sections.deadlines',
      icon: 'pi pi-calendar-clock',
      hue: 'rose',
    },
    {
      key: 'gaps',
      group: 'insights',
      labelKey: 'project.console.compliance.sections.gaps',
      icon: 'pi pi-file-edit',
      hue: 'amber',
    },
  ],
}

export const complianceSection = key => COMPLIANCE.sections.find(s => s.key === key) || null

// The Service Desk's two modes, and the one used last on this browser.
export const DESK_MODES = ['service', 'compliance']
const MODE_KEY = 'human.desk.mode'

const storage = () => {
  try {
    return window.localStorage
  } catch {
    return null
  }
}

export const rememberedDeskMode = () => {
  const v = storage()?.getItem(MODE_KEY)
  return DESK_MODES.includes(v) ? v : 'service'
}

export const rememberDeskMode = mode => {
  if (!DESK_MODES.includes(mode)) return
  try {
    storage()?.setItem(MODE_KEY, mode)
  } catch {
    // A browser that keeps nothing opens on the Service desk.
  }
}
