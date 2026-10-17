import { describe, expect, it } from 'vitest'
import { exchangeMessages } from './exchange'

describe('exchangeMessages', () => {
  it('leaves out what the agent was told about a turn', () => {
    const msgs = [
      { role: 'context', content: 'Current date and time: Friday, 2026-10-16 09:00 UTC.' },
      { role: 'user', content: 'Hello' },
      { role: 'assistant', content: 'Hi' },
      { role: 'summary', content: 'Summary of the conversation so far: greetings.' },
    ]
    expect(exchangeMessages(msgs).map(m => m.role)).toEqual(['user', 'assistant'])
  })
})
