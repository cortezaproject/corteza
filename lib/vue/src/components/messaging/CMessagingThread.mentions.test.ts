import { describe, expect, it, vi } from 'vitest'
import { defineComponent, h, nextTick } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { createI18n } from 'vue-i18n'
import { useChatStore } from '../../stores/useChatStore'
import CMessagingThread from './CMessagingThread.vue'
import { WithConversations } from './galleryFixture'

Element.prototype.scrollIntoView ??= () => {}

const member = (userID: string) => ({ userID, role: 'member', createdAt: '2026-11-16T10:00:00Z' })

// A gallery conversation on screen, changed by `change` first, with the
// instance's settings answering from `settings`.
async function listFor(
  roomID: string,
  change = (_r: any) => {},
  settings: Record<string, any> = {},
) {
  const Host = defineComponent({
    setup: () => () =>
      h(WithConversations, { active: true }, () => {
        const chat = useChatStore()
        change(chat.rooms.find((r: any) => r.roomID === roomID))
        chat.activeRoomID = roomID
        return h(CMessagingThread, { roomID })
      }),
  })
  const w = mount(Host, {
    global: {
      plugins: [
        createPinia(),
        createI18n({ legacy: false, locale: 'en', missingWarn: false, fallbackWarn: false }),
      ],
      provide: {
        $Settings: {
          get: (key: string, fallback: any) => (key in settings ? settings[key] : fallback),
        },
        $SystemAPI: {
          baseURL: '',
          chatRead: vi.fn(async () => ({})),
          chatMessageList: vi.fn(async () => ({ set: [], filter: {} })),
        },
      },
    },
  })
  await flushPromises()
  await nextTick()
  return w.findComponent({ name: 'CChatComposer' }).props('mentionable') as any[]
}

const everyone = (list: any[]) => list.find(p => p.label === 'room')

// TL;DR: @room is offered wherever it means more than one other person, while
// the instance keeps room mentions on.
// Example: a room and a private conversation with Maja and Luka offer it; one
// with Luka alone does not; with room mentions off neither does.
describe('CMessagingThread, @room in the @ list', () => {
  it('offers @room in a room', async () => {
    const list = await listFor('10')
    expect(everyone(list)?.hint).toBe('messaging.mentions.everyone')
  })

  it('offers @room in a private conversation with two or more others', async () => {
    const list = await listFor('11', r => r.members.push(member('2')))
    expect(everyone(list)?.hint).toBe('messaging.mentions.everyoneHere')
    expect(everyone(list)?.room?.roomID).toBe('11')
  })

  it('leaves @room out of a private conversation with one other person', async () => {
    expect(everyone(await listFor('11'))).toBeUndefined()
  })

  it('leaves @room out while the instance turns room mentions off', async () => {
    const off = { 'messaging.roomMentionsDisabled': true }
    expect(everyone(await listFor('10', undefined, off))).toBeUndefined()
    expect(everyone(await listFor('11', r => r.members.push(member('2')), off))).toBeUndefined()
  })
})
