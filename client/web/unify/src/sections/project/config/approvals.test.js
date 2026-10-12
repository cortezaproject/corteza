import { describe, expect, it } from 'vitest'
import { inScope, passes, rolesHeldBy, scopeCounts, waitsOn } from './approvals'

const roles = [
  { role: 'organisation-owner', userIDs: ['9'] },
  { role: 'governance-owner', userIDs: ['1', '2'] },
  { role: 'executive-authority', userIDs: ['3'] },
  { role: 'builder', userIDs: ['4'] },
]

const item = over => ({
  gate: 'setup',
  state: 'open',
  requestedBy: '4',
  versionID: '100',
  requestedAt: new Date(Date.now() - 2 * 864e5).toISOString(),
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
})
