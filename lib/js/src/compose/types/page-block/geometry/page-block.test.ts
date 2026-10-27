import { expect } from 'chai'
import { PageBlockGeometry } from './page-block'

describe('compose/types/page-block/geometry/page-block', () => {
  describe('center', () => {
    it('opens on the default center when none is set', () => {
      for (const center of [undefined, [], [12], ['a', 'b'], null]) {
        const block = new PageBlockGeometry({ options: { center } } as any)

        expect(block.options.center).to.deep.equal([35, -30])
      }
    })

    it('keeps a set center', () => {
      const block = new PageBlockGeometry({ options: { center: [46.05, 14.5] } } as any)

      expect(block.options.center).to.deep.equal([46.05, 14.5])
    })

    it('names the default the webapp falls back to', () => {
      expect([...PageBlockGeometry.defaultCenter]).to.deep.equal(
        new PageBlockGeometry().options.center,
      )
    })
  })
})
