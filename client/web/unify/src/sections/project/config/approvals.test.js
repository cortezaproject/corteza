import { describe, expect, it } from 'vitest'
import {
  approverRolesOf,
  changeTypeOf,
  decisionClock,
  inScope,
  passes,
  roleLines,
  rolesHeldBy,
  scopeCounts,
  waitsOn,
} from './approvals'
import { dayOf } from './registerFilters'

const roles = [
  { role: 'organisation-owner', userIDs: ['9'] },
  { role: 'governance-owner', userIDs: ['1', '2'] },
  { role: 'executive-authority', userIDs: ['3'] },
  { role: 'builder', userIDs: ['4'] },
]

// Local noon, the given number of calendar days ago
const daysAgo = days => {
  const d = new Date()
  d.setDate(d.getDate() - days)
  d.setHours(12, 0, 0, 0)
  return d
}

const item = over => ({
  gate: 'setup',
  state: 'open',
  requestedBy: '4',
  versionID: '100',
  requestedAt: daysAgo(2).toISOString(),
  signatories: ['executive-authority', 'governance-owner'],
  signatures: [],
  ...over,
})

describe('approvals scopes', () => {
  it('reads who holds what, an organisation owner holding everything', () => {
    expect(rolesHeldBy(roles, '1')).toEqual({ owner: false, roles: ['governance-owner'] })
    expect(rolesHeldBy(roles, 9).owner).toBe(true)
  })

  it('waits on a holder of an unsigned role, never on the requester', () => {
    const gov = rolesHeldBy(roles, '1')
    expect(waitsOn(item(), '1', gov)).toBe(true)
    expect(waitsOn(item({ signatures: [{ role: 'governance-owner' }] }), '1', gov)).toBe(false)
    expect(waitsOn(item({ requestedBy: '1' }), '1', gov)).toBe(false)
    expect(waitsOn(item({ state: 'lapsed' }), '1', gov)).toBe(false)
    expect(waitsOn(item(), '9', rolesHeldBy(roles, '9'))).toBe(true)
  })

  it('counts each scope', () => {
    const items = [item(), item({ requestedBy: '1', gate: 'govern' }), item({ state: 'signed' })]
    expect(scopeCounts(items, '1', rolesHeldBy(roles, '1'))).toEqual({
      all: 3,
      sent: 1,
      mine: 3,
      wait: 1,
    })
    expect(inScope(item(), 'mine', '4', rolesHeldBy(roles, '4'))).toBe(false)
  })
})

describe('approvals filters', () => {
  it('narrows by gate, version, state and how recent', () => {
    expect(passes(item(), { gate: 'setup', version: '100', status: 'open' })).toBe(true)
    expect(passes(item(), { gate: 'comply' })).toBe(false)
    expect(passes(item(), { version: '200' })).toBe(false)
    expect(passes(item(), { window: 'week' })).toBe(true)
    expect(
      passes(item({ requestedAt: new Date(Date.now() - 40 * 864e5).toISOString() }), {
        window: 'month',
      }),
    ).toBe(false)
  })

  it('narrows to the days it was sent between, both inclusive', () => {
    const at = item().requestedAt
    const day = dayOf(at)
    expect(passes(item(), { from: day, to: day })).toBe(true)
    expect(passes(item(), { from: dayOf(Date.now()) })).toBe(false)
    expect(passes(item(), { to: dayOf(daysAgo(3)) })).toBe(false)
    expect(passes(item({ requestedAt: '' }), { from: day })).toBe(false)
  })
})

describe('roleLines', () => {
  const holders = role => roles.find(r => r.role === role)?.userIDs || []
  const states = over => roleLines(item(over), holders).map(l => [l.role, l.state])

  it('reads a signed role, and awaits the holders of the rest', () => {
    const lines = roleLines(
      item({ signatures: [{ role: 'governance-owner', by: '2', at: '2026-10-01' }] }),
      holders,
    )
    expect(lines.map(l => l.state)).toEqual(['awaiting', 'signed'])
    expect(lines[0].ids).toEqual(['3', '9'])
    expect(lines[1].signature.by).toBe('2')
  })

  it('names who sent it back, and the rest unsigned', () => {
    expect(states({ state: 'sent-back', sentBackBy: 3 })).toEqual([
      ['executive-authority', 'sentBack'],
      ['governance-owner', 'unsigned'],
    ])
  })

  it('awaits an organisation owner on every role, after its own holders', () => {
    const lines = roleLines(item({ signatories: ['governance-owner', 'risk-owner'] }), holders)
    expect(lines.map(l => [l.state, l.ids])).toEqual([
      ['awaiting', ['1', '2', '9']],
      ['awaiting', ['9']],
    ])
  })

  it('never awaits whoever sent the request', () => {
    const lines = roleLines(item({ requestedBy: '1', signatories: ['governance-owner'] }), holders)
    expect(lines[0].ids).toEqual(['2', '9'])
    expect(
      roleLines(item({ requestedBy: '9', signatories: ['risk-owner'] }), holders)[0].state,
    ).toBe('nobody')
  })

  it('awaits nobody on a role no one holds', () => {
    const none = role => (role === 'builder' ? ['4'] : [])
    const of = over => roleLines(item(over), none).map(l => l.state)
    expect(of({ signatories: ['risk-owner'] })).toEqual(['nobody'])
    expect(of({ state: 'lapsed', signatories: ['risk-owner'] })).toEqual(['unsigned'])
  })
})

describe('approverRolesOf', () => {
  const held = [
    { role: 'organisation-owner', userIDs: ['9'] },
    {
      role: 'governance-owner',
      userIDs: ['1'],
      capabilities: { 'govern.dpia': ['read', 'grant'] },
    },
    { role: 'builder', userIDs: ['1'], capabilities: { 'build.dataLayer': ['read', 'edit'] } },
    { role: 'executive-authority', userIDs: ['3'], capabilities: { 'setup.gates': ['grant'] } },
  ]

  it('names the roles a person holds that grant approval somewhere', () => {
    expect(approverRolesOf(held, 1)).toEqual(['governance-owner'])
    expect(approverRolesOf(held, '9')).toEqual(['organisation-owner'])
  })

  it('names none for a person who holds no approving role', () => {
    expect(approverRolesOf(held, '4')).toEqual([])
  })
})

describe('decision clock', () => {
  const at = Date.parse('2026-11-09T08:00:00Z')
  const h = n => n * 36e5
  const iso = ms => new Date(ms).toISOString()
  const emergency = over =>
    item({
      changeType: 'emergency',
      requestedAt: iso(at),
      decideBy: iso(at + h(4)),
      ...over,
    })

  it('reads a request raised before change types as normal, with no clock', () => {
    expect(changeTypeOf(item())).toBe('normal')
    expect(changeTypeOf(emergency())).toBe('emergency')
    expect(decisionClock(item(), at)).toBeNull()
  })

  it('runs down to the target, near it past the warning share, then over it', () => {
    expect(decisionClock(emergency(), at + h(1))).toEqual({
      state: 'ok',
      minutes: 180,
      target: 240,
    })
    expect(decisionClock(emergency(), at + h(3.5))).toEqual({
      state: 'near',
      minutes: 30,
      target: 240,
    })
    expect(decisionClock(emergency(), at + h(5))).toEqual({
      state: 'breached',
      minutes: 60,
      target: 240,
    })
  })

  it('stops at the last signature or a send-back: met inside the target, late past it', () => {
    expect(
      decisionClock(emergency({ state: 'signed', signedAt: iso(at + h(2)) }), at + h(9)),
    ).toEqual({ state: 'met', minutes: 120, target: 240 })
    expect(
      decisionClock(emergency({ state: 'sent-back', sentBackAt: iso(at + h(6)) }), at + h(9)),
    ).toEqual({ state: 'late', minutes: 120, target: 240 })
  })

  it('has no clock once the request lapsed or closed undecided', () => {
    expect(decisionClock(emergency({ state: 'lapsed' }), at)).toBeNull()
    expect(decisionClock(emergency({ state: 'closed' }), at)).toBeNull()
  })

  it('reads a gate panel request by its status', () => {
    const r = { status: 'open', requestedAt: iso(at), decideBy: iso(at + h(4)) }
    expect(decisionClock(r, at + h(1)).state).toBe('ok')
  })
})
