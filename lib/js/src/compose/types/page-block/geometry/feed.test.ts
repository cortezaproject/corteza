import { expect } from 'chai'
import Feed from './feed'

describe('compose/types/page-block/geometry/feed', () => {
  const base = { resource: 'compose:record' }

  describe('shape', () => {
    it('defaults to none and keeps a known shape', () => {
      expect(new Feed({ ...base }).shape).to.equal('none')
      expect(new Feed({ ...base, shape: 'polygon' }).shape).to.equal('polygon')
    })

    it('has no displayPolygon switch', () => {
      const f = new Feed({ ...base, displayPolygon: true } as any)
      expect(f.shape).to.equal('none')
      expect(f).to.not.have.property('displayPolygon')
    })

    it('ignores an unknown shape', () => {
      expect(new Feed({ ...base, shape: 'spiral' } as any).shape).to.equal('none')
    })
  })

  describe('marker shape', () => {
    it('defaults to a pin and keeps a known shape', () => {
      expect(new Feed({ ...base }).markerShape).to.equal('pin')
      expect(new Feed({ ...base, markerShape: 'star' }).markerShape).to.equal('star')
    })

    it('ignores an unknown shape', () => {
      expect(new Feed({ ...base, markerShape: 'hexagon' } as any).markerShape).to.equal('pin')
    })
  })

  describe('line and fill options', () => {
    it('keeps dashed and the sort field', () => {
      const f = new Feed({ ...base, dashed: true, sortField: 'seq' })
      expect(f.dashed).to.equal(true)
      expect(f.sortField).to.equal('seq')
    })

    it('defaults the fill to the line colour at 20%', () => {
      const f = new Feed({ ...base })
      expect(f.options.fillColor).to.equal('')
      expect(f.options.fillOpacity).to.equal(0.2)
    })

    it('keeps the fill opacity between 0 and 1', () => {
      const opacity = (v: unknown) =>
        new Feed({ ...base, options: { fillOpacity: v } } as any).options.fillOpacity
      expect(opacity(0.5)).to.equal(0.5)
      expect(opacity(4)).to.equal(1)
      expect(opacity(-1)).to.equal(0)
      expect(opacity('x')).to.equal(0.2)
    })
  })
})
