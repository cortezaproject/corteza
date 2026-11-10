import { areaCaps, roleCan, sectionsOf, STAGE_KEYS } from './projectRoles'

// Approval gates: which stages of a version, and which sections of a stage,
// need sign-off before it can be published, and who signs each; a gate key is
// a stage or "<stage>.<section>". The server owns the rules; these mirror them
// so the companion can show a gate set before it is saved.

export const REQUIRED_GATE = 'comply'

// The roles appropriate to each stage, and to the sections that name their
// own; any other section is signed by its stage's.
const SIGNATORIES = {
  'build.dataLayer': ['data-protection-officer'],
  'build.agents': ['governance-owner'],
  'context.policies': ['executive-authority'],
  setup: ['executive-authority', 'governance-owner'],
  context: ['governance-owner', 'data-protection-officer'],
  build: ['governance-owner'],
  govern: ['governance-owner', 'executive-authority'],
  manage: ['governance-owner'],
  comply: ['executive-authority', 'governance-owner', 'data-protection-officer'],
}

// Regimes: a preset gate set each.
// The sections whose risk is concentrated enough to suggest a gate of their
// own: personal-data fields, agent activation and policy changes.
export const SUGGESTED_SECTION_GATES = ['build.dataLayer', 'build.agents', 'context.policies']

export const REGIMES = [
  { key: 'publication', keys: [REQUIRED_GATE] },
  { key: 'category', keys: [...STAGE_KEYS] },
  { key: 'segregated', keys: [...STAGE_KEYS, ...SUGGESTED_SECTION_GATES] },
]

export const DEFAULT_REGIME = 'category'

export const QUORUMS = ['all', 'two', 'one']
export const EVIDENCE = ['required', 'optional', 'none']
export const LAPSES = ['change', '90d', 'never']

export const DEFAULT_SETTINGS = {
  keys: [...STAGE_KEYS],
  signatory: '',
  quorum: 'all',
  requester: '',
  evidence: 'required',
  lapse: 'change',
}

export const stageOfGate = key => String(key).split('.')[0]

// The section a gate is on, empty for a stage's own gate.
export const sectionOfGate = key => String(key).split('.')[1] || ''

// Where a gate is signed: a stage's in that stage's Sign-off, a section's on
// the section itself. `projectId` is the version the gate is on.
export const gateRoute = (projectId, key) => ({
  name: 'project.stage',
  params: {
    projectId: String(projectId),
    stage: stageOfGate(key),
    section: sectionOfGate(key) || 'signoff',
  },
})

// Keys deduplicated, comply added, in console order: each stage, then the
// sections inside it.
export const orderGateKeys = keys => {
  const set = new Set([...(keys || []), REQUIRED_GATE])
  return STAGE_KEYS.flatMap(stage => [
    stage,
    ...sectionsOf(stage).map(s => `${stage}.${s}`),
  ]).filter(key => set.has(key))
}

export const signatoriesOf = (key, settings) =>
  settings?.signatory
    ? [settings.signatory]
    : [...(SIGNATORIES[key] || SIGNATORIES[stageOfGate(key)] || [])]

export const neededOf = (count, quorum) =>
  quorum === 'one' ? Math.min(1, count) : quorum === 'two' ? Math.min(2, count) : count

// The regime a gate set reads as, so the companion opens where the project is:
// any section gated reads as segregated.
export const regimeOf = keys => {
  const ordered = orderGateKeys(keys)
  if (ordered.some(sectionOfGate)) return 'segregated'
  return ordered.length <= 1 ? 'publication' : 'category'
}

// A gate's state as a pill tone and icon.
export const GATE_STATE_TONE = {
  'not-requested': 'neutral',
  awaiting: 'governance',
  signed: 'live',
  'sent-back': 'blocked',
  lapsed: 'blocked',
}

export const GATE_STATE_ICON = {
  'not-requested': 'pi pi-flag',
  awaiting: 'pi pi-clock',
  signed: 'pi pi-check-circle',
  'sent-back': 'pi pi-reply',
  lapsed: 'pi pi-history',
}

// The roles that may raise requests: the one named, else every role with
// Request approval somewhere.
export const requesterRoles = (settings, roles) =>
  settings?.requester
    ? [settings.requester]
    : (roles || []).filter(r => !r.implicit && roleCan(r, 'request', '')).map(r => r.role)

// Whether a role has Grant approval on a gate's stage.
const grants = (role, key) =>
  role?.role === 'organisation-owner' || areaCaps(role?.capabilities, key).caps.includes('grant')

const holderIDs = (roles, role) => (roles || []).find(r => r.role === role)?.userIDs || []

// What a gate set leaves open, against the roles as they stand: requesters
// who also sign, signing roles nobody holds, and signatories without Grant
// approval on the area they sign.
export const gateChecks = (settings, roles) => {
  const keys = orderGateKeys(settings?.keys)
  const requesters = requesterRoles(settings, roles)
  const signing = [...new Set(keys.flatMap(k => signatoriesOf(k, settings)))]

  const overlap = signing.filter(r => requesters.includes(r))
  const unheld = signing.filter(r => !holderIDs(roles, r).length)
  const noGrant = keys.flatMap(key =>
    signatoriesOf(key, settings)
      .filter(role => {
        const r = (roles || []).find(x => x.role === role)
        return !r || !grants(r, key)
      })
      .map(role => ({ role, key })),
  )

  return { overlap, unheld, noGrant, conformity: signatoriesOf(REQUIRED_GATE, settings) }
}

// Whether `userID` may sign the open request `request` on gate `gate` now:
// not its requester, holding a signatory role not yet on it with Grant
// approval on the gate's area. Organisation owners hold every role.
export const canSign = ({ gate, request, roles, userID }) => {
  if (!request || request.status !== 'open' || String(request.requestedBy) === String(userID)) {
    return false
  }
  const signed = (request.signatures || []).map(s => s.role)
  const owner = holderIDs(roles, 'organisation-owner').includes(String(userID))
  return (gate?.signatories || []).some(role => {
    if (signed.includes(role)) return false
    if (owner) return true
    const r = (roles || []).find(x => x.role === role)
    return !!r && r.userIDs.includes(String(userID)) && grants(r, gate.key)
  })
}

// Whether `userID` may raise a request under these settings.
export const canRaise = ({ settings, roles, userID }) => {
  const id = String(userID)
  if (holderIDs(roles, 'organisation-owner').includes(id)) return true
  return requesterRoles(settings, roles).some(role => holderIDs(roles, role).includes(id))
}

// Which gate state draws attention first when a stage holds several.
const ATTENTION = ['sent-back', 'lapsed', 'not-requested', 'awaiting', 'signed']

// The standing of every gate in `stage`, its own and its sections': the one
// that most needs attention, signed only once all are; 'none' while it
// carries no gate.
export const stageGateState = (gates, stage) => {
  const states = (gates || []).filter(g => stageOfGate(g.key) === stage).map(g => g.state)
  return ATTENTION.find(s => states.includes(s)) || 'none'
}

// Each stage's gate standing; see stageGateState.
export const stageSignoff = gates =>
  Object.fromEntries(STAGE_KEYS.map(stage => [stage, stageGateState(gates, stage)]))

// The stepper circle of a stage state: its icon, or the stage's own when
// nothing has happened on it yet.
export const STEP_ICON = {
  signed: 'pi pi-check',
  awaiting: 'pi pi-clock',
  'sent-back': 'pi pi-reply',
  lapsed: 'pi pi-history',
}
