import { afterEach, describe, expect, it, vi } from 'vitest'
import { defineComponent, h, nextTick } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { createI18n } from 'vue-i18n'
import { useChatStore } from '../../stores/useChatStore'
import CMessagingThread from './CMessagingThread.vue'
import { WithConversations } from './galleryFixture'

const i18n = () =>
  createI18n({ legacy: false, locale: 'en', missingWarn: false, fallbackWarn: false })

Element.prototype.scrollIntoView ??= () => {}

let host: any
function thread(roomID: string, before?: () => void) {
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
          chatMessageList: vi.fn(async () => ({ set: [], filter: {} })),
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
})
