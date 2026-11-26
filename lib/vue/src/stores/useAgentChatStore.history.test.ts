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

  it("reads an agent's history once for callers that ask together", async () => {
    const list = vi.fn(async () => ({ set: [{ aiConversationID: '9', title: 'Mine' }] }))
    const store = storeWith({ aiConversationList: list })

    await Promise.all([store.loadHistory('1'), store.loadHistory('1'), store.loadHistory('2')])
    expect(list).toHaveBeenCalledTimes(2)

    await store.loadHistory('1')
    expect(list).toHaveBeenCalledTimes(3)
  })

  // A conversation named after its first run takes the name on every screen
  // of the person's, in the open tab and in the lists, without a reload.
  it('names a conversation when its title arrives', async () => {
    const list = vi.fn(async () => ({ set: [{ aiConversationID: '9', title: '' }] }))
    const store = storeWith({ aiConversationList: list })
    await store.loadHistory('1')
    store.openConversationFromHistory('1', { aiConversationID: '9', messages: [] })

    const handled = store.handleRealtime({
      '@type': 'aiConversationTitle',
      '@value': { conversationID: '9', title: 'Ride log question' },
    })

    expect(handled).toBe(true)
    expect(store.findConversation('9')?.title).toBe('Ride log question')
    expect(store.getHistory('1')[0].title).toBe('Ride log question')
  })
})
