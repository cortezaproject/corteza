import { describe, expect, it } from 'vitest'
import { labelWidth, spread } from './graphSpread'

const box = (key, x, y, name = 'Ticket message') => ({ key, x, y, w: 38 + labelWidth(name), h: 38 })

const overlaps = (pos, nodes, tile = 38) => {
  const r = nodes.map(n => ({
    l: pos[n.key][0] - tile / 2,
    t: pos[n.key][1] - n.h / 2,
    w: n.w,
    h: n.h,
  }))
  for (let i = 0; i < r.length; i++)
    for (let j = i + 1; j < r.length; j++) {
      const a = r[i]
      const b = r[j]
      if (a.l < b.l + b.w && b.l < a.l + a.w && a.t < b.t + b.h && b.t < a.t + a.h) return true
    }
  return false
}

describe('spread', () => {
  it('leaves no two node boxes overlapping', () => {
    // A hub and its neighbours, the way a force run bunches them.
    const nodes = [
      box('hub', 0, 0, 'Ticket'),
      box('a', 1, 0),
      box('b', 0, 1),
      box('c', 1, 1, 'Support dashboard'),
      box('d', 0.5, 0.5, 'Tickets by category'),
      box('far', 10, 10, 'Help centre'),
    ]
    const pos = spread(nodes, 600, 400)
    expect(Object.keys(pos)).toHaveLength(nodes.length)
    expect(overlaps(pos, nodes)).toBe(false)
  })

  it('places a single node in the middle', () => {
    expect(spread([box('only', 5, 5)], 600, 400)).toEqual({ only: [300, 200] })
  })

  it('caps a long name', () => {
    expect(labelWidth('x'.repeat(100))).toBe(150)
    expect(labelWidth('Ticket')).toBe(42)
  })
})
