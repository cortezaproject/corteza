import { describe, it, expect, beforeAll, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import PrimeVue from 'primevue/config'
import CChatbotInbox from './CChatbotInbox.vue'

vi.mock('primevue/useconfirm', () => ({ useConfirm: () => ({ require: vi.fn() }) }))

beforeAll(() => {
  // The inbox follows the open session over server-sent events; jsdom has none.
  // @ts-expect-error assigning a stub over a property jsdom does not define
  window.EventSource = class {
    addEventListener() {}
    close() {}
  }
  // PrimeVue overlays bind a matchMedia listener on mount; jsdom has none.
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

// A handed-off session the person may take over and manage.
const session = {
  id: 'S1',
  chatbotID: 'C1',
  status: 'handoff_requested',
  handoff: { status: 'requested' },
  canView: true,
  canManage: true,
  canManageHandoff: true,
  createdAt: '2026-12-01T10:00:00Z',
}

function mountInbox(readonly: boolean) {
  const api = {
    chatbotList: vi.fn(async () => ({ set: [{ chatbotID: 'C1', name: 'Help' }] })),
    chatbotSessionList: vi.fn(async () => ({ set: [session] })),
    chatbotSessionRead: vi.fn(async () => ({ session, steps: [] })),
    chatbotSessionHandoffAccept: vi.fn(),
    aiConversationRead: vi.fn(async () => ({ messages: [] })),
  }
  const w = mount(CChatbotInbox, {
    props: {
      chatbotIDs: ['C1'],
      autoOpenFirst: true,
      readonly,
      translations: { accept: 'Accept', resolve: 'Resolve' },
    },
    global: {
      plugins: [[PrimeVue, { unstyled: true }]],
      provide: { $SystemAPI: api, $Auth: { user: { userID: '7' } } },
      directives: { tooltip: {} },
    },
  })
  return { w, api }
}

const labels = (w: ReturnType<typeof mount>) => w.findAll('button').map(b => b.text())

describe('CChatbotInbox read-only', () => {
  it('offers accepting, resolving and the admin menu to a manager', async () => {
    const { w } = mountInbox(false)
    await flushPromises()
    expect(labels(w)).toEqual(expect.arrayContaining(['Accept', 'Resolve']))
    expect(w.find('.pi-ellipsis-v').exists()).toBe(true)
    w.unmount()
  })

  it('shows the session but offers none of them', async () => {
    const { w, api } = mountInbox(true)
    await flushPromises()
    expect(api.chatbotSessionRead).toHaveBeenCalled()
    expect(labels(w)).not.toContain('Accept')
    expect(labels(w)).not.toContain('Resolve')
    expect(w.find('.pi-ellipsis-v').exists()).toBe(false)
    expect(w.find('.pi-pencil').exists()).toBe(false)
    w.unmount()
  })
})
