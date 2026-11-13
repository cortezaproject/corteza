import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { createMemoryHistory, createRouter } from 'vue-router'
import PrimeVue from 'primevue/config'
import Button from 'primevue/button'
import CEditorToolbar from './CEditorToolbar.vue'

const router = createRouter({
  history: createMemoryHistory(),
  routes: [
    { path: '/', name: 'home', component: { template: '<div />' } },
    { path: '/things/new', name: 'things.create', component: { template: '<div />' } },
  ],
})

function mountToolbar(props: Record<string, unknown>, slots: Record<string, string> = {}) {
  return mount(CEditorToolbar, {
    props,
    slots,
    global: { plugins: [router, PrimeVue], components: { Button } },
  })
}

describe('CEditorToolbar', () => {
  it('links New to the create screen, on the left with the start slot', () => {
    const toolbar = mountToolbar(
      { createTo: { name: 'things.create' }, createLabel: 'New Thing' },
      { start: '<span data-test="state">Suspended</span>', default: '<button>Act</button>' },
    )
    const start = toolbar.find('[data-toolbar-part="start"]')
    const create = start.find('[data-test-id="editor-toolbar-create"]')
    expect(create.attributes('href')).toBe('/things/new')
    expect(create.text()).toContain('New Thing')
    expect(start.find('[data-test="state"]').exists()).toBe(true)
  })

  it('draws New as a secondary button, neither primary nor bare text', () => {
    const toolbar = mountToolbar({
      createTo: { name: 'things.create' },
      createLabel: 'Create new thing',
    })
    const create = toolbar.find('[data-test-id="editor-toolbar-create"]')
    expect(create.attributes('data-p')?.split(' ')).not.toContain('text')
    expect(create.attributes('data-p-severity')).toBe('secondary')
  })

  it('has no New button without a create route', () => {
    const toolbar = mountToolbar({ createTo: null }, { default: '<button>Act</button>' })
    expect(toolbar.find('[data-test-id="editor-toolbar-create"]').exists()).toBe(false)
    expect(toolbar.find('[data-toolbar-part="start"]').exists()).toBe(false)
  })
})
