import { describe, it } from 'mocha'
import { expect } from 'chai'
import { PageBlockMaker } from './index'

describe('compose/types/page-block unknown kind', () => {
  it('keeps the kind, title and options of a block this webapp has no kind for', () => {
    const block = PageBlockMaker({
      kind: 'SocialFeed',
      title: 'Feed',
      options: { profileUrl: 'https://example.com' },
    } as { kind: string })

    const saved = JSON.parse(JSON.stringify(block))
    expect(saved.kind).to.equal('SocialFeed')
    expect(saved.title).to.equal('Feed')
    expect(saved.options).to.deep.equal({ profileUrl: 'https://example.com' })

    expect(PageBlockMaker(saved).kind).to.equal('SocialFeed')
  })
})
