import { describe, it } from 'mocha'
import { expect } from 'chai'
import { PageBlockComment } from './comment'

describe('compose/types/page-block/comment', () => {
  describe('mention options', () => {
    it('are off by default', () => {
      const { options } = new PageBlockComment()

      expect(options.mentions).to.equal(false)
      expect(options.mentionEmails).to.equal(false)
    })

    it('are applied as booleans', () => {
      const { options } = new PageBlockComment({
        options: { mentions: true, mentionEmails: true },
      } as any)

      expect(options.mentions).to.equal(true)
      expect(options.mentionEmails).to.equal(true)
    })

    it('survive a round trip through the block JSON', () => {
      const block = new PageBlockComment({ options: { mentions: true } } as any)
      const copy = new PageBlockComment(JSON.parse(JSON.stringify(block)))

      expect(copy.options.mentions).to.equal(true)
      expect(copy.options.mentionEmails).to.equal(false)
    })
  })
})
