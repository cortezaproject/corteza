import { describe, it, expect, vi } from 'vitest'
import { createApp } from 'vue'
import { createPinia, setActivePinia } from 'pinia'
import { useAgentChatStore } from './useAgentChatStore'

function storeWith(api: Record<string, any>) {
  const pinia = createPinia()
  const app = createApp({})
  app.provide('$SystemAPI', api)
  app.use(pinia)
  setActivePinia(pinia)
  return app.runWithContext(() => useAgentChatStore())
}

describe('useAgentChatStore history', () => {
  // A person's history is the conversations they started, even for someone
  // allowed to read everybody's; the agent's whole history is its editor's.
  it('asks only for the conversations the person started', async () => {
    const list = vi.fn(async () => ({ set: [{ aiConversationID: '9', title: 'Mine' }] }))
    const store = storeWith({ aiConversationList: list })

    await store.loadHistory('1')

    expect(list).toHaveBeenCalledWith(expect.objectContaining({ agentID: '1', mine: true }))
    expect(store.getHistory('1').map((c: any) => c.title)).toEqual(['Mine'])
  })
})
