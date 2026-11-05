import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import CGroupedNav from './CGroupedNav.vue'
import { HUES } from '../../utils/hues'

const groups = [
  { key: 'top', items: [{ key: 'dashboard', label: 'Dashboard', icon: 'pi pi-home' }] },
  {
    key: 'access',
    label: 'Access',
    hue: 'fuchsia',
    items: [
      { key: 'users', label: 'Users', icon: 'pi pi-user', to: { name: 'users' } },
      { key: 'roles', label: 'Roles', icon: 'pi pi-id-card', to: { name: 'roles' } },
      { key: 'special', label: 'Special', icon: 'pi pi-star', hue: 'violet' },
    ],
  },
]

const router = createRouter({
  history: createMemoryHistory(),
  routes: [
    { path: '/users', name: 'users', component: { template: '<div />' } },
    { path: '/roles', name: 'roles', component: { template: '<div />' } },
  ],
})

const render = (current = '') =>
  mount(CGroupedNav, { props: { groups, current }, global: { plugins: [router] } })

const tileOf = (w: ReturnType<typeof render>, key: string) =>
  w.find(`[data-nav-item="${key}"] [data-entity-part="tile"]`).classes().join(' ')

describe('CGroupedNav', () => {
  it('heads a group that has a label, and only that one', () => {
    const heads = render().findAll('[data-nav-part="heading"]')
    expect(heads.map(h => h.text())).toEqual(['Access'])
  })

  it("draws every row's tile soft in its group's hue, an item's own hue first", () => {
    const w = render()
    expect(tileOf(w, 'users')).toContain(HUES.fuchsia.tint.split(' ')[0])
    expect(tileOf(w, 'special')).toContain(HUES.violet.tint.split(' ')[0])
    expect(tileOf(w, 'dashboard')).toContain(HUES.gray.tint.split(' ')[0])
  })

  it('marks the current row teal with a solid tile', () => {
    const w = render('roles')
    const row = w.find('[data-nav-item="roles"]')
    expect(row.attributes('aria-current')).toBe('page')
    expect(row.classes()).toContain('bg-teal-50')
    expect(tileOf(w, 'roles')).toContain(HUES.fuchsia.solid.split(' ')[0])
    expect(w.find('[data-nav-item="users"]').attributes('aria-current')).toBeUndefined()
  })

  it('puts a rail between the rows of a group, not after its last', () => {
    const w = render()
    expect(w.findAll('[data-nav-group="access"] [data-nav-part="rail"]')).toHaveLength(2)
    expect(w.findAll('[data-nav-group="top"] [data-nav-part="rail"]')).toHaveLength(0)
  })

  it('links an item with a route and makes one without a button', () => {
    const w = render()
    expect(w.find('[data-nav-item="users"]').attributes('href')).toBe('/users')
    expect(w.find('[data-nav-item="special"]').element.tagName).toBe('BUTTON')
  })

  it('emits select with the item clicked', async () => {
    const w = render()
    await w.find('[data-nav-item="special"]').trigger('click')
    expect(w.emitted('select')?.[0][0]).toMatchObject({ key: 'special' })
  })
})
