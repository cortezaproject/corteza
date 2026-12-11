import { afterEach, describe, expect, it, vi } from 'vitest'
import { defineComponent, h, nextTick } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { createI18n } from 'vue-i18n'
import { useChatStore } from '../../stores/useChatStore'
import { useRightSidebarStore } from '../../stores/useRightSidebarStore'
import { applyPageDirection } from '../../plugins/page-direction'
import CMessagingRoomPanel from './CMessagingRoomPanel.vue'
import CMessagingRooms from './CMessagingRooms.vue'
import CMessagingSidebar from './CMessagingSidebar.vue'
import CMessagingSidebarButton from './CMessagingSidebarButton.vue'
import CMessagingThread from './CMessagingThread.vue'
import { WithConversations } from './galleryFixture'

const ME = '1'

const i18n = () =>
  createI18n({
    legacy: false,
    locale: 'en',
    missingWarn: false,
    fallbackWarn: false,
    messages: {
      en: {
        messaging: {
          title: 'Messaging',
          button:
            'Messaging | Messaging, {count} conversation with unread messages | Messaging, {count} conversations with unread messages',
          details: { deactivated: 'Deactivated', roles: { owner: 'Owner', member: 'Member' } },
          thread: {
            announce: 'New message from {name}: {text}',
            inactive: "{name}'s account is no longer active.",
            inactivePeople: '{names} no longer have an active account.',
          },
        },
      },
    },
  })

const api = () => ({
  baseURL: '',
  chatRead: vi.fn(async () => ({})),
  // private 11 opens with two messages from Luka
  chatMessageList: vi.fn(async ({ roomID }: any) => ({
    set:
      roomID === '11'
        ? [3, 4].map(seq => ({
            messageID: String(200 + seq),
            roomID: '11',
            seq,
            body: `<p>message ${seq}</p>`,
            createdBy: '3',
            createdAt: new Date().toISOString(),
          }))
        : [],
    filter: {},
  })),
})

// The text a tooltip would show, kept on the element.
const keepTooltip = (el: HTMLElement, b: any) => {
  el.dataset.tooltip = typeof b.value === 'string' ? b.value : (b.value?.value ?? '')
}
const tooltipText = { mounted: keepTooltip, updated: keepTooltip }

// A messaging block inside the gallery's two conversations: room 10 open
// with three messages, the last one the reader's own; private 11 with Luka.
function within(render: () => any, opts: { attachTo?: HTMLElement; stubs?: any } = {}) {
  const Host = defineComponent({
    setup: () => () => h(WithConversations, { active: true }, render),
  })
  return mount(Host, {
    attachTo: opts.attachTo,
    global: {
      plugins: [createPinia(), i18n()],
      provide: { $SystemAPI: api() },
      stubs: opts.stubs,
      directives: { tooltip: tooltipText },
    },
  })
}

const arrived = (seq: number, createdBy: string, body: string, roomID = '10') => ({
  '@type': 'chatMessage',
  '@value': {
    roomID,
    message: {
      messageID: String(100 + seq),
      roomID,
      seq,
      body,
      createdBy,
      createdAt: new Date().toISOString(),
    },
  },
})

const settle = async () => {
  await vi.dynamicImportSettled()
  await flushPromises()
  await nextTick()
  await nextTick()
}

// jsdom lays nothing out, so nothing scrolls into view.
Element.prototype.scrollIntoView ??= () => {}

describe('the drawer, right to left', () => {
  afterEach(() => {
    applyPageDirection('ltr')
    vi.useRealTimers()
    vi.restoreAllMocks()
  })

  function drawer(rect: { left: number; right: number }) {
    vi.useFakeTimers()
    vi.spyOn(window, 'innerWidth', 'get').mockReturnValue(1400)
    vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockReturnValue({
      top: 60,
      height: 500,
      bottom: 560,
      width: rect.right - rect.left,
      x: rect.left,
      y: 60,
      ...rect,
      toJSON: () => ({}),
    } as DOMRect)
    return within(
      () => {
        useRightSidebarStore().open('messaging')
        return h(CMessagingSidebar)
      },
      {
        stubs: {
          teleport: true,
          CMessagingThread: true,
          CMessagingRooms: true,
          CResizeHandle: true,
        },
      },
    )
  }

  it('slides in from the end side in either direction', () => {
    const w = drawer({ left: 900, right: 1340 })
    // the test utils' own transition stub shows each transition's classes
    const [root, list] = w.findAll('transition-stub')
    expect(root.find('[data-testid="messaging-sidebar"]').exists()).toBe(true)
    expect(root.attributes('enterfromclass')).toContain('rtl:-translate-x-full')
    expect(root.attributes('leavetoclass')).toContain('rtl:-translate-x-full')
    expect(list.attributes('enterfromclass')).toContain('rtl:-translate-x-2')
  })

  it('places the list flush against the drawer’s start side', async () => {
    const ltr = drawer({ left: 900, right: 1340 })
    await vi.advanceTimersByTimeAsync(400)
    expect(ltr.find('[data-testid="messaging-list-panel"]').attributes('style')).toContain(
      'left: 620px',
    )
    ltr.unmount()

    applyPageDirection('rtl')
    const rtl = drawer({ left: 12, right: 452 })
    await vi.advanceTimersByTimeAsync(400)
    expect(rtl.find('[data-testid="messaging-list-panel"]').attributes('style')).toContain(
      'left: 452px',
    )
  })
})

describe('the topbar button', () => {
  it('says how many conversations hold unread messages, and only the eye reads the badge', async () => {
    const w = within(() => h(CMessagingSidebarButton))
    const chat = useChatStore()
    chat.rooms[1].unread = 3
    await nextTick()
    const button = w.find('[data-testid="messaging-button"]')
    expect(button.attributes('aria-label')).toBe('Messaging, 1 conversation with unread messages')
    // the tooltip only names the button
    expect(button.attributes('data-tooltip')).toBe('Messaging')
    expect(w.find('[data-testid="messaging-unread"]').text()).toBe('1')
    expect(w.find('[data-testid="messaging-unread"]').attributes('aria-hidden')).toBe('true')

    chat.rooms[1].unread = 0
    await nextTick()
    expect(button.attributes('aria-label')).toBe('Messaging')
  })

  it('badges up to nine conversations and 9+ above, while its name keeps the exact count', async () => {
    const w = within(() => h(CMessagingSidebarButton))
    const chat = useChatStore()
    const badge = () => w.find('[data-testid="messaging-unread"]')
    const more = (n: number) =>
      Array.from({ length: n }, (_, i) => ({ ...chat.rooms[1], roomID: `x${i}`, unread: 2 }))
    // the fixture's own room 11 already holds unread messages
    chat.rooms = [...chat.rooms, ...more(8)]
    await nextTick()
    expect(badge().text()).toBe('9')

    chat.rooms = [...chat.rooms, ...more(3).map((r, i) => ({ ...r, roomID: `y${i}` }))]
    await nextTick()
    expect(badge().text()).toBe('9+')
    expect(badge().html()).not.toContain('danger')
    expect(w.find('[data-testid="messaging-button"]').attributes('aria-label')).toBe(
      'Messaging, 12 conversations with unread messages',
    )
  })
})

describe('the list of conversations', () => {
  it('marks the open conversation current and opens one on Space or Enter', async () => {
    const w = within(() => h(CMessagingRooms))
    await settle()
    const rows = () => w.findAll('[data-testid="messaging-room"]')
    expect(rows().map(r => r.attributes('aria-current'))).toEqual(['true', undefined])

    await rows()[1].trigger('keydown', { key: ' ' })
    expect(useChatStore().activeRoomID).toBe('11')
    expect(rows().map(r => r.attributes('aria-current'))).toEqual([undefined, 'true'])

    await rows()[0].trigger('keydown', { key: 'Enter' })
    expect(useChatStore().activeRoomID).toBe('10')
  })
  it('gives a name that fades its whole self in a tooltip, and a short one none', async () => {
    const proto = HTMLElement.prototype
    const scroll = Object.getOwnPropertyDescriptor(proto, 'scrollWidth')
    // jsdom lays nothing out: a name of 30 letters or more overflows here
    Object.defineProperty(proto, 'scrollWidth', {
      configurable: true,
      get() {
        const el = this as unknown as HTMLElement
        return el.dataset.testid === 'messaging-room-title' && el.textContent!.trim().length >= 30
          ? 400
          : 0
      },
    })
    try {
      const w = within(() => h(CMessagingRooms))
      await settle()
      useChatStore().rooms.find((r: any) => r.roomID === '10')!.name =
        'A room name that is far too long for its line'
      await settle()
      const rows = w.findAll('[data-testid="messaging-room"]')
      const long = rows.find(r => r.attributes('data-room-id') === '10')!
      const short = rows.find(r => r.attributes('data-room-id') !== '10')!
      expect(long.attributes('data-faded')).toBe('true')
      expect(short.attributes('data-faded')).toBeUndefined()
    } finally {
      if (scroll) Object.defineProperty(proto, 'scrollWidth', scroll)
      else delete (proto as any).scrollWidth
    }
  })

  it('names each conversation on one fading line, without its last message', async () => {
    const w = within(() => h(CMessagingRooms))
    await settle()
    const row = w.findAll('[data-testid="messaging-room"]')[0]
    expect(row.classes()).toContain('items-center')
    const title = row.find('[data-testid="messaging-room-title"]')
    expect(title.classes()).toEqual(expect.arrayContaining(['room-fade', 'whitespace-nowrap']))
    expect(row.find('.text-caption').exists()).toBe(false)
  })

  it('sets a read conversation regular and an unread one semibold, counting up to 9+', async () => {
    const w = within(() => h(CMessagingRooms))
    await settle()
    const row = (id: string) =>
      w.findAll('[data-testid="messaging-room"]').find(r => r.attributes('data-room-id') === id)!
    const title = (id: string) => row(id).find('[data-testid="messaging-room-title"]').classes()
    expect(title('10')).toContain('font-normal')
    expect(title('10')).not.toContain('font-medium')
    expect(title('11')).toContain('font-semibold')
    expect(row('11').find('[data-testid="messaging-room-unread"]').text()).toBe('2')

    useChatStore().rooms.find((r: any) => r.roomID === '11')!.unread = 12
    await settle()
    expect(row('11').find('[data-testid="messaging-room-unread"]').text()).toBe('9+')
    expect(row('11').find('[data-testid="messaging-room-unread"]').attributes('data-tone')).toBe(
      'primary',
    )
  })
})

describe('the thread', () => {
  const thread = (roomID = '10') =>
    within(() => h(CMessagingThread, { roomID }), { attachTo: document.body })

  const announced = (w: any) => w.find('[data-testid="messaging-announce"]')

  it('announces a message someone else sends, once, and not the history', async () => {
    const w = thread()
    await settle()
    const region = announced(w)
    expect(region.attributes('aria-live')).toBe('polite')
    expect(region.classes()).toContain('sr-only')
    expect(region.text()).toBe('')

    const chat = useChatStore()
    chat.handleRealtime(arrived(4, '2', '<p>Rerun is done.</p>'))
    await settle()
    expect(region.text()).toBe('New message from Maja Kovač: Rerun is done.')

    // the reader's own message is not announced
    chat.handleRealtime(arrived(5, ME, '<p>Thanks.</p>'))
    await settle()
    expect(region.text()).toBe('New message from Maja Kovač: Rerun is done.')

    // a page of history landing before what is held is not announced
    chat.threads['10'].messages = [
      { messageID: '90', roomID: '10', seq: -1, body: '<p>old</p>', createdBy: '3' },
      ...chat.threads['10'].messages,
    ]
    await settle()
    expect(region.text()).toBe('New message from Maja Kovač: Rerun is done.')
  })

  it('titles the drawer at the size the other drawers title theirs', async () => {
    const w = thread()
    await settle()
    const title = w.find('[data-testid="messaging-thread-title"] span')
    expect(title.classes()).toEqual(expect.arrayContaining(['text-base', 'font-semibold']))
  })

  it('keeps the tile out of the tab title, which reads the header', async () => {
    const w = thread()
    await settle()
    const tile = w.find('[data-testid="messaging-thread-title"]').element.parentElement!
    expect(
      tile.querySelector('[data-testid="messaging-room-tile"]')!.hasAttribute('data-title-exclude'),
    ).toBe(true)
  })

  it('centres the line a conversation nobody has written in shows', async () => {
    const w = thread()
    await settle()
    const chat = useChatStore()
    chat.threads['10'].messages = []
    chat.threads['10'].cursor = ''
    await settle()
    const empty = w.find('[data-testid="messaging-thread-empty"]')
    expect(empty.classes()).toEqual(
      expect.arrayContaining(['h-full', 'items-center', 'justify-center']),
    )
    expect(w.find('[data-testid="messaging-messages"] .text-caption').exists()).toBe(false)
  })

  it('does not announce the messages a conversation opens with', async () => {
    const w = thread('11')
    await settle()
    expect(useChatStore().threads['11'].messages).toHaveLength(2)
    expect(announced(w).text()).toBe('')
  })

  it('points the edit box at the highlighted person in its @ list', async () => {
    const w = thread()
    await settle()
    const mine = w.findAll('[data-testid="messaging-message"]').at(-1)!
    await mine.find('[data-testid="messaging-message-edit"]').trigger('click')
    await settle()

    const editBox = w
      .findAllComponents({ name: 'CMentionBox' })
      .find(c => c.attributes('data-testid') === 'messaging-edit-text')!.vm as any
    const box = w.find('[data-testid="messaging-edit-text"] [data-testid="mention-box-input"]')
    expect(box.attributes('aria-autocomplete')).toBe('list')
    expect(box.attributes('aria-activedescendant')).toBeUndefined()

    editBox.editor.commands.setContent('<p>Ping @</p>')
    editBox.field.setSelectionRange(6, 6)
    await settle()
    const list = w.find('[data-testid="messaging-edit"] [role="listbox"]')
    expect(list.exists()).toBe(true)
    expect(box.attributes('aria-controls')).toBe(list.attributes('id'))
    const active = box.attributes('aria-activedescendant')!
    expect(active).toBe(`${list.attributes('id')}-0`)
    expect(w.find(`#${active}`).attributes('role')).toBe('option')
    expect(w.find(`#${active}`).attributes('aria-selected')).toBe('true')

    // the room's other people, @room and @Human: ↓ moves to the second
    expect(list.findAll('[role="option"]').length).toBeGreaterThan(1)
    await box.trigger('keydown', { key: 'ArrowDown' })
    expect(box.attributes('aria-activedescendant')).toBe(`${list.attributes('id')}-1`)
    expect(w.find(`#${list.attributes('id')}-1`).attributes('aria-selected')).toBe('true')
  })

  it('says so above the box when the other person’s account is no longer active', async () => {
    const w = thread('11')
    useChatStore().rooms[1].members[1].inactive = true
    await settle()
    const notice = w.find('[data-testid="messaging-inactive"]')
    expect(notice.text()).toBe("Luka Novak's account is no longer active.")
    expect(
      w
        .find('[data-testid="chat-composer-box"] [data-testid="mention-box-input"]')
        .attributes('aria-disabled'),
    ).toBeUndefined()
  })

  it('shows no such notice in a room, nor for active people', async () => {
    const w = thread('10')
    await settle()
    expect(w.find('[data-testid="messaging-inactive"]').exists()).toBe(false)
    useChatStore().rooms[0].members[1].inactive = true
    await settle()
    expect(w.find('[data-testid="messaging-inactive"]').exists()).toBe(false)
  })
})

describe('room details', () => {
  it('marks a person whose account is gone Deactivated, as a rounded status pill', async () => {
    const w = within(() => h(CMessagingRoomPanel, { roomID: '10' }))
    useChatStore().rooms[0].members[2].inactive = true
    await w.find('[data-testid="messaging-room-row-people"]').trigger('click')
    await settle()
    const pills = w.findAll('[data-testid="messaging-room-member-inactive"]')
    expect(pills).toHaveLength(1)
    expect(pills[0].text()).toBe('Deactivated')
    expect(pills[0].classes()).toContain('rounded-xl')
    const rows = w.findAll('[data-testid="messaging-room-member"]')
    expect(
      rows.map(r => r.find('[data-testid="messaging-room-member-inactive"]').exists()),
    ).toEqual([false, false, true])
  })
})
