import { describe, it } from 'mocha'
import { expect } from 'chai'
import { PageBlockRecord } from './record'

describe('compose/types/page-block/record', () => {
  describe('inlineRecordEditAllowAddField', () => {
    it('is off by default', () => {
      expect(new PageBlockRecord().options.inlineRecordEditAllowAddField).to.equal(false)
    })

    it('survives a round trip through the block JSON', () => {
      const block = new PageBlockRecord({
        options: { inlineRecordEditAllowAddField: true },
      } as any)
      const copy = new PageBlockRecord(JSON.parse(JSON.stringify(block)))

      expect(copy.options.inlineRecordEditAllowAddField).to.equal(true)
    })
  })
})
