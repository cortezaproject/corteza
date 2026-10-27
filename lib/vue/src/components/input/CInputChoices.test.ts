import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import CInputChoices from './CInputChoices.vue'

const OPTIONS = [
  { label: 'Users', value: 'user', hint: 'People who sign in' },
  { label: 'Machines', value: 'machine' },
]

describe('CInputChoices', () => {
  it('draws a radio list under its label and emits the picked value', async () => {
    const w = mount(CInputChoices, {
      props: { modelValue: 'user', options: OPTIONS, label: 'Grant type' },
    })
    const group = w.find('[data-choices]')
    expect(group.attributes('role')).toBe('radiogroup')
    expect(w.find(`#${group.attributes('aria-labelledby')}`).text()).toContain('Grant type')
    const radios = w.findAll('input[type="radio"]')
    expect(radios).toHaveLength(2)
    expect(w.find('small').text()).toBe('People who sign in')
    await radios[1].setValue(true)
    expect(w.emitted('update:modelValue')?.[0]).toEqual(['machine'])
  })

  it('ticks any number into an array when multiple', async () => {
    const w = mount(CInputChoices, {
      props: { modelValue: ['user'], options: OPTIONS, multiple: true },
    })
    expect(w.find('[data-choices]').attributes('role')).toBe('group')
    await w.findAll('input[type="checkbox"]')[1].setValue(true)
    expect(w.emitted('update:modelValue')?.[0]).toEqual([['user', 'machine']])
  })

  it('writes the boolean keys of one object in place when flags', async () => {
    const model = { showValue: true, animated: false }
    const w = mount(CInputChoices, {
      props: {
        modelValue: model,
        flags: true,
        options: [
          { label: 'Value', value: 'showValue' },
          { label: 'Animated', value: 'animated' },
        ],
      },
    })
    const boxes = w.findAll('input[type="checkbox"]')
    expect((boxes[0].element as HTMLInputElement).checked).toBe(true)
    await boxes[1].setValue(true)
    expect(model.animated).toBe(true)
    expect(w.emitted('update:modelValue')?.[0]).toEqual([model])
  })

  it('names each option by the group id and its value when the value is a word', () => {
    const w = mount(CInputChoices, {
      props: {
        options: [
          { label: 'A', value: 'trigger_1' },
          { label: 'B', value: 'a b' },
        ],
        inputId: 'start',
      },
    })
    expect(w.findAll('input').map(i => i.attributes('id'))).toEqual(['start-trigger_1', 'start-1'])
  })

  it('tags each option with its test id and draws its label through the option slot', () => {
    const w = mount(CInputChoices, {
      props: { options: [{ label: 'Mine', value: 'mine', testId: 'scope-mine' }] },
      slots: { option: '<b>{{ params.option.label }}!</b>' },
    })
    expect(w.get('[data-test-id="scope-mine"] input').attributes('type')).toBe('radio')
    expect(w.get('[data-test-id="scope-mine"] label').text()).toBe('Mine!')
  })

  it('takes plain values as their own labels', () => {
    const w = mount(CInputChoices, { props: { options: ['month', 'week'] } })
    expect(w.findAll('label').map(l => l.text())).toEqual(['month', 'week'])
  })
})
