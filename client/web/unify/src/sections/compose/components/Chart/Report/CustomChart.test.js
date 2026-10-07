import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount } from '@vue/test-utils'
import { nextTick, reactive, ref } from 'vue'
import { cloneDeep } from 'lodash-es'

// The custom chart editor is mounted the way the chart editor mounts it: the
// chart and the modules, with the option's parse error shared through
// `customOptionError`.

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: k => k }),
}))

vi.mock('@/sections/compose/composables/useExpressionScope', () => ({
  useExpressionScope: () => ({ scope: ref({}) }),
}))

const confirmRequire = vi.fn()
vi.mock('primevue/useconfirm', () => ({
  useConfirm: () => ({ require: confirmRequire }),
}))

import { compose } from '@planetcrust/human-js'
import CustomChart from './CustomChart.vue'

const ButtonStub = {
  name: 'Button',
  props: { label: { type: String, default: '' }, disabled: Boolean },
  emits: ['click'],
  template: '<button :disabled="disabled" @click="$emit(\'click\')">{{ label }}</button>',
}

// The code editor, as a textarea: what the user types reaches v-model.
const CodeEditorStub = {
  name: 'CCodeEditor',
  props: { modelValue: { type: String, default: '' } },
  emits: ['update:modelValue'],
  template:
    '<textarea class="code" :value="modelValue" @input="$emit(\'update:modelValue\', $event.target.value)" />',
}

const savedChart = () =>
  new compose.CustomChart({
    chartID: '42',
    config: {
      reports: [
        {
          moduleID: 'M1',
          dimensions: [{ field: 'stage', modifier: '(no grouping / buckets)' }],
          metrics: [{ field: 'count' }],
        },
      ],
      custom: {
        option: { series: [{ type: 'pie', encode: { itemName: 'dimension_0', value: 'count' } }] },
      },
    },
  })

function mountEditor(chart) {
  const error = ref(undefined)
  const wrapper = mount(CustomChart, {
    props: { chart: reactive(chart), modules: [{ moduleID: 'M1', fields: [] }] },
    global: {
      provide: { customOptionError: error },
      stubs: {
        Panel: { template: '<div><slot name="header" /><slot /></div>' },
        Button: ButtonStub,
        CCodeEditor: CodeEditorStub,
        CustomReport: true,
        CFormGroup: { template: '<div><slot /></div>' },
        Message: { template: '<div class="message"><slot /></div>' },
      },
      directives: { tooltip: {} },
      mocks: { $t: k => k },
      config: { warnHandler: () => {} },
    },
  })
  return { wrapper, error, chart: wrapper.props('chart') }
}

describe('the custom chart editor', () => {
  beforeEach(() => confirmRequire.mockReset())

  it('opens an existing chart without changing it', async () => {
    const chart = savedChart()
    const before = cloneDeep(chart)
    const { wrapper } = mountEditor(chart)
    await nextTick()

    expect(cloneDeep(wrapper.props('chart'))).toEqual(before)
    expect(wrapper.find('textarea').element.value).toContain('"pie"')
  })

  it('keeps the last option that parsed and reports the text that does not', async () => {
    const { wrapper, error, chart } = mountEditor(savedChart())

    await wrapper.find('textarea').setValue('{ "series": [')
    expect(error.value).toBeTruthy()
    expect(chart.config.custom.option.series[0].type).toBe('pie')
    expect(wrapper.find('[data-testid="custom-chart-issues"]').text()).toContain('invalid_json')

    await wrapper.find('textarea').setValue('{ "series": [{ "type": "bar" }] }')
    expect(error.value).toBeUndefined()
    expect(chart.config.custom.option).toEqual({ series: [{ type: 'bar' }] })
  })

  it('lists validator errors beside the option', async () => {
    const { wrapper } = mountEditor(savedChart())

    await wrapper
      .find('textarea')
      .setValue('{ "series": [{ "type": "bar", "encode": { "x": "stage" } }] }')

    expect(wrapper.find('[data-testid="custom-chart-issues"]').text()).toContain(
      'series.0.encode.x',
    )
  })

  it('asks before a starter replaces an option the author wrote', async () => {
    const { wrapper, chart } = mountEditor(savedChart())

    await wrapper.find('[data-testid="custom-chart-starter-pie"]').trigger('click')
    expect(confirmRequire).toHaveBeenCalledOnce()

    confirmRequire.mock.calls[0][0].accept()
    await nextTick()
    expect(chart.config.custom.option.series[0]).toMatchObject({
      type: 'pie',
      encode: { itemName: 'dimension_0', value: 'count' },
    })
  })

  it('swaps one starter for another on a new chart without asking', async () => {
    const chart = new compose.CustomChart({
      config: {
        reports: [
          {
            moduleID: 'M1',
            dimensions: [{ field: 'a' }, { field: 'b' }],
            metrics: [{ field: 'amount', aggregate: 'SUM' }],
          },
        ],
      },
    })
    const { wrapper } = mountEditor(chart)

    await wrapper.find('[data-testid="custom-chart-starter-sankey"]').trigger('click')
    await wrapper.find('[data-testid="custom-chart-starter-heatmap"]').trigger('click')

    expect(confirmRequire).not.toHaveBeenCalled()
    expect(wrapper.props('chart').config.custom.option.series[0]).toMatchObject({
      type: 'heatmap',
      data: { $report: 0, as: 'rows', columns: ['dimension_1', 'dimension_0', 'sum_amount'] },
    })
  })

  it('offers a starter only when report 1 has the dimensions it needs', () => {
    const { wrapper } = mountEditor(savedChart())

    expect(wrapper.find('[data-testid="custom-chart-starter-sankey"]').element.disabled).toBe(true)
    expect(wrapper.find('[data-testid="custom-chart-starter-pie"]').element.disabled).toBe(false)
    // A gauge shows one number: with a dimension, its values would stack.
    expect(wrapper.find('[data-testid="custom-chart-starter-gauge"]').element.disabled).toBe(true)
  })
})
