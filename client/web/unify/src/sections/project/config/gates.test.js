import { describe, expect, it } from 'vitest'
import {
  canRaise,
  canSign,
  DEFAULT_SETTINGS,
  gateChecks,
  gateRoute,
  neededOf,
  orderGateKeys,
  regimeOf,
  signatoriesOf,
  stageSignoff,
} from './gates'

const ALL = ['read', 'edit', 'request', 'grant']

// Roles as the console store holds them, on the server's default matrices.
const roles = (holders = {}, matrices = {}) =>
  Object.entries({
    'organisation-owner': {
      setup: ALL,
      context: ALL,
      build: ALL,
      govern: ALL,
      manage: ALL,
      comply: ALL,
    },
    'project-owner': {
      setup: ALL,
      context: ALL,
      build: ALL,
      govern: ['read', 'request'],
      manage: ['read', 'edit', 'request'],
      comply: ['read', 'request'],
    },
    builder: {
      setup: ['read'],
      context: ['read', 'edit', 'request'],
      build: ['read', 'edit', 'request'],
    },
    'governance-owner': {
      setup: ['read', 'grant'],
      context: ALL,
      build: ['read', 'grant'],
      govern: ALL,
      manage: ALL,
      comply: ALL,
    },
    'executive-authority': Object.fromEntries(
      ['setup', 'context', 'build', 'govern', 'manage', 'comply'].map(s => [s, ['read', 'grant']]),
    ),
    'data-protection-officer': {
      setup: ['read'],
      context: ['read', 'request', 'grant'],
      build: ['read'],
      govern: ['read', 'request', 'grant'],
      comply: ALL,
    },
  }).map(([role, capabilities]) => ({
    role,
    implicit: role === 'organisation-owner',
    capabilities: matrices[role] || capabilities,
    userIDs: holders[role] || [],
  }))

describe('gate keys', () => {
  it('orders by stage and always holds comply', () => {
    expect(orderGateKeys(['govern', 'setup', 'setup'])).toEqual(['setup', 'govern', 'comply'])
  })

  it('puts each section gate after its stage, in the console order of its sections', () => {
    expect(
      orderGateKeys(['build.agents', 'govern', 'build.dataLayer', 'context.policies']),
    ).toEqual(['context.policies', 'build.dataLayer', 'build.agents', 'govern', 'comply'])
  })

  it('reads the regime a set corresponds to', () => {
    expect(regimeOf(['comply'])).toBe('publication')
    expect(regimeOf(['setup', 'govern'])).toBe('category')
    expect(regimeOf(DEFAULT_SETTINGS.keys)).toBe('category')
  })
})

describe('signatories', () => {
  it("takes the stage's roles, or the one role named", () => {
    expect(signatoriesOf('context', {})).toEqual(['governance-owner', 'data-protection-officer'])
    expect(signatoriesOf('comply', { signatory: 'builder' })).toEqual(['builder'])
  })

  it("gives a section its own roles where it names them, else its stage's", () => {
    expect(signatoriesOf('build.dataLayer', {})).toEqual(['data-protection-officer'])
    expect(signatoriesOf('context.policies', {})).toEqual(['executive-authority'])
    expect(signatoriesOf('build.pages', {})).toEqual(signatoriesOf('build', {}))
    expect(signatoriesOf('build.dataLayer', { signatory: 'builder' })).toEqual(['builder'])
  })

  it('counts the quorum against the named roles', () => {
    expect([
      neededOf(3, 'all'),
      neededOf(3, 'two'),
      neededOf(3, 'one'),
      neededOf(1, 'two'),
    ]).toEqual([3, 2, 1, 1])
  })
})

describe('gate checks', () => {
  it('passes the default set on the default matrices once every role is held', () => {
    const held = roles({
      'executive-authority': ['1'],
      'governance-owner': ['2'],
      'data-protection-officer': ['3'],
    })
    expect(gateChecks(DEFAULT_SETTINGS, held)).toMatchObject({ unheld: [], noGrant: [] })
  })

  it('names signing roles nobody holds and signatories without grant', () => {
    const r = roles({}, { 'data-protection-officer': { context: ['read'] } })
    const checks = gateChecks({ keys: ['context'] }, r)
    expect(checks.unheld).toContain('data-protection-officer')
    expect(checks.noGrant).toContainEqual({ role: 'data-protection-officer', key: 'context' })
  })

  it('flags a role that may both ask and sign', () => {
    const checks = gateChecks({ keys: ['govern'] }, roles())
    expect(checks.overlap).toContain('governance-owner')
  })
})

describe('who may act', () => {
  const gate = {
    key: 'comply',
    signatories: ['executive-authority', 'governance-owner', 'data-protection-officer'],
  }
  const request = { status: 'open', requestedBy: '9', signatures: [{ role: 'governance-owner' }] }
  const held = roles({
    'executive-authority': ['1'],
    'governance-owner': ['2'],
    'organisation-owner': ['7'],
    builder: ['9'],
  })

  it('lets a holder of an unsigned named role sign, never the requester', () => {
    expect(canSign({ gate, request, roles: held, userID: '1' })).toBe(true)
    expect(canSign({ gate, request, roles: held, userID: '2' })).toBe(false)
    expect(
      canSign({ gate, request: { ...request, requestedBy: '1' }, roles: held, userID: '1' }),
    ).toBe(false)
    expect(canSign({ gate, request, roles: held, userID: '7' })).toBe(true)
    expect(
      canSign({ gate, request: { ...request, status: 'signed' }, roles: held, userID: '1' }),
    ).toBe(false)
  })

  it('lets anyone with Request approval raise, unless one role is named', () => {
    expect(canRaise({ settings: {}, roles: held, userID: '9' })).toBe(true)
    expect(canRaise({ settings: {}, roles: held, userID: '1' })).toBe(false)
    expect(
      canRaise({ settings: { requester: 'governance-owner' }, roles: held, userID: '9' }),
    ).toBe(false)
  })
})

describe('stage sign-off', () => {
  it('reads each stage by its gate', () => {
    const states = stageSignoff([
      { key: 'setup', state: 'signed' },
      { key: 'build', state: 'awaiting' },
      { key: 'govern', state: 'not-requested' },
      { key: 'comply', state: 'sent-back' },
    ])
    expect(states).toEqual({
      setup: 'signed',
      context: 'none',
      build: 'awaiting',
      govern: 'not-requested',
      manage: 'none',
      comply: 'sent-back',
    })
  })
})

describe('a stage holding section gates', () => {
  it('reads as the gate in it that most needs attention, signed only once all are', () => {
    const gates = [
      { key: 'build', state: 'signed' },
      { key: 'build.dataLayer', state: 'awaiting' },
      { key: 'govern', state: 'awaiting' },
      { key: 'govern.dpia', state: 'lapsed' },
      { key: 'context.policies', state: 'signed' },
    ]
    expect(stageSignoff(gates)).toMatchObject({
      build: 'awaiting',
      govern: 'lapsed',
      context: 'signed',
      setup: 'none',
    })
  })
})

describe('gateRoute', () => {
  it("lands a stage's gate on its Sign-off and a section's on the section", () => {
    expect(gateRoute(7, 'build')).toEqual({
      name: 'project.stage',
      params: { projectId: '7', stage: 'build', section: 'signoff' },
    })
    expect(gateRoute('7', 'build.dataLayer').params).toEqual({
      projectId: '7',
      stage: 'build',
      section: 'dataLayer',
    })
  })
})
