import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'

// Clicking or focusing a field opens the reference panel for it. Pickers
// (CInputTemplate, CInputModule, ...) set inheritAttrs: false and never pass
// focus or click on, so the listener sits on the wrapper, not the component.

vi.mock('./inputs/registry', () => ({
  resolveInputComponent: () => ({
    name: 'PickerStub',
    inheritAttrs: false,
    template: '<button class="picker" type="button" />',
  }),
}))

import DynamicInput from './DynamicInput.vue'

function mountInput(props) {
  return mount(DynamicInput, {
    props: { argument: 'template', type: 'TemplateSelector', showReferenceToggle: true, ...props },
    global: {
      stubs: { CFormGroup: { template: '<div><slot /></div>' }, Button: true },
      mocks: { $t: k => k },
    },
  })
}

describe('DynamicInput reference panel', () => {
  it('opens for a picker that drops click and focus listeners', async () => {
    const wrapper = mountInput()
    await wrapper.find('.picker').trigger('click')
    await wrapper.find('.picker').trigger('focusin')
    expect(wrapper.emitted('toggleReference')).toEqual([['template'], ['template']])
  })

  it("opens narrowed to the input's reference types when it has some", async () => {
    const wrapper = mountInput({ argument: 'attach', referenceTypes: ['RenderedDocument'] })
    await wrapper.find('.picker').trigger('click')
    expect(wrapper.emitted('toggleReference')).toEqual([
      [{ argument: 'attach', types: ['RenderedDocument'] }],
    ])
  })

  it('stays shut for an aggregate input, which references per row', async () => {
    const wrapper = mountInput({ aggregate: true, type: 'TemplateVariables' })
    await wrapper.find('.picker').trigger('click')
    expect(wrapper.emitted('toggleReference')).toBeUndefined()
  })

  it('makes the reference chip read-only only for an input that asks for it', () => {
    const chipReadonly = props =>
      mountInput({ isReference: true, referenceLabel: 'document', ...props })
        .findComponent({ name: 'CReferenceChip' })
        .props('readonly')

    expect(chipReadonly({ referenceReadonly: true })).toBe(true)
    expect(chipReadonly({ type: 'RecordSelector' })).toBe(false)
  })
})
