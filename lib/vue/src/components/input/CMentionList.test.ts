import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import CMentionList from './CMentionList.vue'
import { ASSISTANT_PICK, EVERYONE } from '../../utils/mentions'

const list = (face?: any) =>
  mount(CMentionList, {
    props: {
      id: 'mentions',
      active: 0,
      items: [
        { ...ASSISTANT_PICK, face },
        { userID: EVERYONE, label: 'room' },
      ],
    },
    global: { stubs: { CUserAvatar: true } },
  })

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
})
