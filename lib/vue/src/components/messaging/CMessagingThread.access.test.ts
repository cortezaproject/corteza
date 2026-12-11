import { describe, expect, it, vi } from 'vitest'
import { defineComponent, h, nextTick } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { createI18n } from 'vue-i18n'
import { useChatStore } from '../../stores/useChatStore'
import CMessagingThread from './CMessagingThread.vue'
import { WithConversations } from './galleryFixture'

const READ_ONLY = 'Your access lets you read this conversation, but not send messages in it.'

Element.prototype.scrollIntoView ??= () => {}

// Room 10 of the gallery, its three messages the last of them the reader's
// own, with the room saying what the reader's access lets them do.
async function thread(may: { canSend?: boolean; canEdit?: boolean; canDelete?: boolean }) {
  const Host = defineComponent({
    setup: () => () =>
      h(WithConversations, { active: true }, () => {
        Object.assign(useChatStore().rooms.find((r: any) => r.roomID === '10')!, may)
        return h(CMessagingThread, { roomID: '10' })
      }),
  })
  const wrapper = mount(Host, {
    global: {
      plugins: [
        createPinia(),
        createI18n({
          legacy: false,
          locale: 'en',
          missingWarn: false,
          fallbackWarn: false,
          messages: { en: { messaging: { thread: { readOnly: READ_ONLY } } } },
        }),
      ],
      provide: {
        $SystemAPI: {
          baseURL: '',
          chatRead: vi.fn(async () => ({})),
          chatMessageList: vi.fn(async () => ({ set: [], filter: {} })),
        },
      },
    },
  })
  await vi.dynamicImportSettled()
  await flushPromises()
  await nextTick()
  return wrapper
}

const bars = (w: any) => w.findAll('[data-testid="messaging-message-actions"]')
const own = (w: any) => bars(w).at(-1)!

describe('CMessagingThread, by what the person may do', () => {
  it('lets someone who may send, edit and delete do all of it', async () => {
    const w = await thread({ canSend: true, canEdit: true, canDelete: true })
    expect(w.find('[data-testid="messaging-read-only"]').exists()).toBe(false)
    expect(w.find('[data-testid="mention-box-input"]').exists()).toBe(true)
    expect(own(w).find('[data-testid="messaging-message-react"]').exists()).toBe(true)
    expect(own(w).find('[data-testid="messaging-message-edit"]').exists()).toBe(true)
    expect(own(w).find('[data-testid="messaging-message-delete"]').exists()).toBe(true)
  })

  it('says why in place of the message box when the person may not send', async () => {
    const w = await thread({ canSend: false, canEdit: true, canDelete: true })
    expect(w.find('[data-testid="messaging-read-only"]').text()).toBe(READ_ONLY)
    expect(w.find('textarea').exists()).toBe(false)
    expect(w.find('[data-testid="messaging-message-react"]').exists()).toBe(false)
    expect(w.find('[data-testid="messaging-message-reply"]').exists()).toBe(false)
    // their own message can still be edited and deleted
    expect(own(w).find('[data-testid="messaging-message-edit"]').exists()).toBe(true)
    expect(own(w).find('[data-testid="messaging-message-delete"]').exists()).toBe(true)
  })

  it('leaves out Edit and Delete the person may not use', async () => {
    const w = await thread({ canSend: true, canEdit: false, canDelete: false })
    expect(w.find('[data-testid="messaging-message-edit"]').exists()).toBe(false)
    expect(w.find('[data-testid="messaging-message-delete"]').exists()).toBe(false)
    expect(own(w).find('[data-testid="messaging-message-react"]').exists()).toBe(true)
  })

  it('offers no actions at all to someone who may only read', async () => {
    const w = await thread({ canSend: false, canEdit: false, canDelete: false })
    expect(bars(w)).toHaveLength(0)
  })
})
