import { expect } from 'chai'
import Feed from './feed'

describe('calendar feed colour source', () => {
  it('reads a feed saved without one as a custom colour', () => {
    const feed = new Feed({
      resource: 'compose:record',
      options: { moduleID: '301', color: '#123456', prefilter: '' },
    } as never)
    expect(feed.options).to.include({ colorSource: 'custom', color: '#123456' })
  })

  it('keeps a feed set to follow its module', () => {
    const feed = new Feed({
      resource: 'compose:record',
      options: { colorSource: 'module' },
    } as never)
    expect(feed.options.colorSource).to.eq('module')
  })

  it('reads an unknown source as a custom colour', () => {
    const feed = new Feed({ resource: 'compose:record', options: { colorSource: 'hue' } } as never)
    expect(feed.options.colorSource).to.eq('custom')
  })

  it('starts a blank feed on a custom colour', () => {
    expect(new Feed().options.colorSource).to.eq('custom')
  })
})
