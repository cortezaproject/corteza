import { resourceKind } from '@planetcrust/human-vue'
import { STAGES } from './stages'

// Project roles, in the order they are listed. Organisation Owner is held by
// the system's super administrators and is never assigned on a project.
export const ROLE_KEYS = [
  'organisation-owner',
  'project-owner',
  'builder',
  'governance-owner',
  'executive-authority',
  'data-protection-officer',
]

// Each role's icon and hue on its card; a role this list does not know keeps
// the generic look.
const ROLE_LOOK = {
  'organisation-owner': { icon: 'pi pi-building-columns', hue: 'slate' },
  'project-owner': { icon: 'pi pi-crown', hue: 'orange' },
  builder: { icon: 'pi pi-hammer', hue: 'blue' },
  'governance-owner': { icon: 'pi pi-eye', hue: 'teal' },
  'executive-authority': { icon: 'pi pi-briefcase', hue: 'indigo' },
  'data-protection-officer': { icon: 'pi pi-user-edit', hue: 'rose' },
}

const ROLE = resourceKind('system:role')

export const roleLook = role => ROLE_LOOK[role] || { icon: ROLE.icon, hue: ROLE.hue }

export const roleLabelKey = role => `project.roles.${role}.label`
export const roleBlurbKey = role => `project.roles.${role}.blurb`

// Capabilities in canonical order, with their short forms.
export const CAPS = ['read', 'edit', 'request', 'grant']
export const CAP_ABBR = { read: 'R', edit: 'E', request: 'RA', grant: 'GA' }
export const CAP_ICON = {
  read: 'pi pi-eye',
  edit: 'pi pi-pencil',
  request: 'pi pi-send',
  grant: 'pi pi-verified',
}
export const capLabelKey = cap => `project.console.roles.caps.${cap}`

// Areas a capability applies to: the six stages, and any of their sections
// as "<stage>.<section>". A section with no entry inherits its stage.
export const STAGE_KEYS = STAGES.map(s => s.key)

export const sectionArea = (stage, section) => `${stage}.${section}`

export const sectionsOf = stage =>
  STAGES.find(s => s.key === stage)
    ?.sections.filter(s => !s.view)
    .map(s => s.key) || []

export const isSectionArea = area => String(area).includes('.')

export const stageOfArea = area => String(area).split('.')[0]

export const sortCaps = caps => CAPS.filter(c => (caps || []).includes(c))

// The sections each register is shown in, as the server's
// ProjectResourceSections: read on one of them shows it.
export const REGISTER_SECTIONS = {
  policies: ['context.policies'],
  sensitiveData: ['context.sensitiveData', 'govern.sensitiveData'],
  riskScenarios: ['context.riskScenarios', 'govern.riskScenarios'],
  aiSystems: ['govern.aiSystems'],
  dpia: ['govern.dpia'],
  knowledgeRegister: ['govern.knowledgeBases'],
  agents: ['build.agents'],
  chatbots: ['build.chatbots'],
  externalForms: ['build.externalForms'],
  pwa: ['build.pwa'],
  cdns: ['setup.cdn'],
  knowledgeBases: ['build.agents', 'govern.knowledgeBases'],
  connections: ['build.connections', 'setup.connections'],
  endUserRoles: ['build.roles', 'build.users', 'build.permissions'],
  automations: ['build.automations'],
  gates: ['setup.gates'],
}

// Edit and grant include read: a role changes or signs only what it can see.
const INCLUDE_READ = ['edit', 'grant']

// Whether `caps` holds `cap`, read included by edit and grant.
export const holdsCap = (caps, cap) =>
  (caps || []).includes(cap) || (cap === 'read' && INCLUDE_READ.some(c => (caps || []).includes(c)))

// `caps` with `cap` given or taken, keeping read with edit and grant: giving
// either gives read, taking read takes both.
const withCap = (caps, cap, on) => {
  let next = (caps || []).filter(c => c !== cap)
  if (on) next.push(cap, ...(INCLUDE_READ.includes(cap) ? ['read'] : []))
  else if (cap === 'read') next = next.filter(c => !INCLUDE_READ.includes(c))
  return sortCaps(next)
}

// Rows in the fixed order; roles the server does not know yet are left out,
// ones this list does not know are dropped.
export const orderRoles = list =>
  ROLE_KEYS.map(key => (list || []).find(r => r.role === key)).filter(Boolean)

// Section keys of a stage that carry their own rule.
export const overridesOf = (capabilities, stage) =>
  sectionsOf(stage).filter(s => Object.hasOwn(capabilities || {}, sectionArea(stage, s)))

// What a section may do, and whether that is its own rule or the stage's.
export const sectionCaps = (capabilities, stage, section) => {
  const key = sectionArea(stage, section)
  const own = Object.hasOwn(capabilities || {}, key)
  return { caps: sortCaps(own ? capabilities[key] : capabilities?.[stage]), own }
}

// Capabilities of any area, resolving a section through its stage.
export const areaCaps = (capabilities, area) =>
  isSectionArea(area)
    ? sectionCaps(capabilities, stageOfArea(area), area.split('.')[1])
    : { caps: sortCaps(capabilities?.[area]), own: true }

// Whether a role may do `cap` somewhere on `stage`, through the stage or a
// section's own rule; an empty `cap` asks for any capability, an empty
// `stage` for anywhere. Organisation Owner may do everything.
export const roleCan = (role, cap, stage) => {
  if (!cap && !stage) return true
  if (role.role === 'organisation-owner') return true
  return Object.entries(role.capabilities || {})
    .filter(([area]) => !stage || stageOfArea(area) === stage)
    .some(([, held]) => (cap ? (held || []).includes(cap) : (held || []).length > 0))
}

// Whether the user holds any of the roles.
const holdsRole = (roles, userID) =>
  (roles || []).some(r => (r.userIDs || []).map(String).includes(String(userID)))

// Whether the user holds `cap` on `area` through any of their roles; holding
// Organisation Owner allows everything. The matrix governs the project's
// members only: once the roles have arrived, someone holding none of them
// edits what the server lets them change on `project` (its canUpdateProject).
export const userCan = (roles, userID, area, cap, project = null) => {
  if (project && cap === 'edit' && roles?.length && !holdsRole(roles, userID)) {
    return !!project.canUpdateProject
  }
  return (roles || []).some(
    r =>
      (r.userIDs || []).map(String).includes(String(userID)) &&
      (r.role === 'organisation-owner' || holdsCap(areaCaps(r.capabilities, area).caps, cap)),
  )
}

// Whether the user reads `area` by the matrix. The matrix governs the
// project's members only: someone holding none of the roles, like anyone
// before the roles arrive, is the server's to answer.
export const userReads = (roles, userID, area) =>
  !holdsRole(roles, userID) || userCan(roles, userID, area, 'read')

// Whether the user edits one of `areas` by the matrix or may update
// `project`, member or not: the rule of the sections whose server check
// accepts either, End users, the privacy notice and Custom apps.
export const userEditsOrUpdates = (roles, userID, areas, project) =>
  !!project?.canUpdateProject || areas.some(area => userCan(roles, userID, area, 'edit', project))

// The chip of a stage on a role row: abbreviations in canonical order, Full
// when all four, None when the stage grants nothing; the tone follows the
// strongest capability and `overrides` counts sections with their own rule.
export const stageChip = (capabilities, stage) => {
  const caps = sortCaps(capabilities?.[stage])
  const tone = caps.includes('grant') ? 'purple' : caps.includes('edit') ? 'blue' : 'grey'
  return {
    caps,
    abbr: caps.map(c => CAP_ABBR[c]),
    full: caps.length === CAPS.length,
    none: caps.length === 0,
    tone,
    overrides: overridesOf(capabilities, stage).length,
  }
}

// Joins capability names for a sentence; `none` when there are none.
export const listCaps = (caps, label, none) =>
  caps.length ? sortCaps(caps).map(label).join(', ') : none

// Lines of a stage chip's tooltip: the stage, then each section with its own
// rule.
export const stageLines = (capabilities, stage) => [
  { area: stage, caps: sortCaps(capabilities?.[stage]) },
  ...overridesOf(capabilities, stage).map(section => ({
    area: sectionArea(stage, section),
    section,
    caps: sortCaps(capabilities[sectionArea(stage, section)]),
  })),
]

// Toggles one capability, keeping read with edit and grant. A section that
// inherits gets its own rule: the inherited list with that capability toggled.
export const toggleCap = (capabilities, area, cap) => {
  const current = areaCaps(capabilities, area).caps
  return { ...(capabilities || {}), [area]: withCap(current, cap, !current.includes(cap)) }
}

// Whether every stage, and every section with its own rule, holds `cap`.
export const capEverywhere = (capabilities, cap) =>
  Object.keys(capabilities || {}).length > 0 &&
  STAGE_KEYS.every(stage =>
    [stage, ...overridesOf(capabilities, stage).map(s => sectionArea(stage, s))].every(area =>
      areaCaps(capabilities, area).caps.includes(cap),
    ),
  )

// Gives `cap` to, or takes it from, every stage and every section with its
// own rule, keeping read with edit and grant.
export const setCapEverywhere = (capabilities, cap, on) => {
  const next = { ...(capabilities || {}) }
  STAGE_KEYS.forEach(stage => {
    ;[stage, ...overridesOf(capabilities, stage).map(s => sectionArea(stage, s))].forEach(area => {
      next[area] = withCap(areaCaps(capabilities, area).caps, cap, on)
    })
  })
  return next
}

// Drops a section's own rule so it inherits its stage again.
export const resetSection = (capabilities, area) => {
  const next = { ...(capabilities || {}) }
  delete next[area]
  return next
}

// Sections of a stage and how many carry their own rule.
export const stageSummary = (capabilities, stage) => ({
  total: sectionsOf(stage).length,
  own: overridesOf(capabilities, stage).length,
})

// Capabilities as a save compares them: areas and their caps in order.
export const capabilityKey = capabilities =>
  JSON.stringify(
    Object.keys(capabilities || {})
      .sort()
      .map(k => [k, sortCaps(capabilities[k])]),
  )

export const sameCapabilities = (a, b) => capabilityKey(a) === capabilityKey(b)

// People assigned on the project; the implicit role's holders are not counted.
export const holderCount = roles =>
  new Set((roles || []).filter(r => !r.implicit).flatMap(r => r.userIDs || [])).size

// Member rows (one per user and role) grouped per user, roles in the fixed
// order.
export const groupMembers = rows => {
  const out = new Map()
  for (const r of rows || []) {
    const id = String(r.userID)
    const entry = out.get(id) || { userID: id, roles: [] }
    if (r.role && !entry.roles.includes(r.role)) entry.roles.push(r.role)
    out.set(id, entry)
  }
  return [...out.values()].map(e => ({ ...e, roles: sortRoles(e.roles) }))
}

export const sortRoles = roles =>
  [...roles].sort((a, b) => rank(a) - rank(b) || String(a).localeCompare(String(b)))

const rank = role => {
  const i = ROLE_KEYS.indexOf(role)
  return i < 0 ? ROLE_KEYS.length : i
}

export const initials = name =>
  String(name || '')
    .split(/\s+/)
    .filter(Boolean)
    .map(p => p[0])
    .join('')
    .slice(0, 2)
    .toUpperCase()
