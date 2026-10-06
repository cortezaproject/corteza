import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import CAvatarStack from './CAvatarStack.vue'

const people = ['Ana Bell', 'Kai Tan', 'Lee Moss', 'Ola Ray'].map((name, i) => ({
  id: String(i),
  name,
}))

const mountStack = (props: Record<string, unknown>) =>
  mount(CAvatarStack, { props, global: { directives: { tooltip: {} } } })

describe('CAvatarStack', () => {
  it('shows the first three by initials, named for screen readers, and counts the rest', () => {
    const w = mountStack({ people })
    const shown = w.findAll('[data-avatar-part="person"]')
    expect(shown.map(a => a.text())).toEqual(['AB', 'KT', 'LM'])
    expect(shown[0].attributes('aria-label')).toBe('Ana Bell')
    expect(w.find('[data-avatar-part="more"]').text()).toBe('+1')
    expect(w.find('[data-avatar-part="more"]').attributes('aria-label')).toBe('Ola Ray')
  })

  it('shows a label after the avatars when given one', () => {
    expect(mountStack({ people, label: 'Members' }).find('[data-avatar-part="label"]').text()).toBe(
      'Members',
    )
    expect(mountStack({ people }).find('[data-avatar-part="label"]').exists()).toBe(false)
  })

  it('takes how many to show, and draws no avatars for nobody', () => {
    const w = mountStack({ people, max: 4 })
    expect(w.findAll('[data-avatar-part="person"]')).toHaveLength(4)
    expect(w.find('[data-avatar-part="more"]').exists()).toBe(false)
    expect(mountStack({ people: [] }).findAll('[data-avatar-part="person"]')).toHaveLength(0)
  })
})

describe('CAvatar', () => {
  it('shows a name as its initials, named for screen readers', async () => {
    const { default: CAvatar } = await import('./CAvatar.vue')
    const w = mount(CAvatar, {
      props: { name: 'Kai Tan' },
      global: { directives: { tooltip: {} } },
    })
    expect(w.text()).toBe('KT')
    expect(w.attributes('aria-label')).toBe('Kai Tan')
    expect(
      mount(CAvatar, {
        props: { name: 'Kai Tan', initials: 'KA' },
        global: { directives: { tooltip: {} } },
      }).text(),
    ).toBe('KA')
  })
})
