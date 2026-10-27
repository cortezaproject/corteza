import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import CCheckbox from './CCheckbox.vue'

describe('CCheckbox', () => {
  it('names its box by the label, which ticks it', async () => {
    const w = mount(CCheckbox, { props: { modelValue: false, label: 'Show logo' } })
    const input = w.find('input[type="checkbox"]')
    const label = w.find('label')
    expect(label.text()).toBe('Show logo')
    expect(input.attributes('id')).toBeTruthy()
    expect(label.attributes('for')).toBe(input.attributes('id'))
    await input.setValue(true)
    expect(w.emitted('update:modelValue')?.[0]).toEqual([true])
  })

  it('keeps a given id and shows the hint under the label', () => {
    const w = mount(CCheckbox, {
      props: { label: 'Sanitize', hint: 'Strips scripts', inputId: 'x-1' },
    })
    expect(w.find('input').attributes('id')).toBe('x-1')
    expect(w.find('small').text()).toBe('Strips scripts')
  })

  it('adds its value to an array model when given one', async () => {
    const w = mount(CCheckbox, { props: { modelValue: ['a'], value: 'b', label: 'B' } })
    await w.find('input').setValue(true)
    expect(w.emitted('update:modelValue')?.[0]).toEqual([['a', 'b']])
  })

  it('puts layout classes on the row and the rest on the box', () => {
    const w = mount(CCheckbox, {
      props: { label: 'L' },
      attrs: { class: 'mb-3', 'data-test-id': 'flag' },
    })
    expect(w.classes()).toContain('mb-3')
    expect(w.find('[data-test-id="flag"]').classes()).not.toContain('mb-3')
  })
})
