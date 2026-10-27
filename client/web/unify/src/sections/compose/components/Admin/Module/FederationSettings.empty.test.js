import { describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

// With no paired server the dialog says so and points to where servers are
// paired, in place of the empty upstream and downstream tabs.

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))

import FederationSettings from './FederationSettings.vue'

function mountSettings(set) {
  const api = { nodeSearch: vi.fn(async () => ({ set })) }
  const wrapper = mount(FederationSettings, {
    props: { modal: true, module: { handle: 'lead', fields: [] } },
    global: {
      provide: { $FederationAPI: api, $toast: { toastErrorHandler: () => vi.fn() } },
      mocks: { $t: k => k },
      stubs: {
        Dialog: { template: '<div><slot /><slot name="footer" /></div>' },
        Tabs: { template: '<div data-test-id="tabs"><slot /></div>' },
        TabList: true,
        Tab: true,
        TabPanels: true,
        TabPanel: true,
        Button: true,
      },
    },
  })
  return { wrapper, api }
}

describe('module federation settings without paired servers', () => {
  it('shows the empty state once no paired server is found', async () => {
    const { wrapper, api } = mountSettings([])
    await flushPromises()

    expect(api.nodeSearch).toHaveBeenCalledWith({ status: 'paired' })
    const empty = wrapper.find('[data-test-id="federation-settings-empty"]')
    expect(empty.exists()).toBe(true)
    expect(empty.text()).toContain('module.edit.federationSettings.noPairedServers')
    expect(wrapper.find('[data-test-id="tabs"]').exists()).toBe(false)
  })

  it('keeps the tabs while servers are loading', () => {
    const { wrapper } = mountSettings([])

    expect(wrapper.find('[data-test-id="tabs"]').exists()).toBe(true)
    expect(wrapper.find('[data-test-id="federation-settings-empty"]').exists()).toBe(false)
  })
})
