import { describe, it, expect, beforeAll, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import CAgentChat from './CAgentChat.vue'
import { makeAgentChatTranslations } from './translations'
import { useAgentChatStore } from '../../stores/useAgentChatStore'

// A question queued elsewhere (the home page's Ask bar) is sent by the sidebar
// chat as its own conversation once it is open; a block chat never takes it.

beforeAll(() => {
  // @ts-expect-error assigning a stub over a property jsdom does not define
  window.matchMedia = (q: string) => ({
    matches: false,
    media: q,
    addEventListener() {},
    removeEventListener() {},
    addListener() {},
    removeListener() {},
    dispatchEvent: () => false,
  })
})

const translations = makeAgentChatTranslations((k: string) => k, 'x.')

function done() {
  const enc = new TextEncoder()
  return new Response(
    new ReadableStream({
      start(c) {
        c.enqueue(
          enc.encode(
            `event: done\ndata: ${JSON.stringify({ conversationID: '9', output: 'Hi.', status: 'complete' })}\n\n`,
          ),
        )
        c.close()
      },
    }),
    { status: 200 },
  )
}

function setup(props: Record<string, unknown> = {}) {
  setActivePinia(createPinia())
  globalThis.fetch = vi.fn(async () => done()) as any
  const api = {
    agentExec: vi.fn(),
    agentExecStreamEndpoint: ({ agentID }: { agentID: string }) => `/agents/${agentID}/exec-stream`,
    api: () => ({ defaults: { baseURL: 'http://api.test/api/system', headers: {} } }),
    agentRead: async ({ agentID }: { agentID: string }) => ({ agentID, meta: { short: 'A' } }),
    agentList: async () => ({ set: [] }),
    aiConversationList: async () => ({ set: [] }),
  }
  const store = useAgentChatStore()
  store.setAvailableAgents([{ agentID: '1', meta: { short: 'A' } }])
  const mountChat = () =>
    mount(CAgentChat, {
      props: { translations, autoResume: false, ...props },
      global: { provide: { $SystemAPI: api } },
    })
  return { store, mountChat }
}

const userMessages = (store: any) =>
  (store.conversations['1'] || []).flatMap((c: any) =>
    (c.messages || []).filter((m: any) => m.role === 'user').map((m: any) => m.content),
  )

describe('CAgentChat queued question', () => {
  it('sends a question queued before the chat opened', async () => {
    const { store, mountChat } = setup()
    store.queuePrompt('  What can I do in @Human?  ')
    mountChat()
    await flushPromises()

    expect(userMessages(store)).toEqual(['What can I do in @Human?'])
    expect(globalThis.fetch).toHaveBeenCalledTimes(1)
    expect(store.queuedPrompt).toBe('')
  })

  it('starts a new conversation rather than adding to an open one', async () => {
    const { store, mountChat } = setup()
    mountChat()
    await flushPromises()
    store.addMessage('1', { role: 'user', content: 'earlier' })

    store.queuePrompt('Next question')
    await flushPromises()

    const convs = store.conversations['1']
    expect(convs).toHaveLength(2)
    expect(convs[0].messages.map((m: any) => m.content)).toEqual(['earlier'])
    expect(convs[1].messages[0]).toMatchObject({ role: 'user', content: 'Next question' })
  })

  it('leaves the question for the sidebar when it is a block chat', async () => {
    const { store, mountChat } = setup({ allowedAgentIDs: ['1'], defaultAgentID: '1' })
    store.queuePrompt('Not for a block')
    mountChat()
    await flushPromises()

    expect(userMessages(store)).toEqual([])
    expect(store.queuedPrompt).toBe('Not for a block')
  })
})
