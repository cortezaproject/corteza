import { describe, it, expect, beforeAll } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import CAgentChat from './CAgentChat.vue'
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
})
