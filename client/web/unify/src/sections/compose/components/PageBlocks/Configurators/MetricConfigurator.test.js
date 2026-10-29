import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { ref } from 'vue'
import { compose } from '@planetcrust/human-js'

vi.mock('@planetcrust/human-vue', () => ({
  components: {
    CInputSelect: { name: 'CInputSelect', template: '<div />' },
    CInputColorPicker: { name: 'CInputColorPicker', props: ['modelValue'], template: '<div />' },
  },
  useModuleStore: () => ({ getByID: () => null }),
}))

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))

vi.mock('@/sections/compose/composables/useExpressionScope', () => ({
  useExpressionScope: () => ({ scope: {} }),
}))

import MetricConfigurator from './MetricConfigurator.vue'

const stub = (name, props = []) => ({ name, props, template: '<div><slot /></div>' })

const SelectStub = {
  name: 'CInputSelect',
  props: ['modelValue', 'options', 'placeholder'],
  template: '<div />',
}
const InputNumberStub = { name: 'InputNumber', props: ['modelValue'], template: '<div />' }

// Renders the detail pane of every metric
const ListDetailStub = {
  name: 'CListDetail',
  props: ['modelValue', 'selected'],
  template:
    '<div><template v-for="(item, index) in modelValue" :key="index"><slot name="detail" :item="item" :index="index" /></template></div>',
}

const recordList = (blockID, moduleID) => ({
  kind: 'RecordList',
  blockID,
  title: `List ${blockID}`,
  options: { moduleID },
})

function mountConfigurator(metric, { blocks, page = {} } = {}) {
  const blockDraft = ref(
    new compose.PageBlockMetric({
      kind: 'Metric',
      options: { metrics: [{ moduleID: 'M1', ...metric }] },
    }),
  )

  const wrapper = mount(MetricConfigurator, {
    props: { namespace: { namespaceID: 'N1' }, page, ...(blocks ? { blocks } : {}) },
    global: {
      provide: { blockDraft },
      mocks: { $t: k => k },
      stubs: {
        CListDetail: ListDetailStub,
        CFormSection: stub('CFormSection', ['title']),
        CFormGroup: stub('CFormGroup', ['label']),
        Button: stub('Button'),
        Checkbox: { name: 'Checkbox', props: ['modelValue'], template: '<input />' },
        InputText: { name: 'InputText', props: ['modelValue'], template: '<input />' },
        InputNumber: InputNumberStub,
        CInputSelect: SelectStub,
        CInputModule: stub('CInputModule', ['modelValue']),
        CInputModuleField: stub('CInputModuleField', ['modelValue']),
        CInputExpression: stub('CInputExpression', ['modelValue']),
        CExpressionHint: stub('CExpressionHint'),
      },
    },
  })

  return { blockDraft, wrapper }
}

const drillDownSelect = wrapper =>
  wrapper
    .findAllComponents(SelectStub)
    .find(s => s.props('placeholder') === 'block.metric.drillDown.openInModal')

describe('MetricConfigurator drill-down target', () => {
  it('picks a record list of the metric module from the builder', () => {
    const { blockDraft, wrapper } = mountConfigurator(
      { drillDown: { enabled: true, blockID: '', recordListOptions: { fields: [] } } },
      { blocks: [recordList('3', 'M1'), recordList('4', 'M2'), recordList('0', 'M1')] },
    )

    const select = drillDownSelect(wrapper)
    expect(select.props('options')).toEqual([{ label: 'List 3', value: '3' }])

    select.vm.$emit('update:modelValue', '3')
    expect(blockDraft.value.options.metrics[0].drillDown.blockID).toBe('3')

    select.vm.$emit('update:modelValue', null)
    expect(blockDraft.value.options.metrics[0].drillDown.blockID).toBe('')
  })

  it('falls back to the saved page outside the builder', () => {
    const { wrapper } = mountConfigurator(
      { drillDown: { enabled: true, blockID: '5', recordListOptions: { fields: [] } } },
      { page: { blocks: [recordList('5', 'M1')] } },
    )

    const select = drillDownSelect(wrapper)
    expect(select.props('modelValue')).toBe('5')
    expect(select.props('options').map(o => o.value)).toEqual(['5'])
  })
})

const recordsSelect = wrapper =>
  wrapper
    .findAllComponents(SelectStub)
    .find(s => (s.props('options') || []).some(o => o.label === 'block.metric.edit.recordsDeleted'))

describe('MetricConfigurator records to count', () => {
  it('sets whether the metric counts existing, all or only deleted records', async () => {
    const { blockDraft, wrapper } = mountConfigurator({})

    const select = recordsSelect(wrapper)
    expect(select.props('options').map(o => o.value)).toEqual([0, 1, 2])

    select.vm.$emit('update:modelValue', 2)
    expect(blockDraft.value.options.metrics[0].deleted).toBe(2)
    await wrapper.vm.$nextTick()
    expect(recordsSelect(wrapper).props('modelValue')).toBe(2)
  })

  it('opens on existing records without writing the setting', async () => {
    const { blockDraft, wrapper } = mountConfigurator({})
    blockDraft.value.options.metrics[0].deleted = undefined
    await wrapper.vm.$nextTick()

    expect(recordsSelect(wrapper).props('modelValue')).toBe(0)
    expect(blockDraft.value.options.metrics[0].deleted).toBe(undefined)
  })
})

describe('MetricConfigurator font size', () => {
  it('edits the value font size in pixels', () => {
    const { blockDraft, wrapper } = mountConfigurator({ valueStyle: { fontSize: '24' } })

    const input = wrapper.getComponent(InputNumberStub)
    expect(input.props('modelValue')).toBe(24)

    input.vm.$emit('update:modelValue', 32)
    expect(blockDraft.value.options.metrics[0].valueStyle.fontSize).toBe('32')

    input.vm.$emit('update:modelValue', null)
    expect(blockDraft.value.options.metrics[0].valueStyle.fontSize).toBe(undefined)
  })

  it('opens on no size without writing one', () => {
    const { blockDraft, wrapper } = mountConfigurator({})

    expect(wrapper.getComponent(InputNumberStub).props('modelValue')).toBe(null)
    expect(blockDraft.value.options.metrics[0].valueStyle.fontSize).toBe(undefined)
  })
})
