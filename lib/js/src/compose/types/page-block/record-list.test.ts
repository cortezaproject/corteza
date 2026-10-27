import { expect } from 'chai'
import { PageBlockRecordList } from './record-list'

describe('compose/types/page-block/record-list', () => {
  describe('searchSubmitMode', () => {
    it('searches on submit when the block stores no mode', () => {
      expect(new PageBlockRecordList({ options: {} }).options.searchSubmitMode).to.equal('submit')
      expect(new PageBlockRecordList().options.searchSubmitMode).to.equal('submit')
    })

    it('keeps a stored mode', () => {
      const b = new PageBlockRecordList({ options: { searchSubmitMode: 'typing' } })
      expect(b.options.searchSubmitMode).to.equal('typing')
    })
  })
})
