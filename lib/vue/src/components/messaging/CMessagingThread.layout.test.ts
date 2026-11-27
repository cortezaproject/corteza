import { afterEach, describe, expect, it, vi } from 'vitest'
import { defineComponent, h, nextTick } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { createI18n } from 'vue-i18n'
import { quoteOf, useChatStore } from '../../stores/useChatStore'
import CMessagingThread from './CMessagingThread.vue'
import { WithConversations } from './galleryFixture'

const i18n = () =>
  createI18n({ legacy: false, locale: 'en', missingWarn: false, fallbackWarn: false })

Element.prototype.scrollIntoView ??= () => {}

let host: any
function thread(roomID: string, before?: () => void, messages: any[] = []) {
  const Host = defineComponent({
    setup: () => {
      before?.()
      return () => h(WithConversations, { active: true }, () => h(CMessagingThread, { roomID }))
    },
  })
  host = mount(Host, {
    attachTo: document.body,
    global: {
      plugins: [createPinia(), i18n()],
      provide: {
        $SystemAPI: {
          baseURL: '',
          chatRead: vi.fn(async () => ({})),
          chatMessageList: vi.fn(async () => ({ set: messages, filter: {} })),
        },
      },
    },
  })
  return host
}

const settle = async () => {
  for (let i = 0; i < 3; i++) {
    await flushPromises()
    await nextTick()
  }
}

afterEach(() => host?.unmount())

describe('CMessagingThread layout', () => {
  // TL;DR: the messages grow up from the message box: a spacer that takes the
  // free room comes before them, so a short conversation sits next to the box.
  it('puts a conversation shorter than the screen next to the message box', async () => {
    const w = thread('10')
    await settle()
    const scroller = w.find('[data-testid="messaging-messages"]')
    expect(scroller.classes()).toEqual(expect.arrayContaining(['flex', 'flex-col']))
    const first = scroller.element.firstElementChild as HTMLElement
    expect(first.dataset.testid).toBe('messaging-messages-spacer')
    expect(first.classList.contains('mt-auto')).toBe(true)
    expect(w.findAll('[data-testid="messaging-message"]').length).toBeGreaterThan(0)
  })

  // An empty conversation keeps its line in the middle, with no spacer.
  it('keeps an empty conversation centred', async () => {
    const w = thread('11', () => {
      useChatStore().threads['11'] = {
        messages: [],
        cursor: '',
        loading: false,
        loaded: true,
        failed: false,
      } as any
    })
    await settle()
    expect(w.find('[data-testid="messaging-thread-empty"]').exists()).toBe(true)
    expect(w.find('[data-testid="messaging-messages-spacer"]').exists()).toBe(false)
  })

  // TL;DR: a message later in a run, a reply among them, keeps the whole
  // width: its hover time sits in the picture's room, nothing after its text.
  it('puts the time of a reply later in a run in the picture slot', async () => {
    const at = new Date().toISOString()
    const msg = (seq: number, extra = {}) => ({
      messageID: String(300 + seq),
      roomID: '11',
      seq,
      body: `<p>message ${seq}</p>`,
      createdBy: '3',
      createdAt: at,
      ...extra,
    })
    // room 11 is read up to seq 2, so no New line splits the run
    const reply = msg(2, { meta: { replyTo: '301' }, quote: quoteOf(msg(1)) })
    const w = thread('11', undefined, [reply, msg(1)])
    await settle()
    const row = w.find('[data-message-id="302"]')
    expect(row.attributes('data-grouped')).toBe('true')
    expect(row.find('[data-testid="messaging-reply-quote"]').exists()).toBe(true)
    const times = row.findAll('time')
    expect(times).toHaveLength(1)
    expect(times[0].element).toBe(row.element.firstElementChild)
    expect(times[0].classes()).toContain('message-face')
  })
})
