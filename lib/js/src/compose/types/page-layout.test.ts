import { expect } from 'chai'
import { PageLayout } from './page-layout'

describe('page layout', () => {
  it('keeps whether the person may set its own permissions', () => {
    expect(new PageLayout({}).canGrant).to.eq(false)
    expect(new PageLayout({ canGrant: true }).canGrant).to.eq(true)
    expect(new PageLayout({ canGrant: true }).clone().canGrant).to.eq(true)
  })
})
