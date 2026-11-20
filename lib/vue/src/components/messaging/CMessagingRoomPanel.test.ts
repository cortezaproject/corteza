import { describe, expect, it, vi } from 'vitest'
import { defineComponent, h, nextTick } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { createI18n } from 'vue-i18n'
import { useChatStore } from '../../stores/useChatStore'
import CMessagingRoomPanel from './CMessagingRoomPanel.vue'
import CMessagingThread from './CMessagingThread.vue'
import { WithConversations } from './galleryFixture'

const i18n = () =>
  createI18n({ legacy: false, locale: 'en', missingWarn: false, fallbackWarn: false })

const api = () => ({
  baseURL: '',
  chatRead: vi.fn(async () => ({})),
  chatMessageList: vi.fn(async () => ({ set: [], filter: {} })),
  agentList: vi.fn(async () => ({ set: [] })),
})

// A block inside the gallery's two conversations: room 10 the reader owns,
// private 11 with Luka.
function within(render: () => any) {
  const Host = defineComponent({
    setup: () => () => h(WithConversations, { active: true }, render),
  })
  return mount(Host, {
    global: { plugins: [createPinia(), i18n()], provide: { $SystemAPI: api() } },
  })
}

const settle = async () => {
  await flushPromises()
  await nextTick()
}

Element.prototype.scrollIntoView ??= () => {}

const rows = (w: any) =>
  w.findAll('[data-testid^="messaging-room-row-"]').map((r: any) => r.attributes('data-testid'))

describe('CMessagingRoomPanel', () => {
  // TL;DR: the summary offers a row for each page the reader may open.
  // Example: the owner of a room sees People and Name and icon; in a private
  // conversation only People, and both can leave.
  it('offers a row for each page the reader may open', async () => {
    const w = within(() => h(CMessagingRoomPanel, { roomID: '10', title: 'Service desk' }))
    await settle()
    expect(w.find('[data-testid="messaging-room-panel"]').attributes('data-page')).toBe('summary')
    expect(w.text()).toContain('Service desk')
    expect(rows(w)).toEqual(['messaging-room-row-people', 'messaging-room-row-room'])
    expect(w.find('[data-testid="messaging-leave"]').exists()).toBe(true)

    useChatStore().rooms[0].canSetAssistant = true
    await settle()
    expect(rows(w)).toEqual([
      'messaging-room-row-people',
      'messaging-room-row-assistant',
      'messaging-room-row-room',
    ])

    const direct = within(() => h(CMessagingRoomPanel, { roomID: '11' }))
    await settle()
    expect(rows(direct)).toEqual(['messaging-room-row-people'])
    expect(direct.find('[data-testid="messaging-leave"]').exists()).toBe(true)
  })

  // TL;DR: its header is drawn like the topbar's sidebars, with the ⓘ that
  // opens it.
  // Example: an info icon on a soft tile comes before "Room details".
  it("heads itself like the topbar's sidebars, with the ⓘ that opens it", async () => {
    const w = within(() => h(CMessagingRoomPanel, { roomID: '10' }))
    await settle()
    const tile = w.find('[data-testid="messaging-room-panel-tile"]')
    expect(tile.exists()).toBe(true)
    expect(tile.element.nextElementSibling?.tagName).toBe('H2')
    expect(tile.find('.pi-info-circle').exists()).toBe(true)
  })

  // TL;DR: a page starts with its fields, no line describing the page; only a
  // reader who may not change the room is told why.
  // Example: the owner's Name and icon opens on Room name; a member's opens on
  // the read-only note.
  it('opens a page on its fields, noting only why a reader may not change them', async () => {
    const w = within(() => h(CMessagingRoomPanel, { roomID: '10' }))
    await settle()
    const captionsOn = async (row: string) => {
      await w.find(`[data-testid="messaging-room-row-${row}"]`).trigger('click')
      await settle()
      const n = w.findAll('[data-testid="messaging-room-body"] > div > p.text-caption').length
      await w.find('[data-testid="messaging-room-back"]').trigger('click')
      await settle()
      return n
    }
    useChatStore().rooms[0].canSetAssistant = true
    await settle()
    expect(await captionsOn('people')).toBe(0)
    expect(await captionsOn('assistant')).toBe(0)
    expect(await captionsOn('room')).toBe(0)

    useChatStore().rooms[0].canUpdate = false
    await settle()
    expect(await captionsOn('room')).toBe(1)
  })

  // TL;DR: a row opens its page in the panel, and the arrow leads back.
  // Example: People lists the three members; back shows the summary again.
  it('opens a page in the panel and leads back to the summary', async () => {
    const w = within(() => h(CMessagingRoomPanel, { roomID: '10' }))
    await settle()
    expect(w.find('[data-testid="messaging-room-back"]').exists()).toBe(false)
    await w.find('[data-testid="messaging-room-row-people"]').trigger('click')
    await settle()
    const panel = () => w.find('[data-testid="messaging-room-panel"]')
    expect(panel().attributes('data-page')).toBe('people')
    expect(w.findAll('[data-testid="messaging-room-member"]')).toHaveLength(3)
    await w.find('[data-testid="messaging-room-back"]').trigger('click')
    await settle()
    expect(panel().attributes('data-page')).toBe('summary')
  })

  // TL;DR: Name and icon saves from the header, only once something changed.
  // Example: renaming to "Desk" enables Save, which hands the store the name.
  it('saves a new name from the header', async () => {
    const w = within(() => h(CMessagingRoomPanel, { roomID: '10' }))
    await settle()
    const chat = useChatStore()
    const updateRoom = vi.spyOn(chat, 'updateRoom').mockResolvedValue(undefined as any)
    expect(w.find('[data-testid="messaging-room-save"]').exists()).toBe(false)
    await w.find('[data-testid="messaging-room-row-room"]').trigger('click')
    await settle()
    const save = () => w.find('[data-testid="messaging-room-save"]')
    expect(save().attributes('disabled')).toBeDefined()
    await w.find('[data-testid="messaging-room-name"]').setValue('Desk')
    expect(save().attributes('disabled')).toBeUndefined()
    await save().trigger('click')
    await settle()
    expect(updateRoom).toHaveBeenCalledWith('10', 'Desk', '', '')
  })

  // TL;DR: in a drawer the summary leads back to the conversation; beside
  // one it closes.
  // Example: swap shows ← and no ✕; either one asks to close.
  it('leads back to the conversation in a drawer, and closes beside one', async () => {
    const onClose = vi.fn()
    const swap = within(() => h(CMessagingRoomPanel, { roomID: '10', swap: true, onClose }))
    await settle()
    expect(swap.find('[data-testid="messaging-room-close"]').exists()).toBe(false)
    await swap.find('[data-testid="messaging-room-back"]').trigger('click')
    expect(onClose).toHaveBeenCalledTimes(1)

    const beside = within(() => h(CMessagingRoomPanel, { roomID: '10', onClose }))
    await settle()
    await beside.find('[data-testid="messaging-room-close"]').trigger('click')
    expect(onClose).toHaveBeenCalledTimes(2)
  })
})

describe('the details in a thread', () => {
  const body = (w: any) => w.find('[data-testid="messaging-messages"]')

  // TL;DR: ⓘ follows the conversation's name; the host's own buttons keep to
  // the header's end.
  // Example: in a drawer the header reads tile, name, ⓘ, then ↗ and ✕.
  it("puts ⓘ right after the conversation's name", async () => {
    const w = within(() =>
      h(CMessagingThread, { roomID: '10' }, { actions: () => h('button', { id: 'close' }) }),
    )
    await settle()
    const info = w.find('[data-testid="messaging-details"]').element
    expect(info.previousElementSibling?.getAttribute('data-testid')).toBe('messaging-thread-title')
    const actions = info.nextElementSibling as HTMLElement
    expect(actions.querySelector('#close')).not.toBeNull()
    expect(actions.classList.contains('ms-auto')).toBe(true)
  })

  // TL;DR: ⓘ opens the details beside the conversation, pressed while open.
  // Example: the messages stay in view next to the panel; a second press
  // closes it.
  it('opens the details beside the conversation', async () => {
    const w = within(() => h(CMessagingThread, { roomID: '10' }))
    await settle()
    const info = () => w.find('[data-testid="messaging-details"]')
    expect(info().attributes('aria-pressed')).toBe('false')
    await info().trigger('click')
    await settle()
    expect(w.find('[data-testid="messaging-room-panel"]').exists()).toBe(true)
    expect(info().attributes('aria-pressed')).toBe('true')
    expect(body(w).isVisible()).toBe(true)
    await info().trigger('click')
    await settle()
    expect(w.find('[data-testid="messaging-room-panel"]').exists()).toBe(false)
  })

  // TL;DR: in a drawer the details take the conversation's place.
  // Example: with detailsSwap the messages are hidden until the way back.
  it("puts the details in the conversation's place in a drawer", async () => {
    const w = within(() => h(CMessagingThread, { roomID: '10', detailsSwap: true }))
    await settle()
    await w.find('[data-testid="messaging-details"]').trigger('click')
    await settle()
    expect(w.find('[data-testid="messaging-room-panel"]').exists()).toBe(true)
    expect(body(w).isVisible()).toBe(false)
    await w.find('[data-testid="messaging-room-back"]').trigger('click')
    await settle()
    expect(w.find('[data-testid="messaging-room-panel"]').exists()).toBe(false)
    expect(body(w).isVisible()).toBe(true)
  })
})
