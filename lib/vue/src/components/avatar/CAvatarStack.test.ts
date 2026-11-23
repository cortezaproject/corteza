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

  it('stays still and unnamed on hover when plain', () => {
    const lifted = (w: ReturnType<typeof mountStack>) =>
      w.findAll('[role="img"]').some(a => a.classes().some(c => c.startsWith('hover:')))
    expect(lifted(mountStack({ people }))).toBe(true)
    expect(lifted(mountStack({ people, plain: true }))).toBe(false)
  })

  it('overlaps larger avatars further', () => {
    const row = (size?: string) =>
      mountStack({ people, ...(size ? { size } : {}) }).find('[data-avatar-stack] > span')
    expect(row().classes()).toContain('[&>*+*]:-ms-1')
    expect(row('md').classes()).toContain('[&>*+*]:-ms-2')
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

  it('shows the picture when given one, and initials once it fails to load', async () => {
    const { default: CAvatar } = await import('./CAvatar.vue')
    const w = mount(CAvatar, {
      props: { name: 'Kai Tan', src: '/avatar/1' },
      global: { directives: { tooltip: {} } },
    })
    expect(w.find('[data-avatar-part="photo"]').attributes('src')).toBe('/avatar/1')
    expect(w.text()).toBe('')

    await w.find('img').trigger('error')
    expect(w.find('[data-avatar-part="photo"]').exists()).toBe(false)
    expect(w.text()).toBe('KT')

    await w.setProps({ src: '/avatar/2' })
    expect(w.find('[data-avatar-part="photo"]').attributes('src')).toBe('/avatar/2')
  })

  it('is small and rises on hover by default; large and still when asked', async () => {
    const { default: CAvatar } = await import('./CAvatar.vue')
    const mountAvatar = (props: Record<string, unknown>) =>
      mount(CAvatar, {
        props: { name: 'Kai Tan', ...props },
        global: { directives: { tooltip: {} } },
      })

    const small = mountAvatar({}).classes()
    expect(small).toContain('w-7')
    expect(mountAvatar({ size: 'xs' }).classes()).toContain('w-[24px]')
    expect(small).toContain('hover:-translate-y-0.5')

    const still = mountAvatar({ size: 'lg', lift: false }).classes()
    expect(still).toContain('w-10')
    expect(still.some(c => c.startsWith('hover:'))).toBe(false)
  })

  it('cancels a picture still loading when it goes away, and leaves a loaded one', async () => {
    const { default: CAvatar } = await import('./CAvatar.vue')
    const mountAvatar = (complete: boolean) => {
      const w = mount(CAvatar, {
        props: { name: 'Kai Tan', src: '/avatar/1' },
        global: { directives: { tooltip: {} } },
      })
      const img = w.find('img').element as HTMLImageElement
      Object.defineProperty(img, 'complete', { value: complete })
      return { w, img }
    }

    const loading = mountAvatar(false)
    loading.w.unmount()
    expect(loading.img.hasAttribute('src')).toBe(false)

    const loaded = mountAvatar(true)
    loaded.w.unmount()
    expect(loaded.img.getAttribute('src')).toBe('/avatar/1')
  })

  it("draws initials in the user's colours, or the theme's when there are none", async () => {
    const { default: CAvatar } = await import('./CAvatar.vue')
    const mountAvatar = (props: Record<string, unknown>) =>
      mount(CAvatar, {
        props: { name: 'Kai Tan', ...props },
        global: { directives: { tooltip: {} } },
      })

    const coloured = mountAvatar({ color: '#ffffff', bgColor: '#112233' }).element as HTMLElement
    expect(coloured.style.color).toBe('rgb(255, 255, 255)')
    expect(coloured.style.backgroundColor).toBe('rgb(17, 34, 51)')

    const plain = mountAvatar({})
    expect((plain.element as HTMLElement).style.backgroundColor).toBe('')
    expect(plain.classes()).toContain('bg-emphasis')
  })
})
