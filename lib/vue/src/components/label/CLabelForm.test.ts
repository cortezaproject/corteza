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
