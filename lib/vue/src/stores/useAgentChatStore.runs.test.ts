import { describe, it, expect, vi } from 'vitest'
import { createApp } from 'vue'
import { createPinia, setActivePinia } from 'pinia'
import { useAgentChatStore } from './useAgentChatStore'
import { useRightSidebarStore } from './useRightSidebarStore'

function storeWith(api: Record<string, any>) {
  const pinia = createPinia()
  const app = createApp({})
  app.provide('$SystemAPI', api)
  app.use(pinia)
  setActivePinia(pinia)
  return app.runWithContext(() => useAgentChatStore())
}

const msg = (state: string, conversationID = '9') => ({
  '@type': 'agentRun',
  '@value': { conversationID, agentID: '1', startedAt: '2026-11-06T10:00:00Z', state },
})

describe('useAgentChatStore runs', () => {
  // The server tells every screen of the person's when a run starts and ends;
  // a reply that ends while the drawer is closed waits as unseen.
  it('tracks runs from the server and marks a reply nobody saw', () => {
    const store = storeWith({})
    expect(store.handleRealtime({ '@type': 'other' })).toBe(false)

    expect(store.handleRealtime(msg('started'))).toBe(true)
    expect(store.anyRunning).toBe(true)
    expect(store.running['9'].agentID).toBe('1')

    store.handleRealtime(msg('finished'))
    expect(store.anyRunning).toBe(false)
    expect(store.unseen['9']).toBe(true)
    expect(store.unseenCount).toBe(1)
    store.markConversationSeen('9')
    expect(store.unseenCount).toBe(0)
  })

  // Opening the drawer is not reading: a reply in a conversation it does not
  // show still counts until that conversation is opened.
  it('counts a reply that ends with the drawer open on another conversation', () => {
    const store = storeWith({})
    useRightSidebarStore().open('agent')
    store.handleRealtime(msg('started', '8'))
    store.handleRealtime(msg('finished', '8'))
    store.handleRealtime(msg('started', '9'))
    store.handleRealtime(msg('finished', '9'))
    expect(store.unseenCount).toBe(2)
  })

  // A run started elsewhere opens in its own tab and is followed from its start.
  it('opens and follows a run going on elsewhere', async () => {
    const read = vi.fn(async () => ({
      aiConversationID: '9',
      messages: [{ role: 'user', content: 'from my phone' }],
    }))
    const store = storeWith({
      aiConversationRead: read,
      aiConversationStreamEndpoint: () => '/stream',
      api: () => ({ defaults: { baseURL: '' } }),
    })
    globalThis.fetch = vi.fn(() => new Promise(() => {})) as any
    store.handleRealtime(msg('started'))

    await store.attachRunning('1')

    const tab = store.findConversation('9')
    expect(tab?.messages.map((m: any) => m.content)).toEqual(['from my phone'])
    expect(tab?.run?.startedAt).toBe(new Date('2026-11-06T10:00:00Z').getTime())
    expect(globalThis.fetch).toHaveBeenCalledWith(
      '/stream',
      expect.objectContaining({ method: 'GET' }),
    )
  })
})

describe('useAgentChatStore agents', () => {
  // A saved agent replaces the chat's copy, so how its chat shows applies at once.
  it('takes a saved agent in place of the one it offers, and only that', () => {
    const store = storeWith({})
    store.setAvailableAgents([{ agentID: '1', meta: { short: 'A' } }])
    store.updateAvailableAgent({ agentID: '1', meta: { short: 'A', hideReasoning: true } })
    store.updateAvailableAgent({ agentID: '2', meta: { short: 'B' } })
    expect(store.availableAgents.map((a: any) => [a.agentID, !!a.meta.hideReasoning])).toEqual([
      ['1', true],
    ])
  })
})

describe('useAgentChatStore unseen conversations', () => {
  // A run that ends where nobody is looking marks its conversation; opening it
  // clears the mark. The one on screen in an open drawer is never marked.
  it('marks a conversation whose run ended out of sight', () => {
    const store = storeWith({})
    store.setAvailableAgents([{ agentID: '1', meta: { short: 'A' } }])
    store.handleRealtime(msg('finished', '9'))
    expect(store.unseen['9']).toBe(true)
    store.markConversationSeen('9')
    expect(store.unseen['9']).toBeUndefined()

    store.getConversation('1').conversationID = '10'
    useRightSidebarStore().open('agent')
    store.handleRealtime(msg('finished', '10'))
    expect(store.unseen['10']).toBeUndefined()
  })
})
