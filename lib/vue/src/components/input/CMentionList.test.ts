import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import CMentionList from './CMentionList.vue'
import { ASSISTANT_PICK, EVERYONE } from '../../utils/mentions'

const list = (face?: any, room?: any) =>
  mount(CMentionList, {
    props: {
      id: 'mentions',
      active: 0,
      items: [
        { ...ASSISTANT_PICK, face },
        { userID: EVERYONE, label: 'room', room },
      ],
    },
    global: { plugins: [createPinia()], stubs: { CUserAvatar: true } },
  })

const everyone = (w: ReturnType<typeof list>) => w.find(`[data-user-id="${EVERYONE}"]`)

describe('CMentionList', () => {
  it('draws @Human with the face of the agent that answers', () => {
    expect(
      list({ system: 'human_assistant' }).find('[data-agent-face]').attributes('data-agent-face'),
    ).toBe('logo')
    expect(
      list({ icon: 'pi pi-send', color: 'teal' })
        .find('[data-agent-face]')
        .attributes('data-agent-face'),
    ).toBe('own')
    expect(list().find('[data-agent-face]').attributes('data-agent-face')).toBe('kind')
  })

  // TL;DR: @room wears the room's own tile, its icon in its colour or its
  // initials; with no room given it keeps the round "@".
  // Example: "Launch plan" (flag, yellow) and "Website relaunch" (no icon).
  it("draws @room as the room's own tile", () => {
    const flag = everyone(
      list(undefined, {
        roomID: '1',
        kind: 'room',
        name: 'Launch plan',
        meta: { icon: 'pi pi-flag', color: 'yellow' },
      }),
    ).find('[data-testid="messaging-room-tile"]')
    expect(flag.attributes('data-tile')).toBe('icon')
    expect(flag.find('i').classes()).toContain('pi-flag')

    const initials = everyone(
      list(undefined, { roomID: '2', kind: 'room', name: 'Website relaunch', meta: {} }),
    ).find('[data-testid="messaging-room-tile"]')
    expect(initials.attributes('data-tile')).toBe('initials')
    expect(initials.text()).toBe('WR')

    const none = everyone(list())
    expect(none.find('[data-testid="messaging-room-tile"]').exists()).toBe(false)
    expect(none.text()).toContain('@room')
  })
})
