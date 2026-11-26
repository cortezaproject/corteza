import { describe, it, expect, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { defineComponent, h } from 'vue'
import { routerKey } from 'vue-router'
import CAgentSidebar from './CAgentSidebar.vue'
import { useRightSidebarStore } from '../../stores/useRightSidebarStore'

// The chat itself is CAgentChat's own tests; here it only renders the header
// actions the drawer hands it.
vi.mock('./CAgentChat.vue', () => ({
  default: defineComponent({
    name: 'CAgentChat',
    setup:
      (_, { slots }) =>
      () =>
        h('div', slots.actions?.()),
  }),
}))

function mountDrawer(router: any = { push: vi.fn() }) {
  setActivePinia(createPinia())
  useRightSidebarStore().open('agent')
  const w = mount(CAgentSidebar, {
    global: { provide: router ? { [routerKey as symbol]: router } : {} },
  })
  return { w, router }
}

describe('CAgentSidebar', () => {
  // The page keeps the store's open conversation rather than resuming the latest.
  it('opens the Assistant page without resuming and closes', async () => {
    const { w, router } = mountDrawer()
    await flushPromises()

    await w.find('[data-testid="agent-open-page"]').trigger('click')

    expect(router.push).toHaveBeenCalledWith({ path: '/assistant', state: { resume: false } })
    expect(useRightSidebarStore().isOpen('agent')).toBe(false)
  })

  it('offers no page to open without a router', async () => {
    const { w } = mountDrawer(null)
    await flushPromises()
    expect(w.find('[data-testid="agent-open-page"]').exists()).toBe(false)
    expect(w.find('[data-testid="agent-sidebar-close"]').exists()).toBe(true)
  })
})
