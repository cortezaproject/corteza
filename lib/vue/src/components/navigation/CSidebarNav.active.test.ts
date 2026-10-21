import { describe, it, expect } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import CSidebarNav from './CSidebarNav.vue'

// A routed group highlights on its own page and on pages under it, but not
// while an item under it is the open one.

const view = { template: '<div />' }

function makeRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/things', name: 'things', component: view },
      { path: '/things/:id', name: 'thing', component: view },
    ],
  })
}

async function highlighted(items, path, activeId = '') {
  const router = makeRouter()
  await router.push(path)
  const wrapper = mount(CSidebarNav, {
    props: {
      items,
      idKey: 'id',
      parentKey: 'parentId',
      labelKey: 'label',
      routeKey: 'route',
      activeId,
      expandAll: true,
    },
    global: { plugins: [router] },
  })
  await flushPromises()
  return wrapper.findAll('button.bg-highlight').map(b => b.text())
}

const group = { id: 'things', parentId: '0', label: 'Things', route: { name: 'things' } }

describe('CSidebarNav active group', () => {
  it('leaves the group unhighlighted when a routeless child is the activeId', async () => {
    const items = [group, { id: 'a', parentId: 'things', label: 'Alpha' }]
    expect(await highlighted(items, '/things/1', 'a')).toEqual(['Alpha'])
  })

  it('leaves the group unhighlighted when a child route is the current path', async () => {
    const items = [
      group,
      {
        id: 'a',
        parentId: 'things',
        label: 'Alpha',
        route: { name: 'thing', params: { id: '1' } },
      },
      { id: 'b', parentId: 'things', label: 'Beta', route: { name: 'thing', params: { id: '2' } } },
    ]
    expect(await highlighted(items, '/things/1')).toEqual(['Alpha'])
  })

  it('highlights the group on its own page', async () => {
    const items = [group, { id: 'a', parentId: 'things', label: 'Alpha' }]
    expect(await highlighted(items, '/things')).toEqual(['Things'])
  })

  it('highlights the group under its path when no child is open', async () => {
    const items = [group, { id: 'a', parentId: 'things', label: 'Alpha' }]
    expect(await highlighted(items, '/things/9')).toEqual(['Things'])
  })
})
