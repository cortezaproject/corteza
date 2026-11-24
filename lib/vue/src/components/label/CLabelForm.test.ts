import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import CLabelForm from './CLabelForm.vue'

const draft = { name: '', color: 'gray', icon: 'pi pi-tag' }
const icons = (compact: boolean) =>
  mount(CLabelForm, { props: { modelValue: draft, compact } }).find('[data-label-form-icons]')

describe('CLabelForm', () => {
  it('shows every icon without a scroll box by default', () => {
    expect(icons(false).classes()).not.toContain('overflow-y-auto')
    expect(
      icons(false)
        .classes()
        .some(c => c.startsWith('max-h-')),
    ).toBe(false)
  })

  it('scrolls the icons when compact', () => {
    expect(icons(true).classes()).toEqual(expect.arrayContaining(['max-h-32', 'overflow-y-auto']))
  })
})

describe('CLabelForm icon choice', () => {
  const form = (icon: string) =>
    mount(CLabelForm, { props: { modelValue: { name: 'Urgent', color: 'gray', icon } } })

  it('offers no icon first, picked while the label has none', () => {
    const w = form('')
    const first = w.find('[data-label-form-icons] button')
    expect(first.attributes('data-icon-option')).toBe('none')
    expect(first.attributes('aria-pressed')).toBe('true')
    expect(w.find('[data-icon-option="pi pi-tag"]').attributes('aria-pressed')).toBe('false')
  })

  it('takes a picked icon off when no icon is clicked', async () => {
    const w = form('pi pi-flag')
    expect(w.find('[data-icon-option="none"]').attributes('aria-pressed')).toBe('false')
    await w.find('[data-icon-option="none"]').trigger('click')
    expect(w.emitted('update:modelValue')?.at(-1)).toEqual([
      { name: 'Urgent', color: 'gray', icon: '' },
    ])
  })
})
