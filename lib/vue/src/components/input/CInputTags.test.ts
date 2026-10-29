import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import CInputTags from './CInputTags.vue'

const mountTags = (modelValue: string[], props = {}) =>
  mount(CInputTags, { props: { modelValue, testId: 'roles', ...props }, attachTo: document.body })

const emitted = (w: ReturnType<typeof mountTags>) =>
  (w.emitted('update:modelValue') || []).map(e => e[0])

describe('CInputTags', () => {
  it('shows each value as a chip and tests the field and its input', () => {
    const w = mountTags(['Support agents', 'Supervisors'])
    expect(w.find('[data-test-id="roles"]').exists()).toBe(true)
    expect(w.find('input[data-test-id="roles-input"]').exists()).toBe(true)
    expect(w.text()).toContain('Support agents')
    expect(w.text()).toContain('Supervisors')
    expect(w.findAll('[aria-label="general.label.removeTag"]')).toHaveLength(2)
  })

  it('adds what was typed on Enter, comma and leaving the field, trimmed', async () => {
    const w = mountTags(['EU'])
    const input = w.find('input')

    await input.setValue('  US ')
    await input.trigger('keydown', { key: 'Enter', code: 'Enter' })
    await input.setValue('UK')
    await input.trigger('keydown', { key: ',', code: 'Comma' })
    await input.setValue('CH')
    await input.trigger('blur')

    expect(emitted(w)).toEqual([
      ['EU', 'US'],
      ['EU', 'UK'],
      ['EU', 'CH'],
    ])
    expect((input.element as HTMLInputElement).value).toBe('')
  })

  it('keeps a value once and ignores an empty entry', async () => {
    const w = mountTags(['EU'])
    const input = w.find('input')

    await input.setValue('EU')
    await input.trigger('keydown', { key: ',', code: 'Comma' })
    await input.setValue('   ')
    await input.trigger('blur')

    expect(emitted(w)).toEqual([['EU']])
  })

  it('removes the last value on Backspace in an empty input', async () => {
    const w = mountTags(['EU', 'US'])
    await w.find('input').trigger('keydown', { key: 'Backspace', code: 'Backspace' })
    expect(emitted(w)).toEqual([['EU']])
  })

  it('offers no remove buttons and no placeholder when disabled', () => {
    const w = mountTags(['EU'], { disabled: true, placeholder: 'Add a country' })
    expect(w.find('[aria-label="general.label.removeTag"]').exists()).toBe(false)
    expect(w.find('input').attributes('placeholder') || '').toBe('')
  })
})
