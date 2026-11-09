import { describe, it, expect, beforeAll } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import CAgentChat from './CAgentChat.vue'
import { useAgentChatStore } from '../../stores/useAgentChatStore'
import { makeAgentChatTranslations } from './translations'

beforeAll(() => {
  // @ts-expect-error assigning a stub over a property jsdom does not define
  window.matchMedia = (q: string) => ({
    matches: false,
    media: q,
    onchange: null,
    addEventListener() {},
    removeEventListener() {},
    addListener() {},
    removeListener() {},
    dispatchEvent: () => false,
  })
})

// TL;DR: a page's chat block offers its agents to anyone who may use them.
// Example: an applicant allowed to use the grants assistant opened How to
// apply and read "No agent configured" — the block listed every agent on the
// instance, which an applicant may not, instead of reading the one it names.
describe('CAgentChat allowlist', () => {
  it('reads the allowed agents by ID, without listing every agent', async () => {
    setActivePinia(createPinia())
    const api = {
      agentList: async () => {
        throw new Error('not allowed to list or search agents')
      },
      agentRead: async ({ agentID }: { agentID: string }) => {
        if (agentID === '2') throw new Error('not allowed to read this agent')
        return { agentID, meta: { short: 'Grants help' } }
      },
      aiConversationList: async () => ({ set: [] }),
    }
    const w = mount(CAgentChat, {
      props: {
        translations: makeAgentChatTranslations((k: string) => k, 'x.'),
        allowedAgentIDs: ['1', '2'],
        defaultAgentID: '1',
        autoResume: false,
      },
      global: { provide: { $SystemAPI: api } },
    })
    await flushPromises()

    const visible = (w.vm as any).$.setupState.visibleAgents
    expect(visible.map((a: any) => a.agentID)).toEqual(['1'])
  })

  // TL;DR: testing an agent in a scoped chat leaves the drawer where it was.
  // Example: an admin tried Candidate screener in its editor, then opened the
  // topbar drawer and found the screener's chat instead of the Assistant
  // conversation they had left there.
  it("keeps its own agent and leaves the drawer's alone", async () => {
    setActivePinia(createPinia())
    const store = useAgentChatStore()
    store.setActiveAgentID('9')
    const api = {
      agentRead: async ({ agentID }: { agentID: string }) => ({ agentID, meta: {} }),
      aiConversationList: async () => ({ set: [] }),
    }
    const w = mount(CAgentChat, {
      props: {
        translations: makeAgentChatTranslations((k: string) => k, 'x.'),
        allowedAgentIDs: ['1'],
      },
      global: { provide: { $SystemAPI: api } },
    })
    await flushPromises()

    expect((w.vm as any).$.setupState.activeAgentID).toBe('1')
    expect(store.activeAgentID).toBe('9')
    ;(w.vm as any).$.setupState.list.startNew()
    expect(store.activeAgentID).toBe('9')
  })

  // TL;DR: a host is handed each turn's whole response.
  // Example: the agent editor's Inspect showed nothing after a question,
  // because only the chat saw the decisions and token use exec returned.
  it('emits each turn with the question and the response', async () => {
    setActivePinia(createPinia())
    const response = {
      conversationID: 'c1',
      response: 'Two candidates.',
      decisions: [{ type: 'response' }],
      usage: { inputTokens: 10 },
    }
    const api = {
      agentRead: async ({ agentID }: { agentID: string }) => ({ agentID, meta: {} }),
      aiConversationList: async () => ({ set: [] }),
      aiConversationRead: async () => ({ messages: [] }),
      agentExec: async () => response,
    }
    const w = mount(CAgentChat, {
      props: {
        translations: makeAgentChatTranslations((k: string) => k, 'x.'),
        allowedAgentIDs: ['1'],
      },
      global: { provide: { $SystemAPI: api } },
    })
    await flushPromises()

    await (w.vm as any).$.setupState.onSend('Who is blocked?')
    await flushPromises()

    const turns = w.emitted('turn') as any[]
    expect(turns).toHaveLength(1)
    expect(turns[0][0]).toMatchObject({
      agentID: '1',
      conversationID: 'c1',
      prompt: 'Who is blocked?',
      response,
    })
  })
})
