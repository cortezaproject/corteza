import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { defineComponent, h, nextTick } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { createI18n } from 'vue-i18n'
import { useChatStore } from '../../stores/useChatStore'
import CMessagingThread from './CMessagingThread.vue'
import { WithConversations } from './galleryFixture'

const i18n = () =>
  createI18n({ legacy: false, locale: 'en', missingWarn: false, fallbackWarn: false })

const message = (seq: number) => ({
  messageID: String(200 + seq),
  roomID: '11',
  seq,
  body: `<p>message ${seq}</p>`,
  createdBy: '3',
  createdAt: new Date().toISOString(),
})

// Private 11 holds four messages over two pages: 3 and 4 the latest, 1 and 2
// the page before.
const api = () => ({
  baseURL: '',
  chatRead: vi.fn(async () => ({})),
  chatMessageList: vi.fn(async ({ pageCursor }: any) =>
    pageCursor
      ? { set: [message(1), message(2)], filter: {} }
      : { set: [message(3), message(4)], filter: { nextPage: 'older' } },
  ),
})

Element.prototype.scrollIntoView ??= () => {}
globalThis.CSS ??= { escape: (s: string) => s } as any

// The pointer the device has: a mouse ('fine') or a finger ('coarse').
function pointer(kind: 'fine' | 'coarse') {
  window.matchMedia = vi.fn((q: string) => ({ matches: q === `(pointer: ${kind})` })) as any
}

let host: any
// A thread of room `roomID`, the room read up to `readTo` when it opens.
function thread(roomID: string, readTo?: number) {
  const $SystemAPI = api()
  const Opened = defineComponent({
    setup() {
      const room = useChatStore().findRoom(roomID)
      if (room && readTo !== undefined) room.lastReadSeq = readTo
      return () => h(CMessagingThread, { roomID })
    },
  })
  const Host = defineComponent({
    setup: () => () => h(WithConversations, { active: true }, () => h(Opened)),
  })
  host = mount(Host, {
    attachTo: document.body,
    global: { plugins: [createPinia(), i18n()], provide: { $SystemAPI } },
  })
  return { w: host, $SystemAPI }
}

const settle = async () => {
  await vi.dynamicImportSettled()
  for (let i = 0; i < 4; i++) {
    await flushPromises()
    await nextTick()
  }
}

// The message right after the New line, or '' with no line.
function afterLine(w: any): string {
  const line = w.find('[data-testid="messaging-new-line"]')
  if (!line.exists()) return ''
  let el = line.element.nextElementSibling as HTMLElement | null
  while (el && !el.dataset.messageId) el = el.nextElementSibling as HTMLElement | null
  return el?.dataset.messageId || ''
}

beforeEach(() => pointer('fine'))
afterEach(() => {
  host?.unmount()
  vi.restoreAllMocks()
})

describe('CMessagingThread opened with unread messages', () => {
  it('draws the New line above the first message not read', async () => {
    const { w, $SystemAPI } = thread('11')
    await settle()
    expect(w.findAll('[data-testid="messaging-new-line"]')).toHaveLength(1)
    expect(afterLine(w)).toBe('203')
    expect($SystemAPI.chatMessageList).toHaveBeenCalledTimes(1)
  })

  it('reads back a page when the first unread is older than the latest', async () => {
    const { w, $SystemAPI } = thread('11', 1)
    await settle()
    expect($SystemAPI.chatMessageList).toHaveBeenLastCalledWith(
      expect.objectContaining({ roomID: '11', pageCursor: 'older' }),
    )
    expect(afterLine(w)).toBe('202')
    // 202 follows 201 by the same writer, yet starts a run under the line
    expect(w.find('[data-message-id="202"]').attributes('data-grouped')).toBeUndefined()
    expect(w.find('[data-message-id="203"]').attributes('data-grouped')).toBe('true')
  })

  it('draws no line in a conversation read to its end', async () => {
    const { w } = thread('10')
    await settle()
    expect(w.find('[data-testid="messaging-new-line"]').exists()).toBe(false)
  })

  it('draws no line in a conversation never read before', async () => {
    const { w } = thread('11', 0)
    await settle()
    expect(w.find('[data-testid="messaging-new-line"]').exists()).toBe(false)
  })

  it('keeps the line after opening marks everything read', async () => {
    const { w } = thread('11')
    await settle()
    expect(useChatStore().findRoom('11').lastReadSeq).toBe(4)
    expect(afterLine(w)).toBe('203')
  })
})

describe('CMessagingThread focus', () => {
  const box = (w: any) =>
    w.find('[data-testid="chat-composer-box"] [data-testid="mention-box-input"]').element

  it('puts the caret in the message box as it opens, with a mouse', async () => {
    const { w } = thread('10')
    await settle()
    expect(document.activeElement).toBe(box(w))
  })

  it('leaves focus alone on a touch screen', async () => {
    pointer('coarse')
    const { w } = thread('10')
    await settle()
    expect(document.activeElement).not.toBe(box(w))
  })
})
