import { expect } from 'chai'
import { ModuleFieldUser } from './user'

describe('user field options', () => {
  it('shows the avatar by default, so a field saved before the option reads as on', () => {
    expect(new ModuleFieldUser({ name: 'f' }).options.showAvatar).to.eq(true)
    expect(new ModuleFieldUser({ name: 'f', options: { roles: [] } }).options.showAvatar).to.eq(
      true,
    )
  })

  it('keeps an explicit opt-out', () => {
    expect(
      new ModuleFieldUser({ name: 'f', options: { showAvatar: false } }).options.showAvatar,
    ).to.eq(false)
  })
})
