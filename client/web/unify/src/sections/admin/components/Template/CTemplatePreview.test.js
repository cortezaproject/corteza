import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

vi.mock('@planetcrust/human-vue', () => ({
  components: {
    CCodeEditor: { name: 'CCodeEditor', template: '<div />' },
    CInputSelect: {
      name: 'CInputSelect',
      props: ['modelValue', 'options'],
      emits: ['update:modelValue'],
      template: '<div />',
    },
    CSegmented: { name: 'CSegmented', template: '<div />' },
    CTypeChip: { name: 'CTypeChip', template: '<span />' },
  },
}))

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (k, p) => (p ? `${k} ${JSON.stringify(p)}` : k) }),
}))

import CTemplatePreview from './CTemplatePreview.vue'

const TEMPLATE = {
  templateID: 'T1',
  type: 'text/pdf',
  template: '<p>{{.name}}</p>',
  canUpdateTemplate: true,
}

const InputNumber = {
  name: 'InputNumber',
  props: ['modelValue'],
  emits: ['update:modelValue'],
  template: '<div />',
}

let requests

function mountPreview() {
  const api = {
    templateRenderDrivers: async () => ({
      set: [{ inputTypes: ['text/html'], outputTypes: ['application/pdf'] }],
    }),
    templateRenderEndpoint: () => '/render',
    api: () => ({
      request: async req => {
        requests.push(req)
        return { data: new Blob(['%PDF'], { type: 'application/pdf' }) }
      },
    }),
  }

  return mount(CTemplatePreview, {
    props: { template: TEMPLATE },
    global: {
      mocks: { $t: k => k },
      provide: { $SystemAPI: api },
      directives: { tooltip: {} },
      stubs: {
        InputNumber,
        Button: true,
        Message: true,
        CFormGroup: true,
        InputText: true,
      },
    },
  })
}

function byTestId(wrapper, name, id) {
  return wrapper.findAllComponents({ name }).find(c => c.attributes('data-test-id') === id)
}

async function settle() {
  await flushPromises()
  await vi.runAllTimersAsync()
  await flushPromises()
}

function lastOptions() {
  return requests[requests.length - 1].data.options
}

describe('CTemplatePreview PDF page controls', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    requests = []
    window.localStorage.clear()
    window.URL.createObjectURL = () => 'blob:preview'
    window.URL.revokeObjectURL = () => {}
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  // CInputSelect fills its container by default; in the toolbar each select
  // keeps its own width so the page controls share one row.
  it('keeps each page control select to its own width', async () => {
    const wrapper = mountPreview()
    await settle()

    for (const id of [
      'template-preview-page-size',
      'template-preview-margin',
      'template-preview-scale',
    ]) {
      expect(byTestId(wrapper, 'CInputSelect', id).classes()).toContain('!w-auto')
    }
  })

  it('offers margin and scale presets, with no number fields by default', async () => {
    const wrapper = mountPreview()
    await settle()

    const margin = byTestId(wrapper, 'CInputSelect', 'template-preview-margin')
    const scale = byTestId(wrapper, 'CInputSelect', 'template-preview-scale')

    expect(margin.props('modelValue')).toBe(0.3)
    expect(margin.props('options').map(o => o.value)).toEqual([0, 0.3, 0.5, 1, 'custom'])
    expect(scale.props('modelValue')).toBe(100)
    expect(scale.props('options').map(o => o.value)).toContain('custom')
    expect(byTestId(wrapper, 'InputNumber', 'template-preview-margin-custom')).toBeUndefined()
    expect(byTestId(wrapper, 'InputNumber', 'template-preview-scale-custom')).toBeUndefined()
  })

  it('renders with the picked presets', async () => {
    const wrapper = mountPreview()
    await settle()

    byTestId(wrapper, 'CInputSelect', 'template-preview-margin').vm.$emit('update:modelValue', 1)
    byTestId(wrapper, 'CInputSelect', 'template-preview-scale').vm.$emit('update:modelValue', 150)
    await settle()

    expect(lastOptions()).toMatchObject({ margin: '1', contentScale: '1.5' })
  })

  it('shows a number field on Custom and renders with what is typed there', async () => {
    const wrapper = mountPreview()
    await settle()

    byTestId(wrapper, 'CInputSelect', 'template-preview-margin').vm.$emit(
      'update:modelValue',
      'custom',
    )
    await settle()

    const field = byTestId(wrapper, 'InputNumber', 'template-preview-margin-custom')
    expect(field.props('modelValue')).toBe(0.3)

    // A preset value typed into Custom keeps Custom picked
    field.vm.$emit('update:modelValue', 0.5)
    await settle()
    expect(byTestId(wrapper, 'CInputSelect', 'template-preview-margin').props('modelValue')).toBe(
      'custom',
    )
    expect(lastOptions().margin).toBe('0.5')

    byTestId(wrapper, 'CInputSelect', 'template-preview-scale').vm.$emit(
      'update:modelValue',
      'custom',
    )
    await settle()
    byTestId(wrapper, 'InputNumber', 'template-preview-scale-custom').vm.$emit(
      'update:modelValue',
      85,
    )
    await settle()
    expect(lastOptions().contentScale).toBe('0.85')
  })

  it('shows a remembered value that is not a preset as Custom', async () => {
    window.localStorage.setItem(
      'human.templatePreview.T1',
      JSON.stringify({ variables: {}, options: { margin: 0.7, contentScale: 0.8 } }),
    )
    const wrapper = mountPreview()
    await settle()

    expect(byTestId(wrapper, 'CInputSelect', 'template-preview-margin').props('modelValue')).toBe(
      'custom',
    )
    expect(
      byTestId(wrapper, 'InputNumber', 'template-preview-margin-custom').props('modelValue'),
    ).toBe(0.7)
    expect(byTestId(wrapper, 'CInputSelect', 'template-preview-scale').props('modelValue')).toBe(
      'custom',
    )
    expect(
      byTestId(wrapper, 'InputNumber', 'template-preview-scale-custom').props('modelValue'),
    ).toBe(80)
  })
})
