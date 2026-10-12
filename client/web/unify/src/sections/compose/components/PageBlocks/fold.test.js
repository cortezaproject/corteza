import { describe, it, expect } from 'vitest'

import { foldLayout, foldedRows } from './fold'

const at = (layout, id) => layout.get(id)

describe('foldLayout', () => {
  it('leaves the layout alone with nothing folded', () => {
    const items = [
      { id: 'a', x: 0, y: 0, w: 48, h: 20 },
      { id: 'b', x: 0, y: 20, w: 48, h: 10 },
    ]
    const out = foldLayout(items, new Map())

    expect(at(out, 'a')).toEqual({ x: 0, y: 0, w: 48, h: 20 })
    expect(at(out, 'b')).toEqual({ x: 0, y: 20, w: 48, h: 10 })
  })

  it('moves the blocks under a folded one up by the rows it gave up', () => {
    const items = [
      { id: 'top', x: 0, y: 0, w: 48, h: 10 },
      { id: 'fold', x: 0, y: 10, w: 48, h: 20 },
      { id: 'below', x: 0, y: 30, w: 48, h: 10 },
      { id: 'last', x: 0, y: 40, w: 48, h: 5 },
    ]
    const out = foldLayout(items, new Map([['fold', 5]]))

    expect(at(out, 'top').y).toBe(0)
    expect(at(out, 'fold')).toEqual({ x: 0, y: 10, w: 48, h: 5 })
    expect(at(out, 'below').y).toBe(15)
    expect(at(out, 'last').y).toBe(25)
  })

  it('keeps a block that a taller neighbour still holds down', () => {
    const items = [
      { id: 'fold', x: 0, y: 0, w: 24, h: 30 },
      { id: 'tall', x: 24, y: 0, w: 24, h: 40 },
      { id: 'under-fold', x: 0, y: 30, w: 24, h: 10 },
      { id: 'full', x: 0, y: 40, w: 48, h: 10 },
    ]
    const out = foldLayout(items, new Map([['fold', 5]]))

    expect(at(out, 'under-fold').y).toBe(5)
    expect(at(out, 'full').y).toBe(40)
  })

  it('keeps the gap the author left under the folded block', () => {
    const items = [
      { id: 'fold', x: 0, y: 0, w: 48, h: 20 },
      { id: 'below', x: 0, y: 26, w: 48, h: 10 },
    ]
    const out = foldLayout(items, new Map([['fold', 4]]))

    expect(at(out, 'below').y).toBe(10)
  })

  it('moves a wider block into the empty columns beside the folded one', () => {
    const items = [
      { id: 'fold', x: 0, y: 0, w: 12, h: 20 },
      { id: 'wide', x: 0, y: 20, w: 48, h: 10 },
    ]
    const out = foldLayout(items, new Map([['fold', 5]]))

    expect(at(out, 'wide').y).toBe(5)
  })

  it('never overlaps, whatever is folded', () => {
    const items = [
      { id: 'a', x: 0, y: 0, w: 16, h: 12 },
      { id: 'b', x: 16, y: 0, w: 32, h: 20 },
      { id: 'c', x: 0, y: 12, w: 16, h: 15 },
      { id: 'd', x: 16, y: 20, w: 32, h: 10 },
      { id: 'e', x: 0, y: 30, w: 48, h: 8 },
    ]
    const ids = items.map(i => i.id)

    for (let mask = 0; mask < 1 << ids.length; mask++) {
      const folded = new Map(ids.filter((_, i) => mask & (1 << i)).map(id => [id, 4]))
      const out = [...foldLayout(items, folded).values()]

      for (let i = 0; i < out.length; i++) {
        for (let j = i + 1; j < out.length; j++) {
          const p = out[i]
          const q = out[j]
          const cols = p.x < q.x + q.w && q.x < p.x + p.w
          const rows = p.y < q.y + q.h && q.y < p.y + p.h
          expect(cols && rows, `folded mask ${mask}`).toBe(false)
        }
      }
    }
  })
})

describe('foldedRows', () => {
  it('fits the header and the item inset into whole rows', () => {
    expect(foldedRows(44)).toBe(6)
    expect(foldedRows(0)).toBe(2)
  })
})
