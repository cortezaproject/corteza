import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { nextTick } from 'vue'
import { mount } from '@vue/test-utils'

vi.mock('./PageBlock.vue', () => ({
  default: { template: '<div><slot /></div>' },
}))

// The pages the namespace holds: one plain page with two children, and a
// record page. Both the sub-pages menu and the record-page route read these.
const PAGES = [
  { pageID: 'P1', title: 'Target', selfID: '0', moduleID: '0' },
  { pageID: 'P2', title: 'Sub One', selfID: 'P1', moduleID: '0' },
  { pageID: 'P3', title: 'Sub Two', selfID: 'P1', moduleID: '0' },
  { pageID: 'P9', title: 'Thing Record', selfID: '0', moduleID: 'M1' },
]

vi.mock('@planetcrust/human-vue', () => ({
  components: { CEmptyState: { name: 'CEmptyState', template: '<div><slot /></div>' } },
  usePageStore: () => ({
    set: PAGES,
    getByID: id => PAGES.find(p => p.pageID === id),
  }),
}))

const pushed = []
let currentPageID = 'P0'

vi.mock('vue-router', () => ({
  useRoute: () => ({ params: { slug: 'ns', pageID: currentPageID } }),
  useRouter: () => ({
    push: to => pushed.push(to),
    resolve: to => ({ href: `/ns/pages/${to.params.pageID}` }),
  }),
}))

import NavigationBlock from './NavigationBlock.vue'

const composeItem = (label, pageID, extra = {}) => ({
  type: 'compose',
  options: { enabled: true, item: { label, pageID, ...extra } },
})

const ButtonStub = {
  name: 'ButtonStub',
  props: ['label'],
  template: '<button>{{ label }}</button>',
}
const MenuStub = { name: 'MenuStub', props: ['model'], template: '<div class="menu" />' }
const LinkStub = { name: 'LinkStub', props: ['to'], template: '<a><slot /></a>' }

function mountBlock(display, navigationItems) {
  return mount(NavigationBlock, {
    props: {
      block: { options: { display, navigationItems } },
      namespace: { namespaceID: 'N1' },
    },
    global: {
      stubs: { Button: ButtonStub, Menu: MenuStub, 'router-link': LinkStub },
      mocks: { $t: k => k },
    },
  })
}

beforeEach(() => {
  pushed.length = 0
  currentPageID = 'P0'
})

const rowClasses = w => w.find('.flex.h-full').classes()
const linkClasses = w => w.find('a').classes()

describe('NavigationBlock appearance', () => {
  it('draws tabs as a full-height row on a rule', () => {
    const w = mountBlock({ appearance: 'tabs' }, [composeItem('Target', 'P1')])

    expect(rowClasses(w)).toEqual(expect.arrayContaining(['items-stretch', 'border-b']))
    expect(linkClasses(w)).toEqual(expect.arrayContaining(['border-b-2', 'px-3', 'py-2']))
    expect(linkClasses(w)).not.toContain('rounded-full')
  })

  it('draws pills as rounded items, centred in the block', () => {
    const w = mountBlock({ appearance: 'pills' }, [composeItem('Target', 'P1')])

    expect(rowClasses(w)).toEqual(expect.arrayContaining(['items-center']))
    expect(rowClasses(w)).not.toContain('border-b')
    expect(linkClasses(w)).toContain('rounded-full')
  })

  it('draws small as the same row, tightened', () => {
    const w = mountBlock({ appearance: 'small' }, [composeItem('Target', 'P1')])

    expect(linkClasses(w)).toEqual(expect.arrayContaining(['px-2', 'py-1', 'text-xs']))
  })

  it('gives tabs and pills different classes', () => {
    const tabs = linkClasses(mountBlock({ appearance: 'tabs' }, [composeItem('T', 'P1')]))
    const pills = linkClasses(mountBlock({ appearance: 'pills' }, [composeItem('T', 'P1')]))

    expect(tabs).not.toEqual(pills)
  })
})

describe('NavigationBlock active item', () => {
  it('marks the item for the page being shown', () => {
    currentPageID = 'P1'
    const w = mountBlock({ appearance: 'pills' }, [composeItem('Target', 'P1')])

    expect(linkClasses(w)).toEqual(expect.arrayContaining(['bg-primary', 'text-primary-contrast']))
  })

  it('leaves the other items alone', () => {
    currentPageID = 'P9'
    const w = mountBlock({ appearance: 'pills' }, [composeItem('Target', 'P1')])

    expect(linkClasses(w)).not.toContain('bg-primary')
  })

  it('never marks a URL item, whatever page is shown', () => {
    currentPageID = 'P1'
    const w = mountBlock({ appearance: 'tabs' }, [
      {
        type: 'url',
        options: { enabled: true, item: { label: 'Out', url: 'https://example.com' } },
      },
    ])

    expect(linkClasses(w)).not.toContain('border-primary')
  })
})

describe('NavigationBlock compose page routing', () => {
  it('links a plain page by page route', () => {
    const w = mountBlock({}, [composeItem('Target', 'P1')])

    expect(w.findComponent(LinkStub).props('to')).toEqual({
      name: 'page',
      params: { pageID: 'P1' },
      query: {},
    })
  })

  it('carries a chosen layout as a query', () => {
    const w = mountBlock({}, [composeItem('Target', 'P1', { pageLayoutID: 'L7' })])

    expect(w.findComponent(LinkStub).props('to').query).toEqual({ layoutID: 'L7' })
  })

  it('opens a record page on a blank record rather than on the page itself', () => {
    const w = mountBlock({}, [composeItem('Thing', 'P9')])

    expect(w.findComponent(LinkStub).props('to')).toEqual({
      name: 'page.record',
      params: { pageID: 'P9', recordID: '0' },
      query: {},
    })
  })
})

describe('NavigationBlock sub-pages dropdown', () => {
  const menuModel = w => w.findComponent(MenuStub).props('model')

  it('lists the page itself and then its children', () => {
    const w = mountBlock({}, [composeItem('Target', 'P1', { displaySubPages: true })])

    expect(menuModel(w).map(i => i.label ?? '---')).toEqual(['Target', '---', 'Sub One', 'Sub Two'])
  })

  it('navigates to the child a menu entry names', () => {
    const w = mountBlock({}, [composeItem('Target', 'P1', { displaySubPages: true })])
    menuModel(w).at(-1).command()

    expect(pushed).toEqual([{ name: 'page', params: { pageID: 'P3' }, query: {} }])
  })

  it('stays a plain link when the page has no children', () => {
    const w = mountBlock({}, [composeItem('Thing', 'P9', { displaySubPages: true })])

    expect(w.findComponent(MenuStub).exists()).toBe(false)
    expect(w.find('a').exists()).toBe(true)
  })

  it('marks the item while one of its children is being shown', () => {
    currentPageID = 'P2'
    const w = mountBlock({ appearance: 'pills' }, [
      composeItem('Target', 'P1', { displaySubPages: true }),
    ])

    expect(w.find('.relative').classes()).toContain('bg-primary')
  })
})

describe('NavigationBlock on a small screen', () => {
  const urlItem = label => ({
    type: 'url',
    options: { enabled: true, item: { label, url: 'https://example.com' } },
  })
  const ITEMS = [urlItem('One'), urlItem('Two'), urlItem('Three'), composeItem('Here', 'P1')]

  // jsdom lays nothing out: every item is `item` px wide, More's wrapper `more`
  // px, and the row `row` px.
  const saved = {}
  function layout({ small = true, item = 100, more = 80, row = 250 } = {}) {
    window.matchMedia = () => ({
      matches: small,
      addEventListener() {},
      removeEventListener() {},
    })
    for (const prop of ['offsetWidth', 'clientWidth']) {
      saved[prop] = Object.getOwnPropertyDescriptor(HTMLElement.prototype, prop)
    }
    Object.defineProperty(HTMLElement.prototype, 'offsetWidth', {
      configurable: true,
      get() {
        if (this.style.display === 'none') return 0
        if (this.dataset.navIndex !== undefined) return item
        if (this.firstElementChild?.dataset.testId === 'button-navigation-more') return more
        return 0
      },
    })
    Object.defineProperty(HTMLElement.prototype, 'clientWidth', {
      configurable: true,
      get() {
        return this.querySelector(':scope > [data-nav-index]') ? row : 0
      },
    })
  }

  afterEach(() => {
    delete window.matchMedia
    for (const [prop, descriptor] of Object.entries(saved)) {
      if (descriptor) Object.defineProperty(HTMLElement.prototype, prop, descriptor)
      else delete HTMLElement.prototype[prop]
    }
  })

  const settle = async () => {
    for (let i = 0; i < 10; i++) await nextTick()
  }
  const shown = w =>
    w
      .findAll('[data-nav-index]')
      .filter(el => el.element.style.display !== 'none')
      .map(el => el.text())
  const overflowMenu = w => w.findComponent('[data-test-id="navigation-overflow-menu"]')
  const overflowLabels = w =>
    overflowMenu(w)
      .props('model')
      .map(i => i.label)

  it('wraps the row and folds nothing on a wide screen', async () => {
    layout({ small: false })
    const w = mountBlock({ appearance: 'pills' }, ITEMS)
    await settle()

    expect(w.find('[data-test-id="button-navigation-more"]').exists()).toBe(false)
    expect(shown(w)).toEqual(['One', 'Two', 'Three', 'Here'])
    expect(rowClasses(w)).toContain('flex-wrap')
  })

  it('keeps the current page and folds the rest under More', async () => {
    currentPageID = 'P1'
    layout()
    const w = mountBlock({ appearance: 'pills' }, ITEMS)
    await settle()

    expect(rowClasses(w)).toContain('flex-nowrap')
    expect(shown(w)).toEqual(['Here'])
    expect(w.find('[data-test-id="button-navigation-more"]').exists()).toBe(true)
    expect(overflowLabels(w)).toEqual(['One', 'Two', 'Three'])
  })

  it('leaves every item in the row when they all fit', async () => {
    layout({ row: 1000 })
    const w = mountBlock({ appearance: 'pills' }, ITEMS)
    await settle()

    expect(shown(w)).toEqual(['One', 'Two', 'Three', 'Here'])
    expect(w.find('[data-test-id="button-navigation-more"]').exists()).toBe(false)
  })

  it('moves everything into the menu, named after the current page, when not one item fits', async () => {
    currentPageID = 'P1'
    layout({ row: 50 })
    const w = mountBlock({ appearance: 'pills' }, ITEMS)
    await settle()

    const menuButton = w.find('[data-test-id="button-navigation-menu"]')
    expect(menuButton.exists()).toBe(true)
    expect(menuButton.text()).toBe('Here')
    expect(overflowLabels(w)).toEqual(['One', 'Two', 'Three', 'Here'])
  })

  it('shows a dropdown under More as a titled group of its entries', async () => {
    layout({ row: 190 })
    const dropdown = {
      type: 'dropdown',
      options: {
        enabled: true,
        item: { dropdown: { label: 'Stock', items: [{ label: 'Warehouse A', url: 'a' }] } },
      },
    }
    const w = mountBlock({ appearance: 'pills' }, [urlItem('One'), dropdown])
    await settle()

    const group = overflowMenu(w).props('model')[0]
    expect(group.label).toBe('Stock')
    expect(group.items.map(i => i.label)).toEqual(['Warehouse A'])
  })

  it('opens a compose item folded under More in a new tab when its target says so', async () => {
    layout({ row: 190 })
    const w = mountBlock({ appearance: 'pills' }, [
      urlItem('One'),
      composeItem('Elsewhere', 'P1', { target: 'newTab' }),
    ])
    await settle()

    const entry = overflowMenu(w)
      .props('model')
      .find(i => i.label === 'Elsewhere')
    expect(entry.url).toBe('/ns/pages/P1')
    expect(entry.target).toBe('_blank')
    expect(entry.command).toBeUndefined()
  })
})

describe('NavigationBlock item colours', () => {
  // Colours live on the item's options, where the server schema and Corteza keep them.
  it('paints an item in the colours stored on its options', () => {
    const w = mountBlock({ appearance: 'tabs' }, [
      {
        type: 'url',
        options: {
          enabled: true,
          textColor: '#FF0000',
          backgroundColor: '#FFFF00',
          item: { label: 'Out', url: 'https://example.com' },
        },
      },
    ])

    const style = w.find('a').element.style
    expect(style.color).toBe('rgb(255, 0, 0)')
    expect(style.backgroundColor).toBe('rgb(255, 255, 0)')
  })
})

describe('NavigationBlock dropdown', () => {
  const dropdownItem = (dropdown, extra = {}) => ({
    type: 'dropdown',
    options: { enabled: true, item: { dropdown, ...extra } },
  })
  const menuModel = w => w.findComponent(MenuStub).props('model')

  it('names the trigger with the dropdown label', () => {
    const w = mountBlock({}, [dropdownItem({ label: 'Stock', items: [] })])

    expect(w.findComponent(ButtonStub).props('label')).toBe('Stock')
  })

  it('leaves opening an entry to its link, so a new-tab entry opens once', () => {
    const w = mountBlock({}, [
      dropdownItem({
        label: 'Stock',
        items: [{ label: 'Docs', url: 'https://docs.test', target: 'newTab' }],
      }),
    ])

    const [entry] = menuModel(w)
    expect(entry).toMatchObject({ label: 'Docs', url: 'https://docs.test', target: '_blank' })
    expect(entry.command).toBeUndefined()
  })

  it('draws a rule below an entry marked as a delimiter, keeping the entry', () => {
    const w = mountBlock({}, [
      dropdownItem({
        label: 'Stock',
        items: [
          { label: 'A', url: 'a', delimiter: true },
          { label: 'B', url: 'b' },
        ],
      }),
    ])

    expect(menuModel(w).map(i => (i.separator ? '---' : i.label))).toEqual(['A', '---', 'B'])
  })

  it('opens on the side of the trigger the author picked', async () => {
    const w = mountBlock({}, [dropdownItem({ label: 'Stock', items: [] }, { align: 'top' })])
    const menu = w.findComponent(MenuStub)

    const target = document.createElement('button')
    target.getBoundingClientRect = () => ({ top: 200, left: 40, right: 140, bottom: 220 })
    const container = document.createElement('div')
    Object.defineProperty(container, 'offsetHeight', { value: 80 })
    menu.vm.target = target
    menu.vm.container = container
    await menu.vm.$emit('show')

    expect(container.style.top).toBe('120px')
    expect(container.style.left).toBe('40px')
  })
})

describe('NavigationBlock sub-pages target', () => {
  it('opens the page and its children in a new tab when the item says so', () => {
    const w = mountBlock({}, [
      composeItem('Target', 'P1', { displaySubPages: true, target: 'newTab' }),
    ])
    const entries = w
      .findComponent(MenuStub)
      .props('model')
      .filter(i => !i.separator)

    expect(entries.map(i => [i.label, i.url, i.target])).toEqual([
      ['Target', '/ns/pages/P1', '_blank'],
      ['Sub One', '/ns/pages/P2', '_blank'],
      ['Sub Two', '/ns/pages/P3', '_blank'],
    ])
    expect(entries.every(i => !i.command)).toBe(true)
  })
})
