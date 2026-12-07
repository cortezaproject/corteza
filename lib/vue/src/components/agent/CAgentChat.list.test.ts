import { describe, it, expect, afterEach, beforeEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import CAgentChat from './CAgentChat.vue'
import CAgentConversations from './CAgentConversations.vue'
import { makeAgentChatTranslations } from './translations'
import { useAgentChatStore } from '../../stores/useAgentChatStore'

// The real one asks through PrimeVue's confirm dialog; here it confirms at once.
vi.mock('../../composables/useConfirmDelete', () => ({
  useConfirmDelete: () => ({ confirmDelete: (o: { onConfirm: () => void }) => o.onConfirm() }),
}))

const translations = makeAgentChatTranslations((k: string) => `x.${k}`, '')

const today = new Date().toISOString()
const assistant = {
  agentID: '1',
  handle: 'assistant',
  meta: { system: true, short: 'Assistant', offer: { everyone: true } },
}
const analyst = {
  agentID: '2',
  handle: 'analyst',
  meta: { system: true, short: 'Analyst', offer: { everyone: true } },
}

const stored = (id: string, question: string, title = '') => ({
  aiConversationID: id,
  title,
  updatedAt: today,
  messages: [
    { role: 'user', content: question },
    { role: 'assistant', content: 'An answer.' },
  ],
})

// The drawer's chat: agents offered by the sidebar, the list beside it.
function mountDrawer(
  opts: {
    agents?: any[]
    history?: Record<string, any[]>
    extra?: any
    props?: any
    provide?: Record<string, any>
  } = {},
) {
  setActivePinia(createPinia())
  const history = opts.history || {}
  const api = {
    agentList: async () => ({ set: opts.agents || [assistant] }),
    aiConversationList: async ({ agentID }: { agentID: string }) => ({
      set: history[agentID] || [],
    }),
    aiConversationRunning: async () => ({ set: [] }),
    aiConversationRead: async ({ aiConversationID }: { aiConversationID: string }) =>
      Object.values(history)
        .flat()
        .find((c: any) => c.aiConversationID === aiConversationID),
    aiConversationDelete: vi.fn(async () => ({})),
    ...opts.extra,
  }
  const w = mount(CAgentChat, {
    props: { translations, listPlacement: 'beside', ...opts.props },
    global: { provide: { $SystemAPI: api, ...opts.provide } },
    attachTo: document.body,
  })
  return { w, api }
}

const panel = () => document.body.querySelector('[data-testid="agent-list-panel"]')
const rows = () => [...document.body.querySelectorAll('[data-testid="agent-list-item"]')]
const row = (text: string) => rows().find(r => r.textContent?.includes(text)) as HTMLElement

// The drawer slides in before the list beside it shows.
async function settle() {
  await flushPromises()
  vi.advanceTimersByTime(400)
  await flushPromises()
}

describe('CAgentChat conversation list beside the drawer', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    window.innerWidth = 1440
  })
  afterEach(() => {
    vi.useRealTimers()
    window.innerWidth = 1024
  })

  // The list opens with the drawer and stays open while conversations are
  // picked; its chevron folds it and ☰ brings it back.
  it('opens with the drawer and stays open on a pick', async () => {
    const { w } = mountDrawer({ history: { '1': [stored('7', 'Which page am I on?')] } })
    await settle()

    expect(panel()).not.toBeNull()
    expect(w.find('[data-testid="agent-list-toggle"]').exists()).toBe(false)

    row('Which page am I on?').click()
    await flushPromises()
    expect(panel()).not.toBeNull()
    expect(w.find('[data-testid="agent-chat-title"]').text()).toContain('Which page am I on?')
    ;(document.body.querySelector('[data-testid="agent-list-collapse"]') as HTMLElement).click()
    await flushPromises()
    vi.advanceTimersByTime(200)
    await flushPromises()
    expect(panel()).toBeNull()
    expect(w.find('[data-testid="agent-list-toggle"]').exists()).toBe(true)
    const chevron = '[data-testid="agent-list-collapse"] .pi-chevron-right'
    await w.find('[data-testid="agent-list-toggle"]').trigger('click')
    await flushPromises()
    expect(document.body.querySelector(chevron)).not.toBeNull()
  })

  // TL;DR: a host that would be covered keeps the list folded until ☰.
  // Example: opening the agent editor at 1440 px put the conversation list over
  // the Instructions form before anyone had asked for it.
  it('waits for ☰ with listOpen off, then opens beside the chat', async () => {
    const { w } = mountDrawer({
      history: { '1': [stored('7', 'Which page am I on?')] },
      props: { listOpen: false },
    })
    await settle()

    expect(panel()).toBeNull()
    await w.find('[data-testid="agent-list-toggle"]').trigger('click')
    await flushPromises()
    expect(panel()).not.toBeNull()
    row('Which page am I on?').click()
    await flushPromises()
    expect(panel()).not.toBeNull()
  })

  // Without room beside the drawer, the list starts folded.
  it('starts folded in a narrow window', async () => {
    window.innerWidth = 900
    const { w } = mountDrawer({ history: { '1': [stored('7', 'a')] } })
    await settle()
    expect(panel()).toBeNull()
    expect(w.find('[data-testid="agent-list-toggle"]').exists()).toBe(true)
  })

  // A row is named by the conversation's title on one line, fading at its
  // end; no time and no trash icon. Delete is in the row's ⋯ menu and asks first.
  it('names rows by their title and deletes from the row menu', async () => {
    const question = 'Build me a tracker for the coasters in the park, with ride logs'
    const { w, api } = mountDrawer({ history: { '1': [stored('7', question, 'Coaster tracker')] } })
    await settle()

    const r = row('Coaster tracker')
    expect(r.textContent).not.toContain(question)
    expect(r.getAttribute('title')).toBeNull()
    expect(r.querySelector('[data-testid="agent-list-name"]')!.className).toContain(
      'whitespace-nowrap',
    )
    expect(r.textContent).not.toMatch(/\d:\d\d/)
    expect(r.querySelector('.pi-trash')).toBeNull()
    ;(r.querySelector('[data-testid="agent-list-actions"]') as HTMLElement).click()
    await flushPromises()
    const list = w.findComponent({ name: 'CConversationList' }).vm as any
    const [del] = list.$.setupState.rowMenuItems
    expect(del.label).toBe('x.history.deleteTooltip')
    del.command()
    await flushPromises()
    expect(api.aiConversationDelete).toHaveBeenCalledWith({ aiConversationID: '7' })
    expect(rows()).toHaveLength(0)
  })

  // TL;DR: the list is the person's own conversations, whatever else is open.
  // Example: an administrator opened a colleague's conversation from the
  // agent's History, and it sat in their own list until the page reloaded.
  it("lists none of somebody else's conversations opened from an agent's History", async () => {
    mountDrawer({ provide: { $Auth: { user: { userID: '5' } } } })
    await settle()

    const store = useAgentChatStore()
    store.openConversationFromHistory('1', { ...stored('8', 'q', 'Their chat'), createdBy: '6' })
    store.openConversationFromHistory('1', { ...stored('9', 'q', 'My chat'), createdBy: '5' })
    await flushPromises()

    const names = rows().map(r => r.textContent)
    expect(names.some(n => n?.includes('My chat'))).toBe(true)
    expect(names.some(n => n?.includes('Their chat'))).toBe(false)
  })

  // Somebody else's conversation is read, never added to: its composer is
  // off and says why, and its last question offers no retry.
  it("keeps the composer off on somebody else's conversation", async () => {
    const { w } = mountDrawer({ provide: { $Auth: { user: { userID: '5' } } } })
    await settle()
    const store = useAgentChatStore()
    const box = () => w.find('[data-testid="chat-composer-box"] textarea')

    store.openConversationFromHistory('1', { ...stored('8', 'q', 'Their chat'), createdBy: '6' })
    await flushPromises()
    expect(box().attributes('disabled')).toBeDefined()
    expect(box().attributes('placeholder')).toBe('x.notYours')
    expect(w.findComponent({ name: 'CChatMessages' }).props('retryable')).toBe(false)

    store.openConversationFromHistory('1', { ...stored('9', 'q', 'My chat'), createdBy: '5' })
    await flushPromises()
    expect(box().attributes('disabled')).toBeUndefined()
    expect(box().attributes('placeholder')).toBe('x.placeholder')
    expect(w.findComponent({ name: 'CChatMessages' }).props('retryable')).toBe(true)
  })

  // The header names the open conversation over its agent, with no picker.
  it('shows the title over the agent, with no agent picker', async () => {
    const { w } = mountDrawer({ history: { '1': [stored('7', 'q', 'Coaster tracker')] } })
    await settle()
    expect(w.find('[data-testid="agent-chat-title"]').text()).toContain('x.newChat')
    expect(w.find('[data-testid="agent-chat-agent"]').text()).toBe('Assistant')

    row('Coaster tracker').click()
    await flushPromises()
    expect(w.find('[data-testid="agent-chat-title"]').text()).toContain('Coaster tracker')
    expect(w.findComponent({ name: 'Select' }).exists()).toBe(false)
  })

  // With several agents the list holds all their conversations, naming no
  // agent; picking one switches to its agent, and New chat asks which.
  it('lists every agent and chooses the agent at New chat', async () => {
    const { w } = mountDrawer({
      agents: [assistant, analyst],
      history: { '1': [stored('7', 'For the assistant')], '2': [stored('8', 'For the analyst')] },
    })
    await settle()
    const ctx = (w.vm as any).$.setupState

    expect(row('For the assistant').textContent).not.toMatch(/Assistant|Analyst/)
    expect(row('For the analyst').textContent).not.toMatch(/Assistant|Analyst/)

    // The analyst sorts first, so it starts active.
    expect(ctx.agentStore.activeAgentID).toBe('2')
    row('For the assistant').click()
    await flushPromises()
    expect(ctx.agentStore.activeAgentID).toBe('1')
    expect(w.find('[data-testid="agent-chat-agent"]').text()).toBe('Assistant')
    expect(ctx.agentStore.getConversation('1').conversationID).toBe('7')

    const list = w.findComponent({ name: 'CConversationList' }).vm as any
    const choices = list.$.setupState.agentMenuItems
    expect(choices.map((i: any) => i.label).sort()).toEqual(['Analyst', 'Assistant'])
    choices.find((i: any) => i.label === 'Analyst').command()
    await flushPromises()
    expect(ctx.agentStore.activeAgentID).toBe('2')
    expect(ctx.agentStore.getConversation('2').messages).toEqual([])
  })

  // A conversation whose last turn failed shows ⚠ in its row.
  it('marks a conversation whose last turn failed', async () => {
    const failed = stored('7', 'A failing question')
    failed.messages.push({ role: 'notice', content: 'timed out', code: 'timeout' } as any)
    mountDrawer({ history: { '1': [failed, stored('8', 'A fine question')] } })
    await settle()
    expect(
      row('A failing question').querySelector('[data-testid="agent-list-failed"]'),
    ).not.toBeNull()
    expect(row('A fine question').querySelector('[data-testid="agent-list-failed"]')).toBeNull()
  })
})

// The Assistant's page: the chat shows no list of its own; the sidebar's
// CAgentConversations shows the same conversations, and a pick there opens
// in the chat.
describe('CAgentChat with the list beside it in the host', () => {
  it('shows no list and no ☰, and follows a pick in CAgentConversations', async () => {
    const { w, api } = mountDrawer({
      history: { '1': [stored('7', 'Which page am I on?')] },
      props: { listPlacement: 'none' },
    })
    const aside = mount(CAgentConversations, {
      props: { translations },
      global: { provide: { $SystemAPI: api } },
      attachTo: document.body,
    })
    await flushPromises()

    expect(panel()).toBeNull()
    expect(w.find('[data-testid="agent-list-toggle"]').exists()).toBe(false)
    expect(aside.find('[data-testid="agent-list-collapse"]').exists()).toBe(false)

    await aside.find('[data-testid="agent-list-item"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="agent-chat-title"]').text()).toContain('Which page am I on?')
    aside.unmount()
  })

  // No drawer is open on the page; a reply landing in the conversation it
  // shows is still seen, and one landing elsewhere is not.
  it('counts a reply landing in the conversation it shows as seen', async () => {
    const { w } = mountDrawer({
      history: { '1': [stored('7', 'Which page am I on?'), stored('8', 'Another question')] },
      props: { listPlacement: 'none', autoResume: true },
    })
    await flushPromises()
    const store = useAgentChatStore()
    const shown = String((store.getConversation('1') as any).conversationID)
    const other = shown === '7' ? '8' : '7'

    const finished = (id: string) => ({
      '@type': 'agentRun',
      '@value': { state: 'finished', conversationID: id, agentID: '1' },
    })
    store.handleRealtime(finished(shown))
    store.handleRealtime(finished(other))
    await flushPromises()

    expect(store.unseen[shown]).toBeUndefined()
    expect(store.unseen[other]).toBe(true)
    w.unmount()
  })
})

// The Assistant page shows the chat's header in the shell's topbar title.
describe('CAgentChat header elsewhere', () => {
  it('puts the conversation and its agent in the element headerTo names', async () => {
    const host = document.createElement('div')
    host.id = 'topbar-title-host'
    document.body.appendChild(host)
    const { w } = mountDrawer({
      history: { '1': [stored('7', 'Which page am I on?')] },
      props: { listPlacement: 'none', headerTo: '#topbar-title-host', autoResume: true },
    })
    await flushPromises()

    expect(host.querySelector('[data-testid="agent-chat-title"]')?.textContent).toContain(
      'Which page am I on?',
    )
    expect(w.find('[data-testid="agent-chat-title"]').exists()).toBe(false)
    w.unmount()
    host.remove()
  })
})

// The Assistant's sidebar rows name the conversation only, whichever agent.
describe('CAgentConversations rows', () => {
  it('names no agent, even with several', async () => {
    const { w, api } = mountDrawer({
      agents: [assistant, analyst],
      history: { '1': [stored('7', 'First question')], '2': [stored('8', 'Second question')] },
      props: { listPlacement: 'none' },
    })
    const aside = mount(CAgentConversations, {
      props: { translations },
      global: { provide: { $SystemAPI: api } },
      attachTo: document.body,
    })
    await flushPromises()

    const rowsText = aside.findAll('[data-testid="agent-list-item"]').map(r => r.text())
    expect(rowsText).toHaveLength(2)
    expect(rowsText.join(' ')).not.toMatch(/Assistant|Analyst/)
    // One line each, fading at the end; the whole name is a tooltip, not a title.
    const row = aside.find('[data-testid="agent-list-item"]')
    expect(row.find('.conversation-fade').classes()).toContain('whitespace-nowrap')
    expect(row.attributes('title')).toBeUndefined()
    aside.unmount()
    w.unmount()
  })
})

describe('CAgentChat list beside a drawer still sliding in', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    window.innerWidth = 1440
  })
  afterEach(() => {
    vi.useRealTimers()
    vi.restoreAllMocks()
    window.innerWidth = 1024
  })

  it('waits for the drawer to come to rest before placing the list', async () => {
    const drawer = document.createElement('div')
    drawer.className = 'right-sidebar'
    document.body.appendChild(drawer)
    const rect = { top: 60, height: 500, left: 1200, right: 1640 }
    vi.spyOn(drawer, 'getBoundingClientRect').mockImplementation(
      () =>
        ({ ...rect, bottom: 560, width: 440, x: rect.left, y: 60, toJSON: () => ({}) }) as DOMRect,
    )
    let slid!: () => void
    const slide = { finished: new Promise<void>(resolve => (slid = resolve)) }
    ;(drawer as any).getAnimations = () => [slide]

    setActivePinia(createPinia())
    const api = {
      agentList: async () => ({ set: [assistant] }),
      aiConversationList: async () => ({ set: [] }),
      aiConversationRunning: async () => ({ set: [] }),
    }
    const w = mount(CAgentChat, {
      props: { translations, listPlacement: 'beside' },
      global: { provide: { $SystemAPI: api } },
      attachTo: drawer,
    })
    await flushPromises()
    vi.advanceTimersByTime(1000)
    await flushPromises()
    expect(panel()).toBeNull()

    rect.left = 900
    slid()
    await flushPromises()
    // Flush against the drawer's start edge, and the drawer told so.
    expect((panel() as HTMLElement).style.left).toBe('620px')
    expect(w.emitted('besideList')?.at(-1)).toEqual([true])

    // Folded with ›, the drawer is told it stands alone again.
    w.findComponent({ name: 'CConversationList' }).vm.$emit('close')
    await flushPromises()
    expect(panel()).toBeNull()
    expect(w.emitted('besideList')?.at(-1)).toEqual([false])
    w.unmount()
    drawer.remove()
  })
})
