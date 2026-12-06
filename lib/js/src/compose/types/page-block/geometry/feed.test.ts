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
    it('keeps the label, empty by default', () => {
      expect(new Feed({ ...base }).label).to.equal('')
      expect(new Feed({ ...base, label: 'Morning route' }).label).to.equal('Morning route')
    })

    it('keeps dashed and the sort field', () => {
      const f = new Feed({ ...base, dashed: true, sortField: 'seq' })
      expect(f.dashed).to.equal(true)
      expect(f.sortField).to.equal('seq')
    })

    it('keeps the fill colour, alpha included, and has no separate opacity', () => {
      expect(new Feed({ ...base }).options.fillColor).to.equal('')
      const f = new Feed({ ...base, options: { fillColor: '#dc262633' } } as any)
      expect(f.options.fillColor).to.equal('#dc262633')
      expect(f.options).to.not.have.property('fillOpacity')
    })
  })
})
