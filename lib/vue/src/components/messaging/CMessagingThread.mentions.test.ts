import { describe, expect, it, vi } from 'vitest'
import { defineComponent, h, nextTick } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { createI18n } from 'vue-i18n'
import { useChatStore } from '../../stores/useChatStore'
import { ASSISTANT, ASSISTANT_PICK } from '../../utils/mentions'
import CMessagingThread from './CMessagingThread.vue'
import { WithConversations } from './galleryFixture'

Element.prototype.scrollIntoView ??= () => {}
;(globalThis as any).CSS ??= { escape: (s: string) => s }

const member = (userID: string) => ({ userID, role: 'member', createdAt: '2026-11-16T10:00:00Z' })

// A gallery conversation on screen, changed by `change` first, with the
// instance's settings answering from `settings`.
async function mountRoom(
  roomID: string,
  change = (_r: any) => {},
  settings: Record<string, any> = {},
  messages: any[] = [],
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
          chatMessageList: vi.fn(async () => ({ set: messages, filter: {} })),
        },
      },
    },
  })
  await flushPromises()
  await nextTick()
  return w
}

async function listFor(
  roomID: string,
  change = (_r: any) => {},
  settings: Record<string, any> = {},
) {
  const w = await mountRoom(roomID, change, settings)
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

const chipOf = (id: string, label: string) =>
  `<span data-type="mention" class="mention" data-id="${id}" data-label="${label}" data-mention-suggestion-char="@">@${label}</span>`

// TL;DR: a chip in a message is drawn as its face and the name without its
// "@": @Human as the answering agent's face, the @ logo making the "@", and
// @room as the room's tile.
// Example: "@Human ask @room" in Service desk shows the logo before the
// assistant's name and the room's initials SD on a square before room.
describe('CMessagingThread, mention chips in a message', () => {
  const body = `<p>${chipOf(ASSISTANT, ASSISTANT_PICK.label)} ask ${chipOf('0', 'room')}</p>`
  const msg = {
    messageID: '900',
    roomID: '10',
    seq: 4,
    createdBy: '2',
    body,
    createdAt: new Date().toISOString(),
  }
  const withMessage = () => {
    const th = useChatStore().threads['10']
    if (!th.messages.some((m: any) => m.messageID === msg.messageID)) th.messages.push(msg)
  }

  it('draws @Human with the shipped logo and @room with the room tile, without the @', async () => {
    const w = await mountRoom('10', r => {
      r.assistantFace = { system: 'human_assistant' }
      withMessage()
    })
    const chips = w.findAll('.message-body .mention')
    expect(chips.map(c => c.element.textContent)).toEqual([ASSISTANT_PICK.label, 'SDroom'])
    expect(chips[0].find('img.mention-avatar').attributes('src')).toMatch(/^data:image\/svg\+xml,/)
    expect(chips[1].find('.mention-avatar').classes()).toContain('is-square')
    expect(chips[0].classes()).not.toContain('mention-assistant')
  })

  it("draws @Human for another agent with that agent's own icon", async () => {
    const w = await mountRoom('10', r => {
      r.assistantFace = { icon: 'pi pi-bolt', color: 'blue' }
      withMessage()
    })
    expect(w.find('.message-body .mention .mention-avatar i').classes()).toEqual(['pi', 'pi-bolt'])
  })
})
