import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { useStatusStore } from '../../stores/useStatusStore'
import CMessagingRoomTile from './CMessagingRoomTile.vue'

const ME = '1'

const render = (room: any, live = false) => {
  setActivePinia(createPinia())
  return mount(CMessagingRoomTile, {
    props: { room, live },
    global: {
      provide: { $Auth: { user: { userID: ME } }, $SystemAPI: { baseURL: '' } },
      stubs: {
        CUserAvatar: {
          props: ['userID', 'name', 'status'],
          template:
            '<i data-stub="person" :data-user="userID" :data-name="name" :data-status="status" />',
        },
        CAvatarStack: {
          props: ['people'],
          template:
            '<i data-stub="people" :data-count="people.length" :data-names="people.map(p => p.name).join()" />',
        },
      },
      directives: { tooltip: {} },
    },
  })
}

const members = (...ids: string[]) => ids.map(userID => ({ userID }))

describe('CMessagingRoomTile', () => {
  it("draws a room's own icon in its colour", () => {
    const w = render({ kind: 'room', name: 'Launch', meta: { icon: 'pi pi-bell', color: 'amber' } })
    const tile = w.find('[data-tile="icon"]')
    expect(tile.find('i.pi-bell').exists()).toBe(true)
    expect(tile.classes().join(' ')).toContain('amber')
  })

  it("draws a room with no icon as its name's initials", () => {
    expect(
      render({ kind: 'room', name: 'Company-wide', meta: {} })
        .find('[data-tile="initials"]')
        .text(),
    ).toBe('CW')
    expect(render({ kind: 'room', name: 'Launch' }).find('[data-tile="initials"]').text()).toBe(
      'LA',
    )
  })

  it('draws a private conversation as its people, never as an icon', () => {
    const one = render({ kind: 'direct', members: members(ME, '2'), meta: { icon: 'pi pi-bell' } })
    expect(one.find('[data-stub="person"]').attributes('data-user')).toBe('2')
    expect(one.find('[data-tile="icon"]').exists()).toBe(false)

    const group = render({ kind: 'direct', members: members(ME, '2', '3') })
    expect(group.find('[data-stub="people"]').attributes('data-count')).toBe('2')
  })

  // TL;DR: someone deleted or suspended is no longer among the people one
  // can look up; the tile names them as the room does.
  // Example: Bor was deleted; the private conversation with him draws "Bor",
  // and the three-person one lists him by name beside Cene.
  it('names a person who is gone by the name the room keeps', () => {
    const gone = { userID: '2', name: 'Bor', inactive: true }
    const one = render({ kind: 'direct', members: [{ userID: ME }, gone] })
    expect(one.find('[data-stub="person"]').attributes('data-name')).toBe('Bor')
    const many = render({ kind: 'direct', members: [{ userID: ME }, gone, { userID: '3' }] })
    expect(many.find('[data-stub="people"]').attributes('data-names')).toBe('Bor,')
  })

  it("gives a one-to-one conversation in the list the other person's status, and nothing else one", async () => {
    const one = render({ kind: 'direct', members: members(ME, '2') }, true)
    const status = useStatusStore()
    expect(status.watched).toEqual(['2'])
    status.handleRealtime({
      '@type': 'status',
      '@value': { people: [{ id: '2', status: 'away' }] },
    })
    await one.vm.$nextTick()
    expect(one.find('[data-stub="person"]').attributes('data-status')).toBe('away')

    // over the thread, or anywhere not in the list: no dot, nobody asked about
    const header = render({ kind: 'direct', members: members(ME, '2') })
    expect(useStatusStore().watched).toEqual([])
    expect(header.find('[data-stub="person"]').attributes('data-status')).toBe('')

    render({ kind: 'direct', members: members(ME, '2', '3') }, true)
    expect(useStatusStore().watched).toEqual([])
    render({ kind: 'direct', members: members(ME) }, true)
    expect(useStatusStore().watched).toEqual([])
  })
})
