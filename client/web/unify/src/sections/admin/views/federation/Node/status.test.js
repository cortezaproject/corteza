import { describe, expect, it } from 'vitest'
import { pairingAction, statusLook } from './status'

describe('node pairing status', () => {
  it('offers a pairing link while a node is unpaired or its pairing failed', () => {
    expect(pairingAction('pending')).toBe('generate')
    expect(pairingAction('failed')).toBe('generate')
  })

  it('offers confirmation once the other server asks to pair', () => {
    expect(pairingAction('pair_requested')).toBe('confirm')
  })

  it('offers nothing for a paired node or an unknown status', () => {
    expect(pairingAction('paired')).toBeNull()
    expect(pairingAction(undefined)).toBeNull()
    expect(pairingAction('something-else')).toBeNull()
  })

  it('has a look for every status that has an action decision', () => {
    for (const status of ['pending', 'pair_requested', 'paired', 'failed']) {
      expect(statusLook[status]).toEqual({ tone: expect.any(String), icon: expect.any(String) })
    }
  })
})
