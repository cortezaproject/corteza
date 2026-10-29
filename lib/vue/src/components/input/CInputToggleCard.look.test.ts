import { describe, it, expect } from 'vitest'
import { h } from 'vue'
import { mount } from '@vue/test-utils'
import CInputToggleCard from './CInputToggleCard.vue'

const mountCard = (props = {}, slots = {}) =>
  mount(CInputToggleCard, {
    props: { modelValue: false, label: 'Signup enabled', ...props },
    slots,
    global: { directives: { tooltip: {} } },
  })

describe('CInputToggleCard look', () => {
  it('is a one-line row without a description', () => {
    const w = mountCard()
    expect(w.attributes('data-look')).toBe('row')
    expect(w.classes()).toContain('min-h-10')
    expect(w.find('small').exists()).toBe(false)
  })

  it('is a card with a description', () => {
    const w = mountCard({ description: 'New people can make their own account.' })
    expect(w.attributes('data-look')).toBe('card')
    expect(w.classes()).not.toContain('min-h-10')
    expect(w.find('small').text()).toBe('New people can make their own account.')
  })

  it('is a card when the description comes from its slot', () => {
    const w = mountCard({}, { description: () => [h('span', 'A slider')] })
    expect(w.attributes('data-look')).toBe('card')
  })

  it('is as tall as its content in either look, not stretched to a grid row', () => {
    expect(mountCard().classes()).toContain('h-fit')
    expect(mountCard({ description: 'Text' }).classes()).toContain('h-fit')
  })
})
