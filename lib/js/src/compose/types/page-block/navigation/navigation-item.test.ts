import { expect } from 'chai'
import NavigationItem from './navigation-item'

describe('navigation item', () => {
  // A colour the author never picked leaves the item in the theme's colours.
  it('starts with no text or background colour', () => {
    const { options } = new NavigationItem({ type: 'url' })
    expect(options.textColor).to.eq('')
    expect(options.backgroundColor).to.eq('')
  })

  it('keeps the colours stored on the item options', () => {
    const { options } = new NavigationItem({
      type: 'url',
      options: { textColor: '#FF0000' } as never,
    })
    expect(options.textColor).to.eq('#FF0000')
  })
})
