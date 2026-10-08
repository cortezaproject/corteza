import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

// A custom chart hands echarts the author's option over the reports' raw rows.
// Every dimension column reads the way a typed chart's one dimension does, the
// option is rebuilt rather than merged, and a click drills into the row it
// landed on.

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (k, p) => (p?.error ? `${k}: ${p.error}` : k) }),
}))

const registered = vi.fn(() => Promise.resolve())

const module = {
  moduleID: '201',
  fields: [
    { name: 'stage', kind: 'Select', options: { options: [{ value: 'won', text: 'Closed won' }] } },
    { name: 'paid', kind: 'Bool', options: { trueLabel: 'Paid', falseLabel: 'Unpaid' } },
  ],
}

// The shell's dark flag, flipped by the dark-mode test.
const dark = vi.hoisted(() => ({ ref: undefined }))

vi.mock('@planetcrust/human-vue', async () => {
  dark.ref = (await import('vue')).ref(false)
  return {
    useIsDark: () => dark.ref,
    useModuleStore: () => ({ getByID: id => (id === '201' ? module : undefined) }),
    useRecordStore: () => ({ getByID: () => undefined, resolveRecordLabels: vi.fn() }),
    registerAllEchartsModules: () => registered(),
    components: {
      CChart: {
        name: 'CChart',
        props: ['chart', 'replace'],
        emits: ['click', 'error'],
        template: '<div />',
      },
    },
  }
})

import ChartRenderer from './ChartRenderer.vue'

const rows = [
  { dimension_0: 'won', dimension_1: '1', count: 2 },
  // A false Bool comes back empty.
  { dimension_0: null, dimension_1: '', count: 1 },
]

const chart = option => ({
  chartID: '101',
  config: {
    reports: [
      {
        moduleID: '201',
        dimensions: [
          { field: 'stage', modifier: '(no grouping / buckets)' },
          { field: 'paid', modifier: '(no grouping / buckets)' },
        ],
        metrics: [{ field: 'count' }],
      },
    ],
    custom: { option },
  },
})

const barOption = {
  xAxis: { type: 'category' },
  yAxis: {},
  series: [{ type: 'bar', encode: { x: 'dimension_0', y: 'count' } }],
}

function render(c, reporter = vi.fn(() => Promise.resolve(rows))) {
  const wrapper = mount(ChartRenderer, {
    props: { chart: c, reporter },
    global: { stubs: { ProgressSpinner: true } },
  })
  return { wrapper, reporter }
}

beforeEach(() => registered.mockClear())

describe('ChartRenderer with a custom chart', () => {
  it('registers every echarts module and labels every dimension column', async () => {
    const { wrapper, reporter } = render(chart(barOption))
    await flushPromises()

    expect(registered).toHaveBeenCalled()
    expect(reporter).toHaveBeenCalledWith(
      expect.objectContaining({ moduleID: '201', dimensions: 'stage, paid' }),
    )

    const cchart = wrapper.findComponent({ name: 'CChart' })
    expect(cchart.props('replace')).toBe(true)

    const option = cchart.props('chart')
    expect(option.dataset[0].source).toEqual([
      { dimension_0: 'Closed won', dimension_1: 'Paid', count: 2 },
      { dimension_0: 'chart.undefined', dimension_1: 'Unpaid', count: 1 },
    ])
    expect(option.series).toEqual([
      { type: 'bar', encode: { x: 'dimension_0', y: 'count', seriesName: 'count' } },
    ])
  })

  it('names every column in words, for tooltips and the series it leaves unnamed', async () => {
    const c = chart(barOption)
    c.config.reports[0].metrics.push({ field: 'paid', aggregate: 'MAX' })
    const { wrapper } = render(c)
    await flushPromises()

    const option = wrapper.findComponent({ name: 'CChart' }).props('chart')
    expect(option.dataset[0].dimensions).toEqual([
      { name: 'dimension_0', displayName: 'stage' },
      { name: 'dimension_1', displayName: 'paid' },
      { name: 'count', displayName: 'chart.edit.custom.columns.count' },
      { name: 'max_paid', displayName: 'chart.edit.custom.columns.metric' },
    ])
  })

  it('draws in the dark theme while the shell is dark, and redraws when it toggles', async () => {
    const { wrapper, reporter } = render(chart(barOption))
    await flushPromises()

    const cchart = () => wrapper.findComponent({ name: 'CChart' })
    expect(cchart().props('chart')).toMatchObject({
      darkMode: false,
      backgroundColor: 'transparent',
    })

    dark.ref.value = true
    await flushPromises()

    expect(cchart().props('chart').darkMode).toBe(true)
    // The rows it already has are drawn again; nothing is asked of the server.
    expect(reporter).toHaveBeenCalledTimes(1)

    dark.ref.value = false
    await flushPromises()
  })

  it('shows a validator error in place of the chart', async () => {
    const { wrapper } = render(
      chart({ series: [{ type: 'bar', encode: { x: 'stage', y: 'count' } }] }),
    )
    await flushPromises()

    expect(wrapper.text()).toContain('"stage" is not a column')
    expect(wrapper.findComponent({ name: 'CChart' }).exists()).toBe(false)
  })

  it('shows what echarts threw while drawing in place of the chart, until a redraw', async () => {
    const c = chart(barOption)
    const { wrapper } = render(c)
    await flushPromises()

    wrapper
      .findComponent({ name: 'CChart' })
      .vm.$emit('error', new TypeError("Cannot read properties of undefined (reading 'regions')"))
    await flushPromises()

    expect(wrapper.text()).toContain(
      "chart.notification.drawFailed: Cannot read properties of undefined (reading 'regions')",
    )

    await wrapper.setProps({ chart: { ...c } })
    await flushPromises()
    expect(wrapper.text()).not.toContain('drawFailed')
  })

  it('redraws an edited option from the rows it already has', async () => {
    const c = chart(barOption)
    const { wrapper, reporter } = render(c)
    await flushPromises()

    await wrapper.setProps({
      chart: { ...c, config: { ...c.config, custom: { option: { ...barOption, title: {} } } } },
    })
    await flushPromises()
    expect(reporter).toHaveBeenCalledTimes(2)

    const same = wrapper.props('chart')
    same.config.custom.option = { ...barOption, legend: {} }
    await flushPromises()

    expect(reporter).toHaveBeenCalledTimes(2)
    expect(wrapper.findComponent({ name: 'CChart' }).props('chart').legend).toEqual({})
  })

  it('drills into the raw value of the row a click lands on', async () => {
    const { wrapper } = render(chart(barOption))
    await flushPromises()

    wrapper
      .findComponent({ name: 'CChart' })
      .vm.$emit('click', { name: 'ignored', data: { dimension_0: 'Closed won', count: 2 } })

    expect(wrapper.emitted('drill-down')[0][0]).toMatchObject({
      name: 'Closed won',
      trueName: 'won',
      dimension: 'stage',
    })
  })
})
