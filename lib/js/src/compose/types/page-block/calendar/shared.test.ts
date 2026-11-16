import { expect } from 'chai'
import { makeColors } from './shared'

describe('calendar makeColors', () => {
  it('colours events from a hex colour', () => {
    expect(makeColors('#FF0000')).to.deep.eq({ color: 'rgba(255,0,0,1)', contrastColor: '#fff' })
    expect(makeColors('#FFFF00').contrastColor).to.eq('#000')
  })

  // The colour picker stores 'transparent' at zero opacity, and a cleared
  // colour is ''; neither may take the feed's events off the calendar.
  for (const color of ['transparent', '', 'not-a-colour']) {
    it(`falls back to the default feed colour for ${JSON.stringify(color)}`, () => {
      expect(makeColors(color)).to.deep.eq(makeColors('#E56B5B'))
    })
  }
})
