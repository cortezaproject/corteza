import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import CAgentChat from './CAgentChat.vue'
import { makeAgentChatTranslations } from './translations'
import { useAgentChatStore } from '../../stores/useAgentChatStore'

// The real one asks through PrimeVue's confirm dialog; here it confirms at once.
vi.mock('../../composables/useConfirmDelete', () => ({
  useConfirmDelete: () => ({ confirmDelete: (o: { onConfirm: () => void }) => o.onConfirm() }),
}))

const translations = makeAgentChatTranslations((k: string) => `x.${k}`, '')

const assistant = {
  agentID: '1',
  handle: 'assistant',
  meta: { system: true, short: 'Assistant', offer: { everyone: true } },
}
const earlier = {
  aiConversationID: '7',
  title: '',
  updatedAt: new Date().toISOString(),
  messages: [
    { role: 'user', content: 'Which page am I on?' },
    { role: 'assistant', content: 'Home.' },
  ],
}

// The pointer the device has: a mouse ('fine') or a finger ('coarse').
function pointer(kind: 'fine' | 'coarse') {
  window.matchMedia = vi.fn((q: string) => ({ matches: q === `(pointer: ${kind})` })) as any
}

let w: any
function mountChat(props: Record<string, unknown> = {}) {
  setActivePinia(createPinia())
  const api = {
    agentList: async () => ({ set: [assistant] }),
    aiConversationList: async () => ({ set: [earlier] }),
    aiConversationRunning: async () => ({ set: [] }),
    aiConversationRead: async () => earlier,
    agentRead: async () => assistant,
  }
  w = mount(CAgentChat, {
    props: { translations, listPlacement: 'beside', ...props },
    global: { provide: { $SystemAPI: api, $Auth: { user: { userID: '5' } } } },
    attachTo: document.body,
  })
  return w
}

async function settle() {
  await flushPromises()
  vi.advanceTimersByTime(400)
  await flushPromises()
}

const box = () => w.find('textarea').element as HTMLTextAreaElement
const row = (text: string) =>
  [...document.body.querySelectorAll('[data-testid="agent-list-item"]')].find(r =>
    r.textContent?.includes(text),
  ) as HTMLElement

beforeEach(() => {
  vi.useFakeTimers()
  window.innerWidth = 1440
  localStorage.clear()
  pointer('fine')
})
afterEach(() => {
  w?.unmount()
  vi.useRealTimers()
  vi.restoreAllMocks()
})

describe('CAgentChat drafts', () => {
  it('keeps what is typed with its conversation', async () => {
    mountChat()
    await settle()
    await w.find('textarea').setValue('half a question')
    await flushPromises()

    row('Which page am I on?').click()
    await settle()
    expect(box().value).toBe('')

    // opening it took over the empty new chat; a new chat finds the draft again
    useAgentChatStore().startNewConversation('1')
    await settle()
    expect(box().value).toBe('half a question')
  })
})

describe('CAgentChat focus', () => {
  it('puts the caret in the box as the drawer opens and as a conversation is picked', async () => {
    mountChat()
    await settle()
    expect(document.activeElement).toBe(box())
    ;(document.activeElement as HTMLElement).blur()
    row('Which page am I on?').click()
    await settle()
    expect(document.activeElement).toBe(box())
  })

  it('leaves focus alone on a touch screen', async () => {
    pointer('coarse')
    mountChat()
    await settle()
    expect(document.activeElement).not.toBe(box())
  })

  it('leaves focus alone in a chat on a page', async () => {
    mountChat({ allowedAgentIDs: ['1'], listPlacement: 'none' })
    await settle()
    expect(document.activeElement).not.toBe(box())
  })
})
