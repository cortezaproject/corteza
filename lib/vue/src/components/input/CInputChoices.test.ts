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

  it('draws each option as a choice card when cards, radio by default', async () => {
    const w = mount(CInputChoices, {
      props: { modelValue: 'user', options: OPTIONS, cards: true, inputId: 'g' },
    })
    const cards = w.findAll('[data-choice-card]')
    expect(cards).toHaveLength(2)
    expect(cards[0].attributes('data-state')).toBe('on')
    expect(cards[0].find('label').attributes('for')).toBe('g-user')
    expect(cards[0].text()).toContain('People who sign in')
    await cards[1].find('input[type="radio"]').setValue(true)
    expect(w.emitted('update:modelValue')?.[0]).toEqual(['machine'])
  })

  it('ticks flags in place through cards', async () => {
    const model = { user: false, machine: true }
    const w = mount(CInputChoices, {
      props: { modelValue: model, options: OPTIONS, cards: true, flags: true },
    })
    expect(w.findAll('[data-choice-card]')[1].attributes('data-state')).toBe('on')
    await w.findAll('input[type="checkbox"]')[0].setValue(true)
    expect(model.user).toBe(true)
  })

  it('draws answer buttons with nothing chosen while unanswered, and picks one', async () => {
    const w = mount(CInputChoices, {
      props: { modelValue: null, options: OPTIONS, buttons: true, inputId: 'g' },
    })
    const group = w.find('[data-choices]')
    expect(group.attributes('role')).toBe('radiogroup')
    expect(group.classes()).toEqual(expect.arrayContaining(['flex-row', 'flex-wrap', 'gap-2']))
    const buttons = w.findAll('[data-choice-button]')
    expect(buttons.map(b => b.attributes('role'))).toEqual(['radio', 'radio'])
    expect(buttons.map(b => b.attributes('aria-checked'))).toEqual(['false', 'false'])
    expect(buttons.map(b => b.attributes('tabindex'))).toEqual(['0', '-1'])
    expect(buttons[0].attributes('id')).toBe('g-user')
    await buttons[1].trigger('click')
    expect(w.emitted('update:modelValue')?.[0]).toEqual(['machine'])
  })

  it('outlines and tints the chosen answer like a chosen card', async () => {
    const w = mount(CInputChoices, {
      props: { modelValue: 'machine', options: OPTIONS, buttons: true },
    })
    const [user, machine] = w.findAll('[data-choice-button]')
    expect(machine.attributes('aria-checked')).toBe('true')
    expect(machine.attributes('data-state')).toBe('on')
    expect(machine.classes()).toEqual(expect.arrayContaining(['border-primary', 'bg-highlight']))
    expect(user.classes()).toEqual(expect.arrayContaining(['bg-surface', 'border-surface']))
    expect(machine.attributes('tabindex')).toBe('0')
    expect(user.attributes('tabindex')).toBe('-1')
    await machine.trigger('click')
    expect(w.emitted('update:modelValue')).toBeUndefined()
  })

  it('clears a clearable answer on a second press of the chosen one', async () => {
    const w = mount(CInputChoices, {
      props: { modelValue: 'user', options: OPTIONS, buttons: true, clearable: true },
    })
    await w.findAll('[data-choice-button]')[0].trigger('click')
    expect(w.emitted('update:modelValue')?.[0]).toEqual([null])
  })

  it('moves a pick-one answer with the arrow keys', async () => {
    const w = mount(CInputChoices, {
      props: { modelValue: 'user', options: OPTIONS, buttons: true },
    })
    await w.find('[data-choices]').trigger('keydown', { key: 'ArrowRight' })
    expect(w.emitted('update:modelValue')?.[0]).toEqual(['machine'])
  })

  it('shows the answer but takes no presses when disabled', async () => {
    const w = mount(CInputChoices, {
      props: { modelValue: 'user', options: OPTIONS, buttons: true, disabled: true },
    })
    const buttons = w.findAll('[data-choice-button]')
    expect(buttons[0].attributes('aria-checked')).toBe('true')
    expect(buttons.every(b => b.attributes('disabled') !== undefined)).toBe(true)
    await buttons[1].trigger('click')
    await w.find('[data-choices]').trigger('keydown', { key: 'ArrowRight' })
    expect(w.emitted('update:modelValue')).toBeUndefined()
  })

  it('draws an answer button with its icon, hint and test id, in a column on request', () => {
    const w = mount(CInputChoices, {
      props: {
        options: [
          {
            label: 'Exempt by law',
            value: 'law',
            hint: 'A law already covers it',
            icon: 'pi pi-book',
            testId: 'ex-law',
          },
        ],
        buttons: true,
        layout: 'column',
      },
    })
    expect(w.find('[data-choices]').classes()).toContain('flex-col')
    const button = w.get('[data-test-id="ex-law"]')
    expect(button.element.tagName).toBe('BUTTON')
    expect(button.find('i').classes()).toEqual(expect.arrayContaining(['pi', 'pi-book']))
    expect(button.text()).toContain('Exempt by law')
    expect(button.find('.text-caption').text()).toBe('A law already covers it')
  })

  it('toggles answer buttons in and out of an array when multiple', async () => {
    const w = mount(CInputChoices, {
      props: { modelValue: ['user'], options: OPTIONS, buttons: true, multiple: true },
    })
    expect(w.find('[data-choices]').attributes('role')).toBe('group')
    const [user, machine] = w.findAll('[data-choice-button]')
    expect(user.attributes('role')).toBe('checkbox')
    expect(user.attributes('aria-checked')).toBe('true')
    await machine.trigger('click')
    await user.trigger('click')
    expect(w.emitted('update:modelValue')).toEqual([[['user', 'machine']], [[]]])
  })

  it('lays answer buttons out in columns when the layout is grid', () => {
    const w = mount(CInputChoices, {
      props: { options: OPTIONS, buttons: true, multiple: true, layout: 'grid' },
    })
    const group = w.find('[data-choices]')
    expect(group.classes()).toEqual(expect.arrayContaining(['grid', 'gap-2']))
    expect(group.classes()).not.toContain('flex')
    expect(group.attributes('style')).toContain('auto-fill')
  })

  it('lays a grid in a fixed number of columns from md up, one on a phone', () => {
    const w = mount(CInputChoices, {
      props: { options: OPTIONS, buttons: true, layout: 'grid', columns: 4 },
    })
    const group = w.find('[data-choices]')
    expect(group.classes()).toEqual(
      expect.arrayContaining(['grid', 'grid-cols-1', 'md:grid-cols-4']),
    )
    expect(group.attributes('style') || '').not.toContain('auto-fill')
    // Cells stretch to the tallest, so each answer reads from the top.
    expect(w.find('[data-choice-button]').classes()).toContain('items-start')
  })
})
