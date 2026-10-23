import { describe, it, expect } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import CSidebarNav from './CSidebarNav.vue'

// Every icon sits on a tile; the current item's tile takes the primary colour.

const router = createRouter({
  history: createMemoryHistory(),
  routes: [
    { path: '/', name: 'home', component: { template: '<div />' } },
    { path: '/users', name: 'users', component: { template: '<div />' } },
  ],
})

const items = [
  { id: 'home', parentId: '0', label: 'Home', icon: 'pi pi-home', route: { name: 'home' } },
  { id: 'users', parentId: '0', label: 'Users', icon: 'pi pi-users', route: { name: 'users' } },
  { id: 'logo', parentId: '0', label: 'Logo', icon: '/logo.png' },
]

async function mountNav(navItems = items, extra = {}) {
  await router.push({ name: 'users' })
  const wrapper = mount(CSidebarNav, {
    props: {
      items: navItems,
      ...extra,
      idKey: 'id',
      parentKey: 'parentId',
      labelKey: 'label',
      iconKey: 'icon',
      routeKey: 'route',
    },
    global: { plugins: [router] },
  })
  await flushPromises()
  return wrapper.findAll('[data-nav-part="icon"]')
}

describe('CSidebarNav icons', () => {
  it('puts every icon on a tile, the current one in the primary colour', async () => {
    const [home, users] = await mountNav()
    expect(home.classes()).toContain('bg-emphasis')
    expect(home.find('i').classes()).toContain('pi-home')
    expect(users.classes()).toContain('bg-primary')
    expect(users.classes()).not.toContain('bg-emphasis')
  })

  it('puts an image icon on the same tile', async () => {
    const tiles = await mountNav()
    expect(tiles).toHaveLength(3)
    expect(tiles[2].find('img').attributes('src')).toBe('/logo.png')
  })

  it('tints a hued tile softly and fills it when current', async () => {
    const hued = items.map(i => ({ ...i, hue: i.id === 'logo' ? '' : 'emerald' }))
    const [home, users, logo] = await mountNav(hued, { hueKey: 'hue' })
    expect(home.classes()).toEqual(expect.arrayContaining(['bg-emerald-50', 'text-emerald-600']))
    expect(home.classes()).not.toContain('bg-emphasis')
    expect(users.classes()).toEqual(expect.arrayContaining(['bg-emerald-600', 'text-white']))
    expect(users.classes()).not.toContain('bg-primary')
    expect(logo.classes()).toContain('bg-emphasis')
  })
})
