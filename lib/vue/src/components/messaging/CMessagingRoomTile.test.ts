import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import CMessagingRoomTile from './CMessagingRoomTile.vue'

const ME = '1'

const render = (room: any) => {
  setActivePinia(createPinia())
  return mount(CMessagingRoomTile, {
    props: { room },
    global: {
      provide: { $Auth: { user: { userID: ME } }, $SystemAPI: { baseURL: '' } },
      stubs: {
        CUserAvatar: {
          props: ['userID'],
          template: '<i data-stub="person" :data-user="userID" />',
        },
        CAvatarStack: {
          props: ['people'],
          template: '<i data-stub="people" :data-count="people.length" />',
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
})
