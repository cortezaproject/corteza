import { describe, expect, it } from 'vitest'
import {
  groupMembers,
  holderCount,
  listCaps,
  orderRoles,
  resetSection,
  roleCan,
  capEverywhere,
  setCapEverywhere,
  ROLE_KEYS,
  roleLook,
  sameCapabilities,
  sectionCaps,
  sectionsOf,
  stageChip,
  stageLines,
  stageSummary,
  toggleCap,
  userCan,
  userEditsOrUpdates,
  userReads,
} from './projectRoles'

const BUILDER = {
  setup: ['read'],
  context: ['request', 'read', 'edit'],
  build: ['read', 'edit', 'request'],
  govern: ['read'],
  manage: ['read'],
  comply: ['read'],
}

describe('roles', () => {
  it('lists the six roles in the fixed order and drops unknown ones', () => {
    expect(ROLE_KEYS).toHaveLength(6)
    const rows = orderRoles([
      { role: 'builder' },
      { role: 'end-user' },
      { role: 'organisation-owner' },
      { role: 'project-owner' },
    ])
    expect(rows.map(r => r.role)).toEqual(['organisation-owner', 'project-owner', 'builder'])
  })
})

describe('stage chip', () => {
  it('abbreviates in canonical order, whatever order the server sends', () => {
    const chip = stageChip(BUILDER, 'context')
    expect(chip.abbr).toEqual(['R', 'E', 'RA'])
    expect(chip.full).toBe(false)
    expect(chip.none).toBe(false)
  })

  it('reads Full when all four are held', () => {
    expect(stageChip({ setup: ['grant', 'read', 'request', 'edit'] }, 'setup').full).toBe(true)
    expect(stageChip({ setup: ['read', 'edit', 'request'] }, 'setup').full).toBe(false)
  })

  it('reads None with the override count when only sections carry rules', () => {
    const chip = stageChip({ build: [], 'build.dataLayer': ['read'], 'build.pages': [] }, 'build')
    expect(chip.none).toBe(true)
    expect(chip.overrides).toBe(2)
    expect(stageChip({}, 'build')).toMatchObject({ none: true, overrides: 0 })
  })

  it('is purple with grant, blue with edit, grey otherwise', () => {
    expect(stageChip({ govern: ['read', 'grant'] }, 'govern').tone).toBe('purple')
    expect(stageChip({ govern: ['read', 'edit', 'grant'] }, 'govern').tone).toBe('purple')
    expect(stageChip({ govern: ['read', 'edit'] }, 'govern').tone).toBe('blue')
    expect(stageChip({ govern: ['read', 'request'] }, 'govern').tone).toBe('grey')
    expect(stageChip({}, 'govern').tone).toBe('grey')
  })

  // Only sections of that stage count; a key of another stage or one the
  // stage does not have is ignored.
  it('counts only its own stage sections as overrides', () => {
    const caps = { build: ['read'], 'build.dataLayer': ['edit'], 'setup.members': ['read'] }
    expect(stageChip(caps, 'build').overrides).toBe(1)
    expect(stageChip(caps, 'setup').overrides).toBe(1)
    expect(stageChip({ 'build.nope': ['read'] }, 'build').overrides).toBe(0)
  })

  it('lists the stage then each own rule in its tooltip', () => {
    const caps = { build: ['edit', 'read'], 'build.pages': ['read'] }
    expect(stageLines(caps, 'build')).toEqual([
      { area: 'build', caps: ['read', 'edit'] },
      { area: 'build.pages', section: 'pages', caps: ['read'] },
    ])
    expect(listCaps(['grant', 'read'], c => c.toUpperCase(), '-')).toBe('READ, GRANT')
    expect(listCaps([], c => c, 'nothing')).toBe('nothing')
  })
})

describe('section rules', () => {
  it('inherits the stage until it has its own rule', () => {
    expect(sectionCaps(BUILDER, 'build', 'dataLayer')).toEqual({
      caps: ['read', 'edit', 'request'],
      own: false,
    })
    // An empty own rule is still its own rule: that section may do nothing.
    expect(sectionCaps({ ...BUILDER, 'build.dataLayer': [] }, 'build', 'dataLayer')).toEqual({
      caps: [],
      own: true,
    })
  })

  it('toggling an inheriting section creates its own rule from the inherited list', () => {
    const next = toggleCap(BUILDER, 'build.dataLayer', 'edit')
    expect(next['build.dataLayer']).toEqual(['read', 'request'])
    expect(next.build).toEqual(['read', 'edit', 'request'])
    expect(BUILDER['build.dataLayer']).toBeUndefined()

    const added = toggleCap(BUILDER, 'build.pages', 'grant')
    expect(added['build.pages']).toEqual(['read', 'edit', 'request', 'grant'])
  })

  it('keeps read with edit and grant', () => {
    const own = { ...BUILDER, 'govern.dpia': [] }
    expect(toggleCap(own, 'govern.dpia', 'edit')['govern.dpia']).toEqual(['read', 'edit'])
    expect(toggleCap(own, 'govern.dpia', 'grant')['govern.dpia']).toEqual(['read', 'grant'])
    const full = { ...BUILDER, 'govern.dpia': ['read', 'edit', 'request', 'grant'] }
    expect(toggleCap(full, 'govern.dpia', 'read')['govern.dpia']).toEqual(['request'])
    expect(toggleCap(full, 'govern.dpia', 'edit')['govern.dpia']).toEqual([
      'read',
      'request',
      'grant',
    ])
  })

  it('toggling an own rule or a stage changes that list only', () => {
    const own = { ...BUILDER, 'build.pages': ['read'] }
    expect(toggleCap(own, 'build.pages', 'read')['build.pages']).toEqual([])
    const stage = toggleCap(own, 'build', 'grant')
    expect(stage.build).toEqual(['read', 'edit', 'request', 'grant'])
    expect(stage['build.pages']).toEqual(['read'])
  })

  it('reset deletes the section key so it inherits again', () => {
    const own = { ...BUILDER, 'build.pages': ['read'] }
    const next = resetSection(own, 'build.pages')
    expect(Object.hasOwn(next, 'build.pages')).toBe(false)
    expect(sectionCaps(next, 'build', 'pages').own).toBe(false)
    expect(own['build.pages']).toEqual(['read'])
  })

  it('summarises how many sections carry their own rule', () => {
    expect(stageSummary(BUILDER, 'build')).toEqual({ total: sectionsOf('build').length, own: 0 })
    expect(stageSummary({ 'build.pages': [], 'build.agents': ['read'] }, 'build').own).toBe(2)
  })
})

describe('change detection and members', () => {
  it('compares capability maps regardless of order', () => {
    expect(sameCapabilities({ a: ['edit', 'read'], b: [] }, { b: [], a: ['read', 'edit'] })).toBe(
      true,
    )
    expect(sameCapabilities({ a: ['read'] }, { a: ['read'], 'a.x': ['read'] })).toBe(false)
    expect(sameCapabilities({ a: ['read'] }, { a: ['edit'] })).toBe(false)
  })

  it('counts distinct assigned holders across roles, not the implicit ones', () => {
    expect(
      holderCount([
        { userIDs: ['1', '2'] },
        { userIDs: ['2', '3'] },
        {},
        { implicit: true, userIDs: ['9'] },
      ]),
    ).toBe(3)
  })

  it('groups member rows per user with roles in the fixed order', () => {
    expect(
      groupMembers([
        { userID: 1, role: 'builder' },
        { userID: '2', role: 'project-owner' },
        { userID: '1', role: 'project-owner' },
        { userID: '1', role: 'builder' },
      ]),
    ).toEqual([
      { userID: '1', roles: ['project-owner', 'builder'] },
      { userID: '2', roles: ['project-owner'] },
    ])
  })
})

describe('roleLook', () => {
  it('gives every role its own icon and hue', () => {
    const looks = ROLE_KEYS.map(roleLook)
    expect(new Set(looks.map(l => l.icon)).size).toBe(ROLE_KEYS.length)
    expect(new Set(looks.map(l => l.hue)).size).toBe(ROLE_KEYS.length)
  })

  it('falls back to the generic look for a role it does not know', () => {
    expect(roleLook('someone-new')).toEqual({ icon: 'pi pi-id-card', hue: 'fuchsia' })
  })
})

describe('userCan', () => {
  const roles = [
    { role: 'organisation-owner', capabilities: {}, userIDs: ['1'] },
    { role: 'project-owner', capabilities: { setup: ['read', 'edit'] }, userIDs: ['2'] },
    {
      role: 'builder',
      capabilities: { ...BUILDER, 'setup.connections': [] },
      userIDs: ['3', '2'],
    },
  ]

  it('allows through any held role, a section inheriting its stage', () => {
    expect(userCan(roles, '2', 'setup.connections', 'edit')).toBe(true)
    expect(userCan(roles, '3', 'build.connections', 'edit')).toBe(true)
  })

  it("follows a section's own rule over its stage", () => {
    expect(userCan(roles, '3', 'setup.connections', 'read')).toBe(false)
    expect(userCan(roles, '3', 'setup.members', 'read')).toBe(true)
  })

  it('allows an Organisation Owner everything and a non-holder nothing', () => {
    expect(userCan(roles, '1', 'setup.connections', 'edit')).toBe(true)
    expect(userCan(roles, '9', 'setup', 'read')).toBe(false)
    expect(userCan(undefined, '2', 'setup', 'read')).toBe(false)
  })

  it('lets someone holding none of the roles edit as the server lets them change the project', () => {
    expect(userCan(roles, '9', 'setup.connections', 'edit', { canUpdateProject: true })).toBe(true)
    expect(userCan(roles, '9', 'setup.connections', 'edit', { canUpdateProject: false })).toBe(
      false,
    )
    expect(userCan(roles, '9', 'setup', 'grant', { canUpdateProject: true })).toBe(false)
    expect(userCan([], '9', 'setup', 'edit', { canUpdateProject: true })).toBe(false)
    expect(userCan(roles, '3', 'setup.connections', 'edit', { canUpdateProject: true })).toBe(false)
  })

  it('lets a member who may update the project manage End users and the notice', () => {
    const update = { canUpdateProject: true }
    const noUpdate = { canUpdateProject: false }
    const users = ['build.users']
    const notice = ['context.privacyNotice', 'govern.privacyNotice']

    expect(userCan(roles, '3', 'setup.connections', 'edit', update)).toBe(false)
    expect(userEditsOrUpdates(roles, '3', ['setup.connections'], update)).toBe(true)
    expect(userEditsOrUpdates(roles, '3', ['setup.connections'], noUpdate)).toBe(false)
    expect(userEditsOrUpdates(roles, '3', users, noUpdate)).toBe(true)
    expect(userEditsOrUpdates(roles, '9', notice, update)).toBe(true)
    expect(userEditsOrUpdates(roles, '9', notice, noUpdate)).toBe(false)
    expect(userEditsOrUpdates([], '9', users, update)).toBe(true)
  })

  it('reads by the matrix only for someone holding one of the roles', () => {
    expect(userReads(roles, '3', 'setup.connections')).toBe(false)
    expect(userReads(roles, '3', 'setup.members')).toBe(true)
    expect(userReads(roles, '1', 'setup.connections')).toBe(true)
    expect(userReads(roles, '9', 'setup.connections')).toBe(true)
    expect(userReads([], '3', 'setup.connections')).toBe(true)
  })

  it('finds a role by what it may do, anywhere or on one stage', () => {
    const builder = {
      role: 'builder',
      capabilities: { setup: ['read'], 'build.dataLayer': ['edit'] },
    }
    expect(roleCan(builder, '', '')).toBe(true)
    expect(roleCan(builder, 'edit', '')).toBe(true)
    expect(roleCan(builder, 'edit', 'build')).toBe(true)
    expect(roleCan(builder, 'edit', 'setup')).toBe(false)
    expect(roleCan(builder, '', 'govern')).toBe(false)
    expect(roleCan(builder, 'grant', '')).toBe(false)
    expect(roleCan({ role: 'organisation-owner', capabilities: {} }, 'grant', 'comply')).toBe(true)
  })

  it('gives or takes a capability on every stage and own-rule section', () => {
    const caps = { ...BUILDER, 'build.dataLayer': ['read'] }
    expect(capEverywhere(caps, 'read')).toBe(true)
    expect(capEverywhere(caps, 'edit')).toBe(false)
    const on = setCapEverywhere(caps, 'edit', true)
    expect(capEverywhere(on, 'edit')).toBe(true)
    expect(on['build.dataLayer']).toEqual(['read', 'edit'])
    const off = setCapEverywhere(on, 'read', false)
    expect(off.setup).toEqual([])
    expect(off['build.dataLayer']).toEqual([])
    expect(off.build).toEqual(['request'], 'taking read takes edit with it')
  })

  it('reads what a role may edit or sign', () => {
    const roles = [
      {
        role: 'builder',
        capabilities: { context: [], 'context.dpia': ['grant'], 'context.policies': ['edit'] },
        userIDs: ['4'],
      },
    ]
    expect(userCan(roles, '4', 'context.policies', 'read')).toBe(true)
    expect(userCan(roles, '4', 'context.dpia', 'read')).toBe(true)
    expect(userCan(roles, '4', 'context.sensitiveData', 'read')).toBe(false)
    expect(userCan(roles, '4', 'context.dpia', 'edit')).toBe(false)
  })
})
