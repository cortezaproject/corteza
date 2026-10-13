import { describe, it, expect } from 'vitest'
import { itemsThatFit } from './navigationOverflow'

describe('itemsThatFit', () => {
  it('keeps the leading items that fit, in order', () => {
    expect(itemsThatFit([100, 100, 100, 100], 250)).toEqual([0, 1])
  })

  it('keeps the current item and fills the rest of the room from the start', () => {
    expect(itemsThatFit([100, 100, 100, 100], 250, 3)).toEqual([0, 3])
  })

  it('stops at the first item that does not fit, so the order holds', () => {
    expect(itemsThatFit([100, 200, 10], 150)).toEqual([0])
  })

  it('counts the gap between items', () => {
    expect(itemsThatFit([100, 100], 200, -1, 8)).toEqual([0])
    expect(itemsThatFit([100, 100], 208, -1, 8)).toEqual([0, 1])
  })

  it('gives up when not even one item fits', () => {
    expect(itemsThatFit([300, 100], 250)).toBeNull()
    expect(itemsThatFit([100, 300], 250, 1)).toBeNull()
  })
})
