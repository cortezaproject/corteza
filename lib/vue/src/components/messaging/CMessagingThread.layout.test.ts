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

  // TL;DR: a message later in a run, a reply among them, shows its time in
  // the avatar's column, the hour and minute alone (the run's first line has
  // the AM or PM).
  // Example: Bor writes twice within five minutes, the second a reply.
  it('puts the time of a reply later in a run under the avatar', async () => {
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
    const time = row.find('[data-testid="messaging-message-run-time"]')
    expect(time.exists()).toBe(true)
    // in the avatar's column, ahead of the text, not laid over the row
    expect(row.element.firstElementChild).toBe(time.element)
    expect(time.classes()).toContain('message-face')
    expect(time.classes()).not.toContain('absolute')
    expect(time.text()).not.toMatch(/AM|PM/)
  })

  // TL;DR: an answer wears its agent's face, and so does a reply's quote of
  // it: the shipped assistant its @ logo, another agent its own icon.
  // Example: @Human Assistant answers, Bor replies to it, and Release notes
  // writer (briefcase, teal) answers too.
  it("draws each answer and a quote of one with its agent's face", async () => {
    const at = new Date().toISOString()
    const answer = (seq: number, assistant: any) => ({
      messageID: String(400 + seq),
      roomID: '11',
      seq,
      body: '<p>an answer</p>',
      createdBy: '0',
      createdAt: at,
      meta: { assistant: { agentID: '9', askedBy: '3', status: 'done', ...assistant } },
    })
    const shipped = answer(1, { name: '@Human Assistant', system: 'human_assistant' })
    const reply = {
      messageID: '402',
      roomID: '11',
      seq: 2,
      body: '<p>thanks</p>',
      createdBy: '3',
      createdAt: at,
      meta: { replyTo: '401' },
      quote: quoteOf(shipped),
    }
    const writer = answer(3, {
      name: 'Release notes writer',
      icon: 'pi pi-briefcase',
      color: 'teal',
    })
    const w = thread('11', undefined, [writer, reply, shipped])
    await settle()
    const face = (id: string) =>
      w.find(`[data-message-id="${id}"] .message-face`).attributes('data-agent-face')
    expect(face('401')).toBe('logo')
    expect(face('403')).toBe('own')
    expect(
      w
        .find('[data-message-id="402"] [data-testid="messaging-reply-quote"] [data-agent-face]')
        .attributes('data-agent-face'),
    ).toBe('logo')
  })

  // TL;DR: the @ list in a room offers @Human first, @room next, then the
  // room's people, so @room is never cut off below a long list of names.
  it('offers @Human, then @room, then the people', async () => {
    const w = thread('10')
    await settle()
    const box = w.find('[data-testid="messaging-thread"] textarea, textarea')
    const el = box.element as HTMLTextAreaElement
    el.value = '@'
    el.setSelectionRange(1, 1)
    await box.trigger('input')
    await settle()
    const ids = w.findAll('[role="listbox"] [data-user-id]').map(r => r.attributes('data-user-id'))
    expect(ids.slice(0, 2)).toEqual(['human', '0'])
    expect(ids.length).toBeGreaterThan(2)
  })
})
