import { expect } from 'chai'

import { PageBlockIFrame } from './iframe'

const issues = (options: Record<string, unknown>, ctx?: { recordPage?: boolean }) =>
  new PageBlockIFrame({ options } as never).validate(ctx).map(i => i.option)

describe('iframe block requirements', () => {
  it('accepts a source field alone on a record page', () => {
    expect(issues({ srcField: 'link' }, { recordPage: true })).to.deep.eq([])
  })

  it('asks for a URL when only a source field is set off a record page', () => {
    expect(issues({ srcField: 'link' }, { recordPage: false })).to.deep.eq(['src'])
  })

  it('accepts a URL anywhere', () => {
    expect(issues({ src: 'https://example.test' }, { recordPage: false })).to.deep.eq([])
  })
})
