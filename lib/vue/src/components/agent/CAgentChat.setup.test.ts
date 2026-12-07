import { describe, it, expect, beforeAll, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { routerKey } from 'vue-router'
import CAgentChat from './CAgentChat.vue'
import CChatMessages from './CChatMessages.vue'
import { makeAgentChatTranslations } from './translations'
import { useAgentChatStore } from '../../stores/useAgentChatStore'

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

const translations = makeAgentChatTranslations(
  (k: string, p?: Record<string, any>) => (p?.link ? `${k} [settings](${p.link})` : k),
  'x.',
)

const router = {
  resolve: (to: string) => ({ path: to.split('?')[0], matched: [{ path: '/agentic/:id/edit' }] }),
  push: vi.fn(),
}

async function mountChat(agent: Record<string, unknown>) {
  setActivePinia(createPinia())
  const api = {
    agentExec: vi.fn(),
    agentRead: async ({ agentID }: { agentID: string }) => ({
      agentID,
      meta: { short: 'A' },
      ...agent,
    }),
    aiConversationList: async () => ({ set: [] }),
  }
  const w = mount(CAgentChat, {
    props: { translations, allowedAgentIDs: ['1'], defaultAgentID: '1', autoResume: false },
    global: { provide: { $SystemAPI: api, [routerKey as symbol]: router } },
    attachTo: document.body,
  })
  await flushPromises()
  return w
}

describe('CAgentChat setup', () => {
  // An agent that cannot run says why before anything is sent, and the
  // composer is off until it can.
  it('says what is missing and turns the composer off', async () => {
    const w = await mountChat({ setup: { code: 'no_provider', canFix: true } })
    expect(w.find('[data-testid="agent-setup"]').text()).toBe('x.setup.noProviderAdmin')
    const chat = w.findComponent(CChatMessages)
    expect(chat.props('disabled')).toBe(true)
    expect(chat.props('placeholder')).toBe('x.setup.waiting')
  })

  it('links an agent editor to its settings when the provider is not chosen', async () => {
    const w = await mountChat({ setup: { code: 'provider_not_chosen', canFix: true } })
    expect(w.find('[data-testid="agent-setup"] a').attributes('href')).toBe('/agentic/1/edit')
    expect(w.find('[data-testid="agent-setup"] a').attributes('target')).toBe('_blank')
    // A click is the browser's, in that new tab, and the screen stays.
    let cancelled: boolean | undefined
    const spy = (e: Event) => {
      cancelled = e.defaultPrevented
      e.preventDefault()
    }
    document.addEventListener('click', spy)
    w.find('[data-testid="agent-setup"] a').element.dispatchEvent(
      new MouseEvent('click', { bubbles: true, cancelable: true }),
    )
    document.removeEventListener('click', spy)
    expect(cancelled).toBe(false)
    expect(router.push).not.toHaveBeenCalled()
    w.unmount()
  })

  it('tells someone who cannot fix it to ask an administrator', async () => {
    const w = await mountChat({ setup: { code: 'no_provider', canFix: false } })
    expect(w.find('[data-testid="agent-setup"]').text()).toBe('x.setup.noProvider')
  })

  it('leaves an agent that can run as it was', async () => {
    const w = await mountChat({})
    expect(w.find('[data-testid="agent-setup"]').exists()).toBe(false)
    const chat = w.findComponent(CChatMessages)
    expect(chat.props('disabled')).toBe(false)
    expect(chat.props('placeholder')).toBe('x.placeholder')
  })
})

// The drawer and the Assistant page share the store's agents across the
// session; a provider added since (the welcome wizard) clears the notice the
// next time either opens.
describe('CAgentChat setup in the drawer', () => {
  async function mountDrawer(cached: Record<string, unknown>) {
    setActivePinia(createPinia())
    useAgentChatStore().setAvailableAgents([{ agentID: '1', meta: { short: 'A' }, ...cached }])
    const api = {
      agentList: vi.fn(async () => ({
        set: [{ agentID: '1', meta: { offer: { everyone: true } } }],
      })),
      roleList: async () => ({ set: [] }),
      aiConversationList: async () => ({ set: [] }),
    }
    const w = mount(CAgentChat, {
      props: { translations, autoResume: false },
      global: { provide: { $SystemAPI: api, $Auth: { user: { userID: '9' } } } },
    })
    await flushPromises()
    return { w, api }
  }

  it('reads the agents again while one lacks a provider', async () => {
    const { w, api } = await mountDrawer({ setup: { code: 'no_provider', canFix: true } })
    expect(api.agentList).toHaveBeenCalledTimes(1)
    expect(w.find('[data-testid="agent-setup"]').exists()).toBe(false)
  })

  it('reuses the agents when every one can run', async () => {
    const { api } = await mountDrawer({})
    expect(api.agentList).not.toHaveBeenCalled()
  })
})
