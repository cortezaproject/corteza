import { describe, expect, it, vi } from 'vitest'
import { defineComponent, h, nextTick } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { createI18n } from 'vue-i18n'
import { useChatStore } from '../../stores/useChatStore'
import { useStatusStore } from '../../stores/useStatusStore'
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
  // Example: the owner of a room sees People and Name and icon and can leave;
  // a private conversation has People and Notifications, and no Leave.
  it('offers a row for each page the reader may open', async () => {
    const w = within(() => h(CMessagingRoomPanel, { roomID: '10', title: 'Service desk' }))
    await settle()
    expect(w.find('[data-testid="messaging-room-panel"]').attributes('data-page')).toBe('summary')
    expect(w.text()).toContain('Service desk')
    expect(rows(w)).toEqual([
      'messaging-room-row-people',
      'messaging-room-row-notifications',
      'messaging-room-row-room',
    ])
    expect(w.find('[data-testid="messaging-leave"]').exists()).toBe(true)

    useChatStore().rooms[0].canSetAssistant = true
    await settle()
    expect(rows(w)).toEqual([
      'messaging-room-row-people',
      'messaging-room-row-notifications',
      'messaging-room-row-assistant',
      'messaging-room-row-room',
    ])

    const direct = within(() => h(CMessagingRoomPanel, { roomID: '11' }))
    await settle()
    expect(rows(direct)).toEqual(['messaging-room-row-people', 'messaging-room-row-notifications'])
    expect(direct.find('[data-testid="messaging-leave"]').exists()).toBe(false)
  })

  // TL;DR: the Notifications row says the reader's level and its page saves
  // each choice as it is made.
  // Example: the row reads "Mentions and replies"; on its page, picking
  // Muted sends level "muted" with emails on, and the row then reads "Muted".
  it('shows how the room reaches the reader and saves another choice', async () => {
    const w = within(() => h(CMessagingRoomPanel, { roomID: '10' }))
    await settle()
    const store = useChatStore()
    const save = vi
      .spyOn(store, 'setNotifications')
      .mockImplementation(async (_id: string, level: string) => {
        store.rooms[0].notify = level
      })
    store.rooms[0].emailsOn = true
    await settle()
    expect(w.find('[data-testid="messaging-room-notify-level"]').text()).toBe(
      'messaging.details.notifications.mentions',
    )

    await w.find('[data-testid="messaging-room-row-notifications"]').trigger('click')
    await settle()
    expect(w.find('[data-testid="messaging-room-panel"]').attributes('data-page')).toBe(
      'notifications',
    )
    await w.find('[data-choice="muted"] input').setValue(true)
    await settle()
    expect(save).toHaveBeenCalledWith('10', 'muted', true)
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

  // TL;DR: a page starts with its fields, no line describing the page.
  // Example: the owner's People, @Human and Name and icon each open on their
  // fields.
  it('opens a page on its fields, with no line describing it', async () => {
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
  })

  // TL;DR: each person's role shows as a pill, and the menu offers what the
  // reader's own role allows.
  // Example: Dana, the owner, may make Maja a moderator or an owner, or
  // remove her, and has no menu on herself while she is the only owner; as a
  // moderator she may only remove Maja, a member, and nothing about Luka, an
  // owner; as a member she has no menu at all.
  // TL;DR: the room's assistant picker names the instance's assistant as its
  // default choice and does not list it twice.
  it("names the instance's assistant as the room's default choice", async () => {
    const agents = {
      set: [
        {
          agentID: '1',
          status: 'active',
          handle: 'human_assistant',
          meta: { short: '@Human Assistant' },
        },
        { agentID: '2', status: 'active', handle: 'guide', meta: { short: 'Guide' } },
      ],
    }
    const Host = defineComponent({
      setup: () => () =>
        h(WithConversations, { active: true }, () => h(CMessagingRoomPanel, { roomID: '10' })),
    })
    const w = mount(Host, {
      global: {
        plugins: [createPinia(), i18n()],
        provide: { $SystemAPI: { ...api(), agentList: vi.fn(async () => agents) } },
      },
    })
    await settle()
    useChatStore().rooms[0].canSetAssistant = true
    await settle()
    await w.find('[data-testid="messaging-room-row-assistant"]').trigger('click')
    await settle()
    const select = w
      .find('[data-testid="messaging-room-assistant"]')
      .findComponent({ name: 'CInputSelect' })
    expect(select.props('options').map((o: any) => o.label)).toEqual(['@Human Assistant', 'Guide'])
  })

  it("shows roles and offers what the reader's role allows", async () => {
    const w = within(() => h(CMessagingRoomPanel, { roomID: '10' }))
    await settle()
    await w.find('[data-testid="messaging-room-row-people"]').trigger('click')
    await settle()

    const roles = () =>
      w.findAll('[data-testid="messaging-room-member-role"]').map((p: any) => p.text())
    const menus = () =>
      w
        .findAll('[data-testid="messaging-room-member"]')
        .map((row: any) => row.find('[data-testid="messaging-room-member-menu"]').exists())
    const offered = async (row: number) => {
      await w.findAll('[data-testid="messaging-room-member-menu"]')[row].trigger('click')
      await settle()
      return (w.findComponent({ name: 'Menu' }).props('model') as any[])
        .filter(i => !i.separator)
        .map(i => i.key)
    }

    expect(roles()).toEqual([
      'messaging.details.roles.owner',
      'messaging.details.roles.member',
      'messaging.details.roles.member',
    ])
    expect(menus()).toEqual([false, true, true])
    expect(await offered(0)).toEqual(['owner', 'moderator', 'remove'])

    const room = useChatStore().rooms[0]
    room.members[0].role = 'moderator'
    room.members[2].role = 'owner'
    room.canSetRoles = false
    await settle()
    // owners, then moderators, then members: Luka, Dana, Maja
    expect(roles()).toEqual([
      'messaging.details.roles.owner',
      'messaging.details.roles.moderator',
      'messaging.details.roles.member',
    ])
    expect(menus()).toEqual([false, false, true])
    expect(await offered(0)).toEqual(['remove'])

    room.members[0].role = 'member'
    room.canManageMembers = false
    await settle()
    expect(menus()).toEqual([false, false, false])
  })

  // TL;DR: a role chosen from the menu goes to the server for that person.
  // Example: Dana makes Maja a moderator.
  it('gives the role picked from the menu', async () => {
    const w = within(() => h(CMessagingRoomPanel, { roomID: '10' }))
    await settle()
    const chat = useChatStore()
    const setMemberRole = vi.spyOn(chat, 'setMemberRole').mockResolvedValue(undefined)
    await w.find('[data-testid="messaging-room-row-people"]').trigger('click')
    await settle()
    await w.findAll('[data-testid="messaging-room-member-menu"]')[0].trigger('click')
    await settle()
    const items = w.findComponent({ name: 'Menu' }).props('model') as any[]
    items.find(i => i.key === 'moderator').command()
    await settle()
    expect(setMemberRole).toHaveBeenCalledWith('10', '2', 'moderator')
  })

  // TL;DR: the people page shows whether each other person is online or
  // away, and asks about them only while it is open.
  // Example: Maja online, Luka away, the reader's own avatar without a dot.
  it("shows each other person's online or away dot on the people page", async () => {
    const w = within(() => h(CMessagingRoomPanel, { roomID: '10' }))
    await settle()
    const status = useStatusStore()
    expect(status.watched).toEqual([])

    await w.find('[data-testid="messaging-room-row-people"]').trigger('click')
    await settle()
    expect(status.watched).toEqual(['1', '2', '3'])
    status.handleRealtime({
      '@type': 'status',
      '@value': {
        people: [
          { id: '2', status: 'online' },
          { id: '3', status: 'away' },
        ],
      },
    })
    await settle()
    const dots = w
      .findAll('[data-testid="messaging-room-member"]')
      .map((m: any) => m.find('[data-avatar-part="status"]'))
      .map((d: any) => (d.exists() ? d.attributes('data-status') : ''))
    expect(dots).toEqual(['', 'online', 'away'])
  })

  // TL;DR: what the reader may not change is not offered at all.
  // Example: an owner sees the Name and icon row; once the room says its
  // name is not theirs to change, the row is gone.
  it('leaves out the name and icon for a reader who cannot change them', async () => {
    const w = within(() => h(CMessagingRoomPanel, { roomID: '10' }))
    await settle()
    expect(rows(w)).toContain('messaging-room-row-room')
    useChatStore().rooms[0].canUpdate = false
    await settle()
    expect(rows(w)).not.toContain('messaging-room-row-room')
  })

  // TL;DR: Leave room asks in a dialog; a refusal stays in it, and leaving
  // closes it.
  // Example: Dana clicks Leave room, the dialog opens; the first try fails
  // and says so; the second leaves.
  it('asks in a dialog before leaving', async () => {
    const w = within(() => h(CMessagingRoomPanel, { roomID: '10' }))
    await settle()
    const chat = useChatStore()
    const removeMember = vi
      .spyOn(chat, 'removeMember')
      .mockRejectedValueOnce(new Error('no way'))
      .mockResolvedValueOnce(undefined)
    const dialog = () => w.findComponent({ name: 'Dialog' })
    expect(dialog().props('visible')).toBe(false)

    await w.find('[data-testid="messaging-leave"]').trigger('click')
    await settle()
    expect(dialog().props('visible')).toBe(true)

    const confirm = () =>
      document.querySelector('[data-testid="messaging-leave-confirm-button"]') as HTMLElement
    confirm().click()
    await settle()
    expect(removeMember).toHaveBeenCalledWith('10', '1')
    expect(dialog().props('visible')).toBe(true)
    expect(document.body.textContent).toContain('no way')

    confirm().click()
    await settle()
    expect(removeMember).toHaveBeenCalledTimes(2)
    expect(dialog().props('visible')).toBe(false)
  })

  // TL;DR: a private conversation's People page starts a new private
  // conversation with its people; the one it started from stays as it is.
  // Example: in the conversation with Luka, Add people opens New conversation
  // with Luka picked and no kind switch; Start asks for a private one with
  // Luka. A room's People page has no such button.
  it("starts a new private conversation from a private conversation's people", async () => {
    const w = within(() => h(CMessagingRoomPanel, { roomID: '11', title: 'Luka' }))
    await settle()
    const chat = useChatStore()
    const createRoom = vi
      .spyOn(chat, 'createRoom')
      .mockResolvedValue({ roomID: '12', kind: 'direct', members: [] } as any)
    await w.find('[data-testid="messaging-room-row-people"]').trigger('click')
    await settle()
    expect(w.findComponent({ name: 'CMessagingNewDialog' }).exists()).toBe(false)

    await w.find('[data-testid="messaging-direct-add"]').trigger('click')
    await settle()
    const dialog = w.findComponent({ name: 'CMessagingNewDialog' })
    expect(dialog.props('from')).toEqual({ roomID: '11', title: 'Luka' })
    expect(dialog.props('people')).toEqual(['3'])
    expect(document.querySelector('[data-test-id^="messaging-new-kind"]')).toBeNull()
    expect(document.body.textContent).toContain('messaging.new.fromHelp')
    ;(document.querySelector('[data-testid="messaging-new-create"]') as HTMLElement).click()
    await settle()
    expect(createRoom).toHaveBeenCalledWith('direct', '', ['3'], '', '')
    expect(chat.activeRoomID).toBe('12')
    expect(chat.findRoom('11')?.members).toHaveLength(2)

    const room = within(() => h(CMessagingRoomPanel, { roomID: '10' }))
    await settle()
    await room.find('[data-testid="messaging-room-row-people"]').trigger('click')
    await settle()
    expect(room.find('[data-testid="messaging-direct-add"]').exists()).toBe(false)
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
