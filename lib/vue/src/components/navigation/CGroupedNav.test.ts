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
      {
        key: 'special',
        label: 'Special',
        icon: 'pi pi-star',
        hue: 'violet',
        brand: { label: 'By @Human', icon: 'pi pi-verified' },
      },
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
  it("draws a bare row's icon with no tile and none of its group's hue", () => {
    const bare = [
      {
        key: 'access',
        hue: 'fuchsia',
        items: [{ key: 'plain', label: 'Plain', icon: 'pi pi-book', bare: true }],
      },
    ]
    const at = (current = '') =>
      mount(CGroupedNav, { props: { groups: bare, current }, global: { plugins: [router] } })
    const w = at()
    const plain = tileOf(w, 'plain')
    expect(w.find('[data-nav-item="plain"] .pi-book').exists()).toBe(true)
    expect(plain).not.toContain(HUES.fuchsia.tint.split(' ')[0])
    expect(plain).not.toContain('bg-emphasis')
    expect(plain).toContain('text-muted-color')
    expect(tileOf(at('plain'), 'plain')).toContain('text-primary')
  })

  it('puts the brand chip after the label of the row that has one, and no other', () => {
    const w = render()
    const chips = w.findAll('[data-nav-part="brand"]')
    expect(chips).toHaveLength(1)
    expect(w.find('[data-nav-item="special"] [data-nav-part="label"]').text()).toBe(
      'Special By @Human',
    )
  })

  it('heads a group that has a label, and only that one', () => {
    const heads = render().findAll('[data-nav-part="heading"]')
    expect(heads.map(h => h.text())).toEqual(['Access'])
  })

  it("draws every row's tile soft in its group's hue, an item's own hue first, its name muted, as the project sidebar does", () => {
    const w = render()
    expect(tileOf(w, 'users')).toContain(HUES.fuchsia.tint.split(' ')[0])
    expect(tileOf(w, 'users')).toContain('w-7')
    expect(tileOf(w, 'special')).toContain(HUES.violet.tint.split(' ')[0])
    expect(tileOf(w, 'dashboard')).toContain(HUES.gray.tint.split(' ')[0])
    const label = w.find('[data-nav-item="users"] [data-nav-part="label"]').classes()
    expect(label).toContain('text-sm')
    expect(label).toContain('text-muted-color')
    expect(label.some(c => /^font-/.test(c))).toBe(false)
  })

  it('draws a row without a link as a plain button, whatever Button the app registers', async () => {
    const w = mount(CGroupedNav, {
      props: { groups },
      global: {
        plugins: [router],
        components: { Button: { template: '<div class="p-button"><slot /></div>' } },
      },
    })
    const row = w.find('[data-nav-item="special"]')
    expect(row.element.tagName).toBe('BUTTON')
    expect(row.classes()).not.toContain('p-button')
    expect(row.attributes('type')).toBe('button')
    await row.trigger('click')
    expect(w.emitted('select')?.[0]?.[0]).toMatchObject({ key: 'special' })
  })

  it('greys a disabled row and keeps it from linking or selecting', async () => {
    const w = mount(CGroupedNav, {
      props: {
        groups: [
          {
            key: 'apps',
            items: [
              {
                key: 'off',
                label: 'Off',
                icon: 'pi pi-box',
                to: { name: 'users' },
                disabled: true,
              },
            ],
          },
        ],
      },
      global: { plugins: [router] },
    })
    const row = w.find('[data-nav-item="off"]')
    expect(row.element.tagName).toBe('BUTTON')
    expect(row.attributes('disabled')).toBeDefined()
    expect(row.element.parentElement!.className).toContain('opacity-50')
    await row.trigger('click')
    expect(w.emitted('select')).toBeUndefined()
  })

  it("marks the current row in the theme's primary, with a solid tile", () => {
    const w = render('roles')
    const row = w.find('[data-nav-item="roles"]')
    expect(row.attributes('aria-current')).toBe('page')
    expect(row.element.parentElement!.className).toContain('bg-highlight')
    expect(row.find('[data-nav-part="label"]').classes()).toContain('text-primary')
    expect(tileOf(w, 'roles')).toContain(HUES.fuchsia.solid.split(' ')[0])
    expect(w.find('[data-nav-item="users"]').attributes('aria-current')).toBeUndefined()
  })

  it('fills a soft tile while its row is hovered, and keeps the current one solid', () => {
    const w = render('roles')
    expect(w.find('[data-nav-item="users"]').classes()).toContain('group')
    expect(tileOf(w, 'users')).toContain(HUES.fuchsia.lift.split(' ')[0])
    expect(tileOf(w, 'roles')).not.toContain(HUES.fuchsia.lift.split(' ')[0])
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

  it('counts a group beside its heading when given a count', () => {
    const w = mount(CGroupedNav, {
      props: { groups: [{ key: 'taqs', label: 'TAQs', count: 20, items: [] }] },
      global: { plugins: [router] },
    })
    expect(w.find('[data-nav-part="count"]').text()).toBe('20')
    expect(render().find('[data-nav-part="count"]').exists()).toBe(false)
  })
})

describe('CGroupedNav rows with more to them', () => {
  const tree = [
    {
      key: 'pages',
      label: 'Pages',
      hue: 'blue',
      items: [
        {
          key: 'accounts',
          label: 'Accounts',
          icon: 'pi pi-building',
          children: [
            {
              key: 'account',
              label: 'Account',
              icon: 'pi pi-file',
              children: [{ key: 'notes', label: 'Account notes', icon: 'pi pi-book' }],
            },
          ],
        },
        {
          key: 'contacts',
          label: 'Contacts',
          icon: 'pi pi-users',
          image: '/logo.png',
          search: 'people',
        },
      ],
    },
    {
      key: 'admin',
      label: 'Admin panel',
      items: [{ key: 'modules', label: 'Modules', icon: 'pi pi-database' }],
    },
  ]

  const mountTree = (current = '') =>
    mount(CGroupedNav, {
      props: { groups: tree, current, searchPlaceholder: 'Search', noResultsLabel: 'Nothing' },
      global: { plugins: [router] },
    })

  const keys = (w: ReturnType<typeof mountTree>) =>
    w.findAll('[data-nav-item]').map(r => r.attributes('data-nav-item'))

  it('folds nested rows, and unfolds the way to the current one, the same size at every depth', () => {
    expect(keys(mountTree())).toEqual(['accounts', 'contacts', 'modules'])

    const w = mountTree('notes')
    expect(keys(w)).toEqual(['accounts', 'account', 'notes', 'contacts', 'modules'])
    expect(w.find('[data-nav-item="account"]').classes()).toContain('min-h-10')
    expect(w.find('[data-nav-item="accounts"]').classes()).toContain('min-h-10')
    expect(w.findAll('[data-nav-part="children"]')).toHaveLength(2)
  })

  it('unfolds and folds with the chevron, without following the row', async () => {
    await router.push('/users')
    const w = mountTree()
    const toggle = w.find('[data-nav-item="accounts"]').element.parentElement!
    const chevron = w.findAll('[data-nav-part="toggle"]')[0]
    expect(toggle.contains(chevron.element)).toBe(true)
    expect(chevron.attributes('aria-expanded')).toBe('false')

    await chevron.trigger('click')
    expect(keys(w)).toEqual(['accounts', 'account', 'contacts', 'modules'])
    expect(chevron.attributes('aria-expanded')).toBe('true')
    expect(router.currentRoute.value.path).toBe('/users')

    await chevron.trigger('click')
    expect(keys(w)).toEqual(['accounts', 'contacts', 'modules'])
  })

  it('keeps a fold of the way to the current row when the groups change', async () => {
    const w = mountTree('account')
    expect(keys(w)).toContain('account')
    await w.findAll('[data-nav-part="toggle"]')[0].trigger('click')
    await w.setProps({ groups: [...tree] })
    expect(keys(w)).toEqual(['accounts', 'contacts', 'modules'])
  })

  it('draws a row as its name alone, and an image in place of the icon', () => {
    const w = mountTree()
    expect(w.find('[data-nav-part="labels"]').exists()).toBe(false)
    expect(w.find('[data-nav-item="contacts"] img').attributes('src')).toBe('/logo.png')
  })

  it('lets an image fill its tile edge to edge, as a logo on its own ground', () => {
    const w = mountTree()
    expect(w.find('[data-nav-item="contacts"] img').classes()).toContain('h-4')
    expect(w.find('[data-nav-item="contacts"] [data-entity-part="tile"]').classes()).toContain(
      'bg-emphasis',
    )
    const one = [
      {
        key: 'agents',
        label: 'Agents',
        items: [{ key: 'assistant', label: 'Assistant', image: '/at.svg', fill: true }],
      },
    ]
    const filled = mount(CGroupedNav, {
      props: { groups: one, current: '' },
      global: { plugins: [router] },
    }).find('[data-nav-item="assistant"]')
    expect(filled.find('img').classes()).toContain('h-full')
    expect(filled.find('[data-entity-part="tile"]').classes()).not.toContain('bg-emphasis')
  })

  it('marks a nested row current and lets it take its parent group hue', () => {
    const w = mountTree('account')
    expect(w.find('[data-nav-item="account"]').attributes('aria-current')).toBe('page')
    expect(
      w.find('[data-nav-item="account"] [data-entity-part="tile"]').classes().join(' '),
    ).toContain(HUES.blue.solid.split(' ')[0])
  })

  it('searches the tree: a match keeps the rows above it, its own subtree and its search text', async () => {
    const w = mountTree()
    const search = w.find('[data-testid="grouped-nav-search"] input')

    await search.setValue('notes')
    expect(keys(w)).toEqual(['accounts', 'account', 'notes'])

    await search.setValue('people')
    expect(keys(w)).toEqual(['contacts'])

    await search.setValue('account')
    expect(keys(w)).toEqual(['accounts', 'account', 'notes'])

    await search.setValue('admin')
    expect(keys(w)).toEqual(['modules'])

    await search.setValue('zzz')
    expect(keys(w)).toEqual([])
    expect(w.find('[data-nav-part="no-results"]').text()).toBe('Nothing')
  })

  it('shows no search box unless given a placeholder', () => {
    expect(render().find('[data-testid="grouped-nav-search"]').exists()).toBe(false)
  })

  it('draws no tile for an item without an icon or image, and keeps the rails', () => {
    const w = mount(CGroupedNav, {
      props: {
        groups: [
          {
            key: 'g',
            items: [
              { key: 'a', label: 'A', icon: 'pi pi-home' },
              { key: 'b', label: 'B', children: [{ key: 'c', label: 'C' }] },
              { key: 'd', label: 'D' },
            ],
          },
        ],
        current: 'c',
      },
      global: { plugins: [router] },
    })
    const tiles = (key: string) =>
      w.find(`[data-nav-item="${key}"]`).findAll('[data-entity-part="tile"]').length
    expect([tiles('a'), tiles('b'), tiles('c'), tiles('d')]).toEqual([1, 0, 0, 0])
    expect(w.findAll('[data-nav-part="rail"]')).toHaveLength(2)
  })

  it('pushes a foot group to the bottom, and no other', () => {
    const w = mount(CGroupedNav, {
      props: {
        groups: [
          { key: 'top', items: [{ key: 'a', label: 'A', icon: 'pi pi-home' }] },
          {
            key: 'foot',
            label: 'Admin',
            foot: true,
            items: [{ key: 'b', label: 'B', icon: 'pi pi-cog' }],
          },
        ],
      },
      global: { plugins: [router] },
    })
    expect(w.find('[data-nav-group="foot"]').classes()).toContain('mt-auto')
    expect(w.find('[data-nav-group="top"]').classes()).not.toContain('mt-auto')
  })
})
