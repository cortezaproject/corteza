import { describe, it, expect } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import CSidebarNav from './CSidebarNav.vue'

// A long label wraps onto more lines; it is never cut off with an ellipsis.

const router = createRouter({
  history: createMemoryHistory(),
  routes: [{ path: '/', name: 'home', component: { template: '<div />' } }],
})

const label = 'Draft a reply for each new ticket and store it on the ticket'

describe('CSidebarNav labels', () => {
  it('wraps a long label instead of truncating it', async () => {
    await router.push({ name: 'home' })
    const wrapper = mount(CSidebarNav, {
      props: {
        items: [{ id: 'a', parentId: '0', label, route: { name: 'home' } }],
        idKey: 'id',
        parentKey: 'parentId',
        labelKey: 'label',
        routeKey: 'route',
      },
      global: { plugins: [router] },
    })
    await flushPromises()

    const shown = wrapper.find('[data-nav-part="label"]')
    expect(shown.text()).toBe(label)
    expect(shown.classes()).toEqual(expect.arrayContaining(['whitespace-normal', 'break-words']))
    expect(shown.classes()).not.toContain('truncate')
  })
})
