import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import Checkbox from 'primevue/checkbox'
import RadioButton from 'primevue/radiobutton'
import CChoiceCard from './CChoiceCard.vue'

const global = { components: { Checkbox, RadioButton } }

describe('CChoiceCard', () => {
  it('labels its box with its text, tinted while ticked', async () => {
    const w = mount(CChoiceCard, {
      props: { modelValue: true, label: 'Hetzner', hint: 'Runs production' },
      global,
    })
    const input = w.find('input[type="checkbox"]')
    expect(w.find('label').attributes('for')).toBe(input.attributes('id'))
    expect(w.find('label').text()).toContain('Hetzner')
    expect(w.attributes('data-state')).toBe('on')
    expect(w.classes()).toContain('border-primary')
    expect(w.text()).toContain('Runs production')
    await input.setValue(false)
    expect(w.emitted('update:modelValue')?.[0]).toEqual([false])
  })

  it('is a hover group while it can be chosen, so a tile in it fills on hover', () => {
    const on = mount(CChoiceCard, { props: { modelValue: false, label: 'Hetzner' }, global })
    expect(on.find('label').classes()).toContain('group')
    const off = mount(CChoiceCard, {
      props: { modelValue: false, label: 'Hetzner', disabled: true },
      global,
    })
    expect(off.find('label').classes()).not.toContain('group')
  })

  it('is chosen as a radio when its model is its value, and emits that value', async () => {
    const w = mount(CChoiceCard, {
      props: { type: 'radio', name: 'm', value: 'b', modelValue: 'a', label: 'B' },
      global,
    })
    expect(w.attributes('data-state')).toBe('off')
    await w.find('input[type="radio"]').setValue(true)
    expect(w.emitted('update:modelValue')?.[0]).toEqual(['b'])
    await w.setProps({ modelValue: 'b' })
    expect(w.attributes('data-state')).toBe('on')
  })

  it('reads an array model when given a value', () => {
    const w = mount(CChoiceCard, { props: { modelValue: ['x'], value: 'x', label: 'X' }, global })
    expect(w.attributes('data-state')).toBe('on')
  })

  it('keeps its end slot out of the label, holds a note, and dims when disabled', () => {
    const w = mount(CChoiceCard, {
      props: { label: 'L', disabled: true },
      slots: { end: '<button data-x="end">Set</button>', note: '<span data-x="note">n</span>' },
      global,
    })
    expect(w.find('[data-x="end"]').exists()).toBe(true)
    expect(w.find('label [data-x="end"]').exists()).toBe(false)
    expect(w.find('[data-x="note"]').exists()).toBe(true)
    expect(w.classes()).toContain('opacity-60')
    expect(w.find('input').attributes('disabled')).toBeDefined()
  })
})
