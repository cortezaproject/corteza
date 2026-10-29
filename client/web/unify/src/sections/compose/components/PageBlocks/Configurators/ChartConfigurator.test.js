import { describe, it, expect, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { ref } from 'vue'
import { compose } from '@planetcrust/human-js'

const MODULE = {
  moduleID: 'M1',
  fields: [
    { fieldID: 'F1', name: 'title', label: 'Title' },
    { fieldID: 'F2', name: 'amount', label: 'Amount' },
  ],
}

const CHARTS = {
  C1: { chartID: 'C1', config: { reports: [{ moduleID: 'M1', metrics: [{ type: 'bar' }] }] } },
  C2: { chartID: 'C2', config: { reports: [{ moduleID: 'M2', metrics: [{ type: 'bar' }] }] } },
}

vi.mock('@planetcrust/human-vue', () => ({
  components: { CInputSelect: { name: 'CInputSelect', template: '<div />' } },
  useModuleStore: () => ({ getByID: id => (id === MODULE.moduleID ? MODULE : null) }),
  useChartStore: () => ({ findByID: ({ chartID }) => Promise.resolve(CHARTS[chartID]) }),
}))

vi.mock('@planetcrust/human-vue/src/components/input/CInputChart.vue', () => ({
  default: { name: 'CInputChart', props: ['modelValue'], template: '<div />' },
}))

vi.mock('vue-router', () => ({ useRouter: () => ({ push: vi.fn() }) }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (k, d) => d ?? k }) }))

import ChartConfigurator from './ChartConfigurator.vue'

const stub = (name, props = []) => ({ name, props, template: '<div><slot /></div>' })

const SelectStub = { name: 'CInputSelect', props: ['modelValue', 'options'], template: '<div />' }
const FieldPickerStub = {
  name: 'CFieldPicker',
  props: ['modelValue', 'allFields'],
  template: '<div />',
}
const ToggleStub = {
  name: 'CInputToggleCard',
  props: ['modelValue', 'label'],
  template: '<div />',
}

function mountConfigurator(options, { blocks, page = {} } = {}) {
  const blockDraft = ref(new compose.PageBlockChart({ kind: 'Chart', options }))

  const wrapper = mount(ChartConfigurator, {
    props: { namespace: { namespaceID: 'N1' }, page, ...(blocks ? { blocks } : {}) },
    global: {
      provide: { blockDraft, $ComposeAPI: {} },
      mocks: { $t: k => k },
      stubs: {
        CFormSection: stub('CFormSection', ['title']),
        CFormGroup: stub('CFormGroup', ['label']),
        Button: stub('Button'),
        CInputSelect: SelectStub,
        CFieldPicker: FieldPickerStub,
        CInputToggleCard: ToggleStub,
      },
    },
  })

  return { blockDraft, wrapper }
}

const drillDown = extra => ({
  enabled: true,
  blockID: '',
  recordListOptions: { fields: [] },
  ...extra,
})

const recordList = (blockID, moduleID) => ({
  kind: 'RecordList',
  blockID,
  title: `List ${blockID}`,
  options: { moduleID },
})

describe('ChartConfigurator drill-down', () => {
  it('starts another chart without the previous drill-down', async () => {
    const { blockDraft, wrapper } = mountConfigurator({
      chartID: 'C1',
      drillDown: drillDown({ blockID: '7', recordListOptions: { fields: ['title'] } }),
    })
    await flushPromises()

    wrapper.getComponent({ name: 'CInputChart' }).vm.$emit('update:modelValue', 'C2')
    await flushPromises()

    expect(blockDraft.value.options.chartID).toBe('C2')
    expect(blockDraft.value.options.drillDown).toEqual({
      enabled: false,
      blockID: '',
      recordListOptions: { fields: [] },
    })
  })

  it('leaves the drill-down of the chart it opens on alone', async () => {
    const saved = drillDown({ blockID: '7', recordListOptions: { fields: ['title'] } })
    const { blockDraft } = mountConfigurator({ chartID: 'C1', drillDown: saved })
    await flushPromises()

    expect(blockDraft.value.options.drillDown).toEqual(saved)
  })

  it('offers the record lists on the builder, not only the saved page', async () => {
    const { wrapper } = mountConfigurator(
      { chartID: 'C1', drillDown: drillDown() },
      {
        page: { blocks: [recordList('3', 'M1')] },
        blocks: [recordList('3', 'M1'), recordList('5', 'M1'), recordList('6', 'M2')],
      },
    )
    await flushPromises()

    const options = wrapper.getComponent(SelectStub).props('options')
    expect(options.map(o => o.value)).toEqual(['3', '5'])
  })

  it('shows fields Corteza stored by ID as selected', async () => {
    const { wrapper } = mountConfigurator({
      chartID: 'C1',
      drillDown: drillDown({ recordListOptions: { fields: ['F2', 'title'] } }),
    })
    await flushPromises()

    expect(wrapper.getComponent(FieldPickerStub).props('modelValue')).toEqual(['amount', 'title'])
  })
})

describe('ChartConfigurator live filter', () => {
  it('turns the live filter on', async () => {
    const { blockDraft, wrapper } = mountConfigurator({ chartID: 'C1' })
    await flushPromises()

    const toggle = wrapper
      .findAllComponents(ToggleStub)
      .find(t => t.props('label') === 'block.chart.enableLiveFilter')
    expect(toggle.props('modelValue')).toBe(false)

    toggle.vm.$emit('update:modelValue', true)
    expect(blockDraft.value.options.liveFilterEnabled).toBe(true)
  })
})
