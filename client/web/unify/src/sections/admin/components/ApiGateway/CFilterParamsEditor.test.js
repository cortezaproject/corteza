import { mountWithContext } from '@planetcrust/human-test-utils'
import { flushPromises } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import { reactive } from 'vue'
import CFilterParamsEditor from './CFilterParamsEditor.vue'

const Select = {
  name: 'CInputSelect',
  props: ['modelValue', 'options', 'optionValue'],
  emits: ['update:modelValue'],
  template: '<div data-select :data-value="JSON.stringify(modelValue)" />',
}

const mountEditor = filter =>
  mountWithContext(
    CFilterParamsEditor,
    { automationAPI: { workflowList: async () => ({ set: [] }) } },
    {
      props: { filter },
      global: {
        stubs: {
          CFormGroup: {
            props: ['label', 'description'],
            template:
              '<div><label>{{ label }}</label><slot /><small v-if="description">{{ description }}</small></div>',
          },
          InputText: {
            props: ['modelValue'],
            template: '<input type="text" :value="modelValue" />',
          },
          CInputSelect: Select,
          Password: {
            props: ['modelValue'],
            template: '<input type="password" data-password :value="modelValue" />',
          },
        },
      },
    },
  )

describe('Redirection status', () => {
  const redirection = value =>
    reactive({
      ref: 'redirection',
      params: [
        { label: 'status', type: 'status', value },
        { label: 'location', type: 'text', value: 'https://example.com' },
      ],
    })

  it('shows a status stored as a string selected', async () => {
    const w = mountEditor(redirection('302'))
    await flushPromises()

    const select = w.findComponent(Select)
    expect(select.props('modelValue')).toBe(302)
    expect(select.props('options').map(o => o.value)).toContain(302)
  })

  it('shows a status stored as a number selected', async () => {
    const w = mountEditor(redirection(307))
    await flushPromises()

    expect(w.findComponent(Select).props('modelValue')).toBe(307)
  })

  it('keeps the picked status', async () => {
    const filter = redirection(undefined)
    const w = mountEditor(filter)
    await flushPromises()

    w.findComponent(Select).vm.$emit('update:modelValue', 301)
    expect(filter.params[0].value).toBe(301)
  })
})
