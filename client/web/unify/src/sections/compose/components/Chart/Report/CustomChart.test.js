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
import { newCustomConfig } from '../../../lib/custom-chart'
import CDialog from '@planetcrust/human-vue/src/components/dialog/CDialog.vue'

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
      components: { CDialog },
      provide: { customOptionError: error },
      stubs: {
        Panel: { template: '<div><slot name="header" /><slot /></div>' },
        Button: ButtonStub,
        CCodeEditor: CodeEditorStub,
        CustomReport: true,
        CFormGroup: { template: '<div><slot /></div>' },
        Message: { template: '<div class="message"><slot /></div>' },
        // The picker dialog shows its tiles only while it is open.
        Dialog: { props: ['visible'], template: '<div v-if="visible"><slot /></div>' },
        // jsdom has no canvas to draw a thumbnail on.
        CustomStarterThumb: true,
      },
      directives: { tooltip: {} },
      mocks: { $t: k => k },
      config: { warnHandler: () => {} },
    },
  })
  return { wrapper, error, chart: wrapper.props('chart') }
}

const openPicker = wrapper =>
  wrapper.find('[data-testid="custom-chart-starters-open"]').trigger('click')

describe('the custom chart editor', () => {
  beforeEach(() => confirmRequire.mockReset())

  it('opens an existing chart without changing it', async () => {
    const chart = savedChart()
    const before = cloneDeep(chart)
    const { wrapper } = mountEditor(chart)
    await nextTick()

    expect(cloneDeep(wrapper.props('chart'))).toEqual(before)
    expect(wrapper.find('textarea').element.value).toContain('"pie"')
    expect(wrapper.find('[data-testid="custom-chart-starter-pie"]').exists()).toBe(false)
  })

  it('opens a new chart on the templates, every one of them pickable', async () => {
    const { wrapper } = mountEditor(new compose.CustomChart({ config: newCustomConfig() }))
    await nextTick()

    const tiles = wrapper.findAll('button[data-testid^="custom-chart-starter-"]')
    expect(tiles.length).toBeGreaterThan(30)
    expect(tiles.filter(b => b.element.disabled)).toEqual([])
    expect(wrapper.find('[data-testid^="custom-chart-starter-misfit-"]').exists()).toBe(false)
  })

  it.each([
    ['sankey', 2, 0],
    ['stage', 3, 0],
    ['candlestick', 1, 4],
    ['gauge', 0, 1],
    ['pie', 1, 0],
  ])(
    'gives a new report what %s reads: %i dimension rows, %i metric rows',
    async (id, dimensions, metrics) => {
      const { wrapper, chart } = mountEditor(new compose.CustomChart({ config: newCustomConfig() }))
      await nextTick()

      await wrapper.find(`[data-testid="custom-chart-starter-${id}"]`).trigger('click')
      await nextTick()

      const report = chart.config.reports[0]
      expect(report.dimensions).toHaveLength(dimensions)
      for (const d of report.dimensions) expect(d.field).toBeUndefined()
      expect(report.metrics[0]).toEqual({ field: 'count' })
      expect(report.metrics.slice(1)).toEqual(Array(metrics).fill({ field: undefined }))
      expect(confirmRequire).not.toHaveBeenCalled()
      expect(wrapper.find('[data-testid="custom-chart-starter-pie"]').exists()).toBe(false)
    },
  )

  it('redraws a template picked on a new chart once its fields are chosen', async () => {
    const { wrapper, chart } = mountEditor(new compose.CustomChart({ config: newCustomConfig() }))
    await nextTick()
    await wrapper.find('[data-testid="custom-chart-starter-sankey"]').trigger('click')

    const report = chart.config.reports[0]
    report.moduleID = 'M1'
    report.dimensions[0].field = 'source'
    report.dimensions[1].field = 'region'
    report.metrics.push({ field: 'amount', aggregate: 'SUM' })
    await nextTick()
    await nextTick()

    expect(chart.config.custom.option.series[0]).toMatchObject({
      type: 'sankey',
      links: { source: 'dimension_0', target: 'dimension_1', value: 'sum_amount' },
    })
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

    await openPicker(wrapper)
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

    await openPicker(wrapper)
    await wrapper.find('[data-testid="custom-chart-starter-sankey"]').trigger('click')
    // Picking closes the picker.
    expect(wrapper.find('[data-testid="custom-chart-starter-heatmap"]').exists()).toBe(false)
    await openPicker(wrapper)
    await wrapper.find('[data-testid="custom-chart-starter-heatmap"]').trigger('click')

    expect(confirmRequire).not.toHaveBeenCalled()
    expect(wrapper.props('chart').config.custom.option.series[0]).toMatchObject({
      type: 'heatmap',
      data: { $report: 0, as: 'rows', columns: ['dimension_1', 'dimension_0', 'sum_amount'] },
    })
  })

  it('rewrites an untouched template when report 1 gains columns, and leaves an edited one', async () => {
    const chart = new compose.CustomChart({ config: newCustomConfig() })
    const { wrapper } = mountEditor(chart)
    const report = wrapper.props('chart').config.reports[0]

    report.moduleID = 'M1'
    report.dimensions = [{ field: 'stage', modifier: '(no grouping / buckets)' }]
    report.metrics = [{ field: 'amount', aggregate: 'SUM' }]
    await nextTick()
    await nextTick()
    expect(wrapper.props('chart').config.custom.option.series[0].encode).toEqual({
      x: 'dimension_0',
      y: 'sum_amount',
    })

    const code = wrapper.find('textarea.code')
    await code.setValue('{ "series": [{ "type": "pie" }] }')
    report.metrics = [{ field: 'days', aggregate: 'AVG' }]
    await nextTick()
    expect(code.element.value).toBe('{ "series": [{ "type": "pie" }] }')
  })

  it('offers a starter only when report 1 has the dimensions it needs, and says why', async () => {
    const { wrapper } = mountEditor(savedChart())
    await openPicker(wrapper)

    expect(wrapper.find('[data-testid="custom-chart-starter-sankey"]').element.disabled).toBe(true)
    expect(wrapper.find('[data-testid="custom-chart-starter-pie"]').element.disabled).toBe(false)
    // A gauge shows one number: with a dimension, its values would stack.
    expect(wrapper.find('[data-testid="custom-chart-starter-gauge"]').element.disabled).toBe(true)
    expect(
      wrapper.find('[data-testid="custom-chart-starter-misfit-sankey"]').attributes('aria-label'),
    ).toBe('chart.edit.custom.starter.fit.needs')
    expect(wrapper.find('[data-testid="custom-chart-starter-misfit-pie"]').exists()).toBe(false)
  })

  it('links every template to its page of the ECharts reference', async () => {
    const { wrapper } = mountEditor(savedChart())
    await openPicker(wrapper)

    const href = id =>
      wrapper.find(`[data-testid="custom-chart-starter-docs-${id}"]`).attributes('href')
    expect(href('funnel')).toBe('https://echarts.apache.org/en/option.html#series-funnel')
    expect(href('calendar')).toBe('https://echarts.apache.org/en/option.html#calendar')
  })
})
