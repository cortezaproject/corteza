import { describe, expect, it, vi } from 'vitest'
import { defineComponent, h, nextTick } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { createI18n } from 'vue-i18n'
import { useChatStore } from '../../stores/useChatStore'
import CMessagingNewDialog from './CMessagingNewDialog.vue'
import { WithConversations } from './galleryFixture'

const i18n = () =>
  createI18n({ legacy: false, locale: 'en', missingWarn: false, fallbackWarn: false })

const api = () => ({
  baseURL: '',
  chatRead: vi.fn(async () => ({})),
  chatMessageList: vi.fn(async () => ({ set: [], filter: {} })),
})

function open(props: Record<string, any> = {}) {
  const Host = defineComponent({
    setup: () => () =>
      h(WithConversations, { active: true }, () =>
        h(CMessagingNewDialog, { visible: true, ...props }),
      ),
  })
  return mount(Host, {
    global: { plugins: [createPinia(), i18n()], provide: { $SystemAPI: api() } },
  })
}

const settle = async () => {
  await flushPromises()
  await nextTick()
}

const create = () =>
  document.querySelector('[data-testid="messaging-new-create"]') as HTMLButtonElement

describe('CMessagingNewDialog', () => {
  // TL;DR: a private conversation starts with nobody picked, as the
  // person's conversation with only themselves.
  // Example: New conversation opens on Private conversation; Start is
  // enabled with nobody picked and asks for a private one with nobody else.
  it('starts a private conversation with nobody else picked', async () => {
    const w = open()
    await settle()
    const chat = useChatStore()
    const createRoom = vi
      .spyOn(chat, 'createRoom')
      .mockResolvedValue({ roomID: '12', kind: 'direct', members: [] } as any)
    expect(document.querySelector('[data-test-id^="messaging-new-kind"]')).not.toBeNull()
    expect(document.body.textContent).toContain('messaging.new.directHelp')
    expect(create().disabled).toBe(false)
    create().click()
    await settle()
    expect(createRoom).toHaveBeenCalledWith('direct', '', [], '', '')
    expect(chat.activeRoomID).toBe('12')
    w.unmount()
  })

  // TL;DR: started from a private conversation, it needs someone picked.
  // Example: from the conversation with Luka, taking Luka out leaves Start
  // disabled.
  it('needs someone picked when it starts from a private conversation', async () => {
    const w = open({ from: { roomID: '11', title: 'Luka' }, people: [] })
    await settle()
    expect(create().disabled).toBe(true)
    w.unmount()
  })
})
