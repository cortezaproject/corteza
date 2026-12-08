import { describe, it, expect } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import CNewTabLink from './CNewTabLink.vue'

const Stub = { template: '<div />' }

function setup() {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', name: 'home', component: Stub },
      { path: '/agents/:id', name: 'agent', component: Stub },
    ],
  })
  return router
}

describe('CNewTabLink', () => {
  it('links to its route in a new tab, marked with the arrow out', async () => {
    const router = setup()
    await router.push('/')
    const w = mount(CNewTabLink, {
      props: { to: { name: 'agent', params: { id: '7' } } },
      slots: { default: 'Support agent' },
      attrs: { 'data-test-id': 'x' },
      global: { plugins: [router] },
    })
    const a = w.get('a')
    expect(a.attributes('href')).toBe('/agents/7')
    expect(a.attributes('target')).toBe('_blank')
    expect(a.attributes('rel')).toBe('noopener')
    expect(a.classes()).toContain('c-new-tab')
    expect(a.attributes('data-test-id')).toBe('x')
    expect(a.text()).toBe('Support agent')
  })

  it('leaves the click to the browser, so this tab stays where it is', async () => {
    const router = setup()
    await router.push('/')
    const w = mount(CNewTabLink, {
      props: { to: '/agents/7' },
      global: { plugins: [router] },
      attachTo: document.body,
    })
    const ev = new MouseEvent('click', { bubbles: true, cancelable: true, button: 0 })
    w.get('a').element.dispatchEvent(ev)
    await flushPromises()
    expect(router.currentRoute.value.path).toBe('/')
    w.unmount()
  })
})
