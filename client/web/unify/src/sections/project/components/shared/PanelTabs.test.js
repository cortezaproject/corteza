import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import PanelTabs from './PanelTabs.vue'

const TABS = [
  { key: 'details', label: 'Details' },
  { key: 'privacy', label: 'Privacy', count: 3 },
]

const mountTabs = modelValue =>
  mount(PanelTabs, { props: { tabs: TABS, modelValue, testId: 'summary' } })

describe('PanelTabs', () => {
  it('draws the selected tab in the primary colour over an underline of the same colour', () => {
    const active = mountTabs('details').get('[data-test-id="summary-tab-details"]')

    expect(active.attributes('aria-selected')).toBe('true')
    expect(active.classes()).toEqual(
      expect.arrayContaining(['text-primary', 'border-current', 'border-b-2']),
    )
    expect(active.classes()).not.toContain('text-color')
  })

  it('leaves the other tabs muted, with no underline', () => {
    const idle = mountTabs('details').get('[data-test-id="summary-tab-privacy"]')

    expect(idle.attributes('aria-selected')).toBe('false')
    expect(idle.classes()).toEqual(
      expect.arrayContaining(['text-muted-color', 'border-transparent']),
    )
    expect(idle.classes()).not.toContain('text-primary')
  })

  it('shows a count beside its tab', () => {
    const count = mountTabs('details').get('[data-test-id="summary-tab-privacy-count"]')

    expect(count.text()).toBe('3')
  })

  it('emits the key of the tab that is clicked', async () => {
    const wrapper = mountTabs('details')

    await wrapper.get('[data-test-id="summary-tab-privacy"]').trigger('click')

    expect(wrapper.emitted('update:modelValue')).toEqual([['privacy']])
  })
})
