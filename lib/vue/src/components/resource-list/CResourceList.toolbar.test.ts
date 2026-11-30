import { describe, expect, it } from 'vitest'
import { h } from 'vue'
import { mount } from '@vue/test-utils'
import CResourceList from './CResourceList.vue'

window.matchMedia =
  window.matchMedia ||
  ((() => ({ matches: false, addEventListener() {}, removeEventListener() {} })) as never)

function mountToolbar(hideSearch: boolean, embedded = false) {
  return mount(CResourceList, {
    props: {
      primaryKey: 'id',
      fields: [{ key: 'name', header: 'Name' }],
      items: [],
      filter: {},
      sorting: {},
      pagination: {},
      hideSearch,
      embedded,
    },
    slots: {
      header: () => h('span', 'range'),
      filter: () => h('button', 'Filter'),
    },
  })
}

// The toolbar's action side shares the row with the header only while it
// holds a search box; without one it is as wide as its buttons.
describe('CResourceList toolbar', () => {
  it('leaves the header the room a hidden search box would take', () => {
    const actions = mountToolbar(true).find('[data-toolbar-part="actions"]')
    expect(actions.classes()).toContain('shrink-0')
    expect(actions.classes()).not.toContain('flex-1')
  })

  it('splits the row with the header around a search box', () => {
    const actions = mountToolbar(false).find('[data-toolbar-part="actions"]')
    expect(actions.classes()).toContain('flex-1')
  })

  it('wraps to a second line rather than squeeze the header under its buttons', () => {
    const list = mountToolbar(false)
    expect(list.find('[data-toolbar-part="header"]').classes()).not.toContain('min-w-0')
    expect(list.find('[data-toolbar-part="actions"]').classes()).toContain(
      'min-w-[min(100%,20rem)]',
    )
  })

  it('draws no frame of its own inside another card', () => {
    const frame = (embedded: boolean) =>
      mountToolbar(false, embedded).find('[data-test-id="resource-list-intro"]').classes()
    expect(frame(true)).toContain('!border-0')
    expect(frame(false)).not.toContain('!border-0')
  })

  // TL;DR: a list's tabs are a band in its header card, between the heading
  // and the toolbar.
  // Example: Admin › Messaging's Rooms tab shows Overview, Rooms, Files and
  // Settings under the title and above Filter and search.
  it('puts its tabs between the heading and the toolbar', () => {
    const list = mount(CResourceList, {
      props: {
        primaryKey: 'id',
        fields: [],
        items: [],
        filter: {},
        sorting: {},
        pagination: {},
        title: 'Messaging',
      },
      slots: { tabs: () => h('div', { 'data-test': 'tabs' }, 'Rooms') },
    })
    const toolbar = list.find('[data-page-part="toolbar"]')
    expect(toolbar.exists()).toBe(true)
    const bands = toolbar.element.children
    expect(bands[0].getAttribute('data-test')).toBe('tabs')
    expect(bands[1].querySelector('[data-toolbar-part="actions"]')).not.toBeNull()
  })
})
