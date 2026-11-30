import { describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

// TL;DR: a private conversation's people are shown and cannot be changed in
// the pane; a room's people have a role picker, a remove button and an add
// row. A deleted conversation is read-only too.
// Example: Ana and Bor's private conversation lists both with no picker and
// says it cannot be changed; the room "Launch" offers Owner/Moderator/Member
// beside each person.

vi.mock('@planetcrust/human-vue', () => {
  const slot = name => ({ name, template: '<div><slot /></div>' })
  const named = name => ({ name, template: '<div />' })
  return {
    roomTitle: room => room.name || 'Ana and Bor',
    useUserStore: () => ({ findByID: () => null, resolveUsers: async () => {} }),
    components: {
      CErrorState: named('CErrorState'),
      CInputSelect: {
        name: 'CInputSelect',
        props: ['modelValue', 'options'],
        template: '<div data-stub="select" />',
      },
      CInputToggleCard: named('CInputToggleCard'),
      CInputUser: { name: 'CInputUser', template: '<div data-stub="add-person" />' },
      CItemMenu: named('CItemMenu'),
      CItemTileInput: named('CItemTileInput'),
      CLoadingState: named('CLoadingState'),
      CMessagingRoomTile: named('CMessagingRoomTile'),
      CNotice: slot('CNotice'),
      CPageHeader: {
        name: 'CPageHeader',
        template: '<div><slot name="title" /><slot name="actions" /><slot name="toolbar" /></div>',
      },
      CPanel: slot('CPanel'),
      CUserAvatar: named('CUserAvatar'),
    },
  }
})
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k, locale: { value: 'en' } }) }))
vi.mock('../../../../project/components/shared/PanelTabs.vue', () => ({
  default: { name: 'PanelTabs', props: ['tabs'], template: '<div />' },
}))

import RoomPane from './RoomPane.vue'

const people = [
  { userID: '1', role: 'owner', name: 'Ana' },
  { userID: '2', role: 'member', name: 'Bor' },
]

async function pane(room) {
  const api = { chatAdminRoomRead: vi.fn(async () => room) }
  const w = mount(RoomPane, {
    props: { id: room.roomID },
    global: {
      provide: { $SystemAPI: api },
      mocks: { $t: k => k },
      stubs: {
        Button: { template: '<button><slot /></button>' },
        InputText: true,
        Textarea: true,
        InputNumber: true,
      },
      directives: { tooltip: {} },
    },
  })
  await flushPromises()
  return w
}

describe('the conversation pane', () => {
  it("keeps a private conversation's people as they are", async () => {
    const w = await pane({ roomID: '9', kind: 'direct', owned: true, members: people })
    expect(w.find('[data-testid="admin-messaging-member-1"]').exists()).toBe(true)
    expect(w.find('[data-testid="admin-messaging-member-2"]').exists()).toBe(true)
    expect(w.find('[data-testid="admin-messaging-pane-fixed"]').exists()).toBe(true)
    expect(w.findAll('[data-stub="select"]')).toHaveLength(0)
    expect(w.find('[data-testid="admin-messaging-remove-1"]').exists()).toBe(false)
    expect(w.find('[data-stub="add-person"]').exists()).toBe(false)
    expect(
      w
        .findComponent({ name: 'PanelTabs' })
        .props('tabs')
        .map(t => t.key),
    ).toEqual(['people', 'history'])
  })

  it("lets a room's people be given roles, removed and added", async () => {
    const w = await pane({
      roomID: '8',
      kind: 'room',
      name: 'Launch',
      owned: true,
      members: people,
    })
    expect(w.findAll('[data-stub="select"]')).toHaveLength(2)
    expect(w.find('[data-testid="admin-messaging-remove-2"]').exists()).toBe(true)
    expect(w.find('[data-stub="add-person"]').exists()).toBe(true)
    expect(w.find('[data-testid="admin-messaging-pane-fixed"]').exists()).toBe(false)
    expect(
      w
        .findComponent({ name: 'PanelTabs' })
        .props('tabs')
        .map(t => t.key),
    ).toEqual(['people', 'details', 'history'])
  })

  it('keeps a deleted room as it is', async () => {
    const w = await pane({
      roomID: '7',
      kind: 'room',
      name: 'Launch',
      owned: true,
      deletedAt: '2026-11-29T00:00:00Z',
      members: people,
    })
    expect(w.find('[data-testid="admin-messaging-pane-deleted"]').exists()).toBe(true)
    expect(w.findAll('[data-stub="select"]')).toHaveLength(0)
    expect(w.find('[data-stub="add-person"]').exists()).toBe(false)
  })

  it('says when nobody who can sign in owns a room', async () => {
    const w = await pane({
      roomID: '6',
      kind: 'room',
      name: 'Launch',
      owned: false,
      members: people,
    })
    expect(w.find('[data-testid="admin-messaging-pane-no-owner"]').exists()).toBe(true)
  })
})
