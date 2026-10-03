import { describe, expect, it } from 'vitest'
import { ROLE_KEYS } from '../../config/projectRoles'
import flow, {
  addHolder,
  applyPlan,
  buildStep,
  dutiesOf,
  offeredRoles,
  rebaseDraft,
  removeHolder,
  roleSet,
  seedDraft,
  toggleDuty,
  toggleMatrixCap,
  toggleRole,
} from './roles'

const DEFAULTS = {
  builder: { setup: ['read'], build: ['read', 'edit', 'request'] },
}

const liveRoles = (holders = {}, matrices = {}) =>
  [...ROLE_KEYS].reverse().map(role => ({
    role,
    implicit: role === 'organisation-owner',
    userIDs: holders[role] || [],
    capabilities: matrices[role] || DEFAULTS[role] || { setup: ['read'] },
    defaults: DEFAULTS[role] || { setup: ['read'] },
  }))

// Echoes the key and its parameters, so assertions read what was asked for.
const t = (key, params) => (params ? `${key}${JSON.stringify(params)}` : key)

const words = {
  roleName: r => `<${r}>`,
  roleBlurb: r => `blurb ${r}`,
  stageName: s => s,
  sectionName: s => s,
  userName: id => `user ${id}`,
  matrixText: caps => Object.keys(caps || {}).join(','),
}

const apply = (draft, patch) => ({ ...draft, ...patch })

describe('flow 1.1 — duties and role set', () => {
  it('opens with the required duties and Personal data ticked', () => {
    const draft = seedDraft(liveRoles())
    expect(dutiesOf(draft)).toEqual([
      'executive',
      'governance',
      'ownership',
      'building',
      'personalData',
    ])
    expect(roleSet(draft)).toEqual([
      'executive-authority',
      'governance-owner',
      'project-owner',
      'builder',
      'data-protection-officer',
    ])
  })

  it('never unticks a required duty or role', () => {
    const draft = seedDraft(liveRoles())
    expect(toggleDuty(draft, 'executive')).toEqual({})
    expect(toggleRole(draft, 'builder')).toEqual({})
  })

  it('leaves the Data Protection Officer out once Personal data is unticked', () => {
    const draft = apply(seedDraft(liveRoles()), toggleDuty(seedDraft(liveRoles()), 'personalData'))
    expect(dutiesOf(draft)).not.toContain('personalData')
    expect(roleSet(draft)).not.toContain('data-protection-officer')
  })

  it('keeps offering a role somebody holds, even without its duty', () => {
    const seeded = seedDraft(liveRoles({ 'data-protection-officer': ['9'] }))
    const draft = apply(seeded, toggleDuty(seeded, 'personalData'))
    expect(offeredRoles(draft)).toContain('data-protection-officer')
  })

  it('drops an optional role from the set when step 2 unticks it', () => {
    const seeded = seedDraft(liveRoles())
    const draft = apply(seeded, toggleRole(seeded, 'data-protection-officer'))
    expect(roleSet(draft)).not.toContain('data-protection-officer')
    expect(roleSet(apply(draft, toggleRole(draft, 'data-protection-officer')))).toContain(
      'data-protection-officer',
    )
  })

  it('never lets organisation owner into the draft', () => {
    const draft = seedDraft(liveRoles({ 'organisation-owner': ['1'] }))
    expect(Object.keys(draft.holders)).not.toContain('organisation-owner')
    expect(roleSet(draft)).not.toContain('organisation-owner')
  })
})

describe('flow 1.1 — apply plan', () => {
  it('plans nothing when nothing changed', () => {
    expect(applyPlan(seedDraft(liveRoles({ builder: ['7'] })))).toEqual([])
  })

  it('adds and removes holders against the live roles', () => {
    let draft = seedDraft(liveRoles({ builder: ['7'] }))
    draft = apply(draft, addHolder(draft, 'builder', '8'))
    draft = apply(draft, removeHolder(draft, 'builder', '7'))
    draft = apply(draft, addHolder(draft, 'project-owner', '7'))
    expect(applyPlan(draft)).toEqual([
      { type: 'add', role: 'project-owner', userID: '7' },
      { type: 'add', role: 'builder', userID: '8' },
      { type: 'remove', role: 'builder', userID: '7' },
    ])
  })

  it('saves a changed map, and resets one put back to its defaults', () => {
    let draft = seedDraft(liveRoles({}, { 'project-owner': { setup: ['read', 'edit'] } }))
    draft = apply(draft, toggleMatrixCap(draft, 'builder', 'build.dataLayer', 'edit'))
    draft = apply(draft, toggleMatrixCap(draft, 'project-owner', 'setup', 'edit'))
    expect(applyPlan(draft)).toEqual([
      { type: 'reset', role: 'project-owner' },
      {
        type: 'update',
        role: 'builder',
        capabilities: {
          setup: ['read'],
          build: ['read', 'edit', 'request'],
          'build.dataLayer': ['read', 'request'],
        },
      },
    ])
  })

  it('leaves a role outside the set alone', () => {
    let draft = seedDraft(liveRoles({ 'data-protection-officer': ['9'] }))
    draft = apply(draft, removeHolder(draft, 'data-protection-officer', '9'))
    draft = apply(draft, toggleRole(draft, 'data-protection-officer'))
    expect(applyPlan(draft)).toEqual([])
  })

  it('reopens on fresh people and matrices but keeps the earlier choices', () => {
    const first = seedDraft(liveRoles())
    const edited = apply(apply(first, toggleDuty(first, 'personalData')), { permRole: 'builder' })
    const again = seedDraft(liveRoles({ builder: ['5'] }), edited)
    expect(again.duties).toEqual([])
    expect(again.permRole).toBe('builder')
    expect(again.holders.builder).toEqual(['5'])
    expect(applyPlan(again)).toEqual([])
  })

  it('measures a partial apply against what is now live', () => {
    let draft = seedDraft(liveRoles())
    draft = apply(draft, addHolder(draft, 'builder', '8'))
    draft = apply(draft, addHolder(draft, 'project-owner', '8'))
    const rebased = rebaseDraft(draft, liveRoles({ 'project-owner': ['8'] }))
    expect(applyPlan(rebased)).toEqual([{ type: 'add', role: 'builder', userID: '8' }])
  })

  it('turns the plan into labelled apply steps that call the store', async () => {
    const calls = []
    const consoleStore = {
      addMember: (p, id, role) => calls.push(['add', id, role]),
      removeMember: (p, id, role) => calls.push(['remove', id, role]),
      updateRole: (p, role) => calls.push(['update', role]),
      resetRole: (p, role) => calls.push(['reset', role]),
    }
    let draft = seedDraft(liveRoles({ builder: ['7'] }))
    draft = apply(draft, addHolder(draft, 'builder', '8'))
    draft = apply(draft, removeHolder(draft, 'builder', '7'))
    draft = apply(draft, toggleMatrixCap(draft, 'builder', 'build', 'grant'))
    const steps = flow.applySteps(draft, { project: {}, consoleStore, t, words })
    expect(steps.map(s => s.label)).toEqual([
      'project.console.copilot.roles.apply.add{"role":"<builder>","name":"user 8"}',
      'project.console.copilot.roles.apply.remove{"role":"<builder>","name":"user 7"}',
      'project.console.copilot.roles.apply.update{"role":"<builder>","name":""}',
    ])
    for (const s of steps) await s.run()
    expect(calls).toEqual([
      ['add', '8', 'builder'],
      ['remove', '7', 'builder'],
      ['update', 'builder'],
    ])
  })

  it('gives every apply step the step that undoes it', async () => {
    const calls = []
    const consoleStore = {
      addMember: (p, id, role) => calls.push(['add', id, role]),
      removeMember: (p, id, role) => calls.push(['remove', id, role]),
      updateRole: (p, role, caps) => calls.push(['update', role, caps]),
      resetRole: (p, role) => calls.push(['reset', role]),
    }
    let draft = seedDraft(liveRoles({ builder: ['7'] }, { 'project-owner': { setup: ['edit'] } }))
    draft = apply(draft, addHolder(draft, 'builder', '8'))
    draft = apply(draft, removeHolder(draft, 'builder', '7'))
    draft = apply(draft, toggleMatrixCap(draft, 'builder', 'build', 'grant'))
    draft = apply(draft, toggleMatrixCap(draft, 'project-owner', 'setup', 'read'))
    const steps = flow.applySteps(draft, { project: {}, consoleStore, t, words })
    for (const s of [...steps].reverse()) await s.undo()
    expect(calls).toEqual([
      ['reset', 'builder'],
      ['update', 'project-owner', { setup: ['edit'] }],
      ['add', '7', 'builder'],
      ['remove', '8', 'builder'],
    ])
  })
})

describe('flow 1.1 — steps', () => {
  const build = (n, draft, sets = []) =>
    buildStep(n, { draft, set: patch => sets.push(patch), t, words })

  it('offers the five duties, the required four locked', () => {
    const step = build(1, seedDraft(liveRoles()))
    expect(step.kind).toBe('cards')
    expect(step.props.cards.map(c => [c.key, c.locked, c.on])).toEqual([
      ['executive', true, true],
      ['governance', true, true],
      ['ownership', true, true],
      ['building', true, true],
      ['personalData', false, true],
    ])
    expect(step.why.plain).toHaveLength(2)
    expect(step.why.technical).toHaveLength(1)
  })

  it('lists people per role in the set, with the summary note', () => {
    const step = build(3, seedDraft(liveRoles({ builder: ['7'] })))
    expect(step.kind).toBe('roleAssign')
    expect(step.props.roles.map(r => r.role)).toEqual([
      'executive-authority',
      'governance-owner',
      'project-owner',
      'builder',
      'data-protection-officer',
    ])
    expect(step.props.note).toContain('people.gap')
    expect(step.props.note).toContain('<executive-authority>, <governance-owner>, <project-owner>')
    expect(step.props.note).toContain('people.alsoEmpty')
  })

  it('reports every role held once each one has somebody', () => {
    const holders = Object.fromEntries(ROLE_KEYS.map(r => [r, ['1']]))
    expect(build(3, seedDraft(liveRoles(holders))).props.note).toBe(
      'project.console.copilot.roles.people.allHeld',
    )
  })

  it('tabs the matrix per role and counts its areas', () => {
    const sets = []
    const step = build(4, seedDraft(liveRoles()), sets)
    expect(step.kind).toBe('permMatrix')
    expect(step.props.current).toBe('executive-authority')
    expect(step.props.tabs.find(tab => tab.key === 'builder').areas).toBe(2)
    expect(step.props.rows.map(r => r.area)).toEqual([
      'setup',
      'context',
      'build',
      'govern',
      'manage',
      'comply',
    ])
    step.on.toggle('setup', 'edit')
    expect(sets[0].matrices['executive-authority'].setup).toEqual(['read', 'edit'])
  })

  it('reviews duties, the set, holders and what each role may do, each with its step', () => {
    let draft = seedDraft(liveRoles({ builder: ['7'] }))
    draft = apply(draft, toggleDuty(draft, 'personalData'))
    const rows = build(5, draft).props.rows
    expect(rows.map(r => r.step)).toEqual([1, 1, 2, 3, 3, 3, 3, 4, 4, 4, 4])
    expect(rows[1].value).toBe('project.console.copilot.roles.review.none')
    expect(rows.find(r => r.key === 'holders-builder').value).toBe('user 7')
    expect(rows.find(r => r.key === 'holders-governance-owner').value).toBe(
      'project.console.copilot.roles.review.nobodyRequired',
    )
    expect(rows.find(r => r.key === 'holders-governance-owner').warn).toBe(true)
    expect(rows.find(r => r.key === 'holders-builder').warn).toBeFalsy()
    expect(rows.filter(r => r.key?.startsWith('may-'))).toHaveLength(4)
  })
})

describe('flow 1.1 — availability', () => {
  it('is offered to member managers on an editable version only', () => {
    expect(flow.available({ project: { canManageMembers: true }, editable: true })).toBe(true)
    expect(flow.available({ project: { canManageMembers: true }, editable: false })).toBe(false)
    expect(flow.available({ project: { canManageMembers: false }, editable: true })).toBe(false)
  })
})
