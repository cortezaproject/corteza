import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { ref } from 'vue'
import { compose } from '@planetcrust/human-js'

vi.mock('@planetcrust/human-vue', () => ({
  components: { CInputSelect: { name: 'CInputSelect', template: '<div />' } },
  useModuleStore: () => ({ getByID: () => null }),
}))

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))

vi.mock('@/sections/compose/composables/useExpressionScope', () => ({
  useExpressionScope: () => ({ scope: {} }),
}))

vi.mock('../Blocks/ProgressBlock.vue', () => ({
  default: { name: 'ProgressBlock', template: '<div />' },
}))

import ProgressConfigurator from './ProgressConfigurator.vue'
import CCheckbox from '@planetcrust/human-vue/src/components/input/CCheckbox.vue'

const stub = (name, props = []) => ({ name, props, template: '<div><slot /></div>' })

const InputNumberStub = {
  name: 'InputNumber',
  props: ['modelValue', 'placeholder', 'min', 'max'],
  template: '<div />',
}
const CheckboxStub = {
  name: 'Checkbox',
  props: ['modelValue', 'inputId'],
  template: '<input />',
}

function mountConfigurator(options = {}) {
  const blockDraft = ref(new compose.PageBlockProgress({ kind: 'Progress', options }))

  const wrapper = mount(ProgressConfigurator, {
    props: { namespace: { namespaceID: 'N1' } },
    global: {
      components: { CCheckbox },
      provide: { blockDraft },
      mocks: { $t: k => k },
      stubs: {
        CFormSection: stub('CFormSection', ['title']),
        CFormGroup: stub('CFormGroup', ['label']),
        CFormList: stub('CFormList'),
        Button: stub('Button'),
        CInputSelect: stub('CInputSelect'),
        InputNumber: InputNumberStub,
        Checkbox: CheckboxStub,
        CInputModule: stub('CInputModule', ['modelValue']),
        CInputModuleField: stub('CInputModuleField', ['modelValue']),
        CInputExpression: stub('CInputExpression', ['modelValue']),
        CExpressionHint: stub('CExpressionHint'),
      },
    },
  })

  return { blockDraft, wrapper }
}

const staticInput = (wrapper, placeholder) =>
  wrapper.findAllComponents(InputNumberStub).find(i => i.props('placeholder') === placeholder)

const checkbox = (wrapper, id) =>
  wrapper.findAllComponents(CheckboxStub).find(c => c.props('inputId') === id)

describe('ProgressConfigurator static values', () => {
  for (const [key, placeholder] of [
    ['value', 'block.progress.value.fixed'],
    ['minValue', 'block.progress.minValue.fixed'],
    ['maxValue', 'block.progress.maxValue.fixed'],
  ]) {
    it(`takes a negative ${key}`, () => {
      const { blockDraft, wrapper } = mountConfigurator()
      const input = staticInput(wrapper, placeholder)

      expect(input.props('min')).toBe(undefined)

      input.vm.$emit('update:modelValue', -25)
      expect(blockDraft.value.options[key].default).toBe(-25)
    })
  }
})

describe('ProgressConfigurator stripes', () => {
  it('turns stripes and their animation on', () => {
    const { blockDraft, wrapper } = mountConfigurator()

    expect(checkbox(wrapper, 'striped').props('modelValue')).toBe(false)
    expect(checkbox(wrapper, 'animated').props('modelValue')).toBe(false)

    checkbox(wrapper, 'striped').vm.$emit('update:modelValue', true)
    checkbox(wrapper, 'animated').vm.$emit('update:modelValue', true)

    expect(blockDraft.value.options.display.striped).toBe(true)
    expect(blockDraft.value.options.display.animated).toBe(true)
  })

  it('shows what Corteza stored', () => {
    const { wrapper } = mountConfigurator({ display: { striped: true, animated: true } })

    expect(checkbox(wrapper, 'striped').props('modelValue')).toBe(true)
    expect(checkbox(wrapper, 'animated').props('modelValue')).toBe(true)
  })
})
