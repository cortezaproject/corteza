import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (k: string) => k }) }))

import CInputTaqInputMap from './CInputTaqInputMap.vue'

// A variable path is shown as written, in the template preview's mono label;
// a row with a label of its own gets the form group's plain label.
describe('CInputTaqInputMap labels', () => {
  const w = mount(CInputTaqInputMap, {
    props: {
      fields: [{ field: 'customer.email' }, { field: 'margin', label: 'Margin' }],
    },
    global: { stubs: { Select: true, Button: true } },
  })
  const labels = w.findAll('label')

  it('labels each row through a form group, tied to its input', () => {
    expect(labels).toHaveLength(2)
    for (const label of labels) {
      const id = label.attributes('for')
      expect(id).toBeTruthy()
      expect(w.find(`[id="${id}"]`).exists()).toBe(true)
    }
  })

  it('shows a variable path in mono, as written', () => {
    const mono = labels[0].find('.font-mono')
    expect(mono.exists()).toBe(true)
    expect(mono.classes()).toContain('normal-case')
    expect(mono.text()).toBe('customer.email')
  })

  it('shows a labelled row in the plain form-group label', () => {
    expect(labels[1].text()).toBe('Margin')
    expect(labels[1].find('.font-mono').exists()).toBe(false)
    expect(labels[1].classes()).not.toContain('font-mono')
    expect(labels[1].classes()).toContain('uppercase')
  })
})
