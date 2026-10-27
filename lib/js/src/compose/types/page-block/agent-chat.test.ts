import { expect } from 'chai'

import { PageBlockMaker } from './index'
import { PageBlockAgentChat } from './agent-chat'

// The builder commits a block through PageBlockMaker, so an option survives a
// save only when the class keeps it.
const saved = (options: Record<string, unknown>) =>
  PageBlockMaker<PageBlockAgentChat>({ kind: 'AgentChat', options } as { kind: string }).options

describe('agent chat block options', () => {
  it('keeps the magnify option the shared block settings write', () => {
    expect(saved({ magnifyOption: 'fullscreen' }).magnifyOption).to.eq('fullscreen')
  })

  it('keeps the refresh options, so the block can be refreshed by the viewer or on a timer', () => {
    const options = saved({ refreshRate: 30, showRefresh: true })
    expect(options.refreshRate).to.eq(30)
    expect(options.showRefresh).to.eq(true)
  })

  it('starts with no timer and no refresh button', () => {
    const options = saved({})
    expect(options.refreshRate).to.eq(0)
    expect(options.showRefresh).to.eq(false)
  })
})
