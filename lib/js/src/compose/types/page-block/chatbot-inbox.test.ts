import { expect } from 'chai'

import { PageBlockMaker } from './index'
import { PageBlockChatbotInbox } from './chatbot-inbox'

const saved = (options?: Record<string, unknown>) =>
  PageBlockMaker<PageBlockChatbotInbox>({ kind: 'ChatbotInbox', options } as { kind: string })
    .options

describe('chatbot inbox block options', () => {
  it('keeps the magnify option the shared block settings write', () => {
    expect(saved({ magnifyOption: 'modal' }).magnifyOption).to.eq('modal')
  })

  it('keeps a status filter saved empty', () => {
    expect(saved({ statusFilter: [] }).statusFilter).to.deep.eq([])
  })

  it('starts a new block on the handoff statuses', () => {
    expect(saved().statusFilter).to.deep.eq(['handoff_requested', 'handoff_active'])
  })
})
