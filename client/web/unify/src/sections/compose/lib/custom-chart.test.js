import { describe, it, expect, vi } from 'vitest'
import { compose } from '@planetcrust/human-js'
import { registerAllEchartsModules } from '@planetcrust/human-vue'
import { init, setPlatformAPI, use } from 'echarts/core'
import { SVGRenderer } from 'echarts/renderers'
import { chartConstructor, isCustomChart } from './charts'
import {
  columnRoles,
  customChartErrorText,
  customChartIssues,
  customChartStarters,
  newCustomConfig,
  orderRowsBySelectOptions,
  parseCustomOption,
} from './custom-chart'

use([SVGRenderer])
// jsdom has no canvas to measure text with.
setPlatformAPI({ measureText: (text = '') => ({ width: text.length * 7 }) })

const report = dimensions => ({
  moduleID: '1',
  dimensions: dimensions.map(field => ({ field, modifier: '(no grouping / buckets)' })),
  metrics: [{ field: 'count' }, { field: 'amount', aggregate: 'SUM' }],
})

const rows = [
  { dimension_0: 'EU', dimension_1: 'Won', count: 2, sum_amount: 10 },
  { dimension_0: 'EU', dimension_1: 'Lost', count: 1, sum_amount: 4 },
  { dimension_0: 'US', dimension_1: 'Won', count: 3, sum_amount: 8 },
]

// How many data items each series of the drawn option holds.
function drawnSeries(option) {
  const chart = init(null, null, { renderer: 'svg', ssr: true, width: 400, height: 300 })
  chart.setOption(option)
  const out = []
  chart.getModel().eachSeries(s => out.push([s.subType, s.getData().count()]))
  chart.dispose()
  return out
}

describe('chartConstructor', () => {
  it('makes a custom chart of any config holding a custom object, before metric types', () => {
    const config = { reports: [{ metrics: [{ type: 'funnel' }] }], custom: { option: {} } }
    expect(isCustomChart({ config })).toBe(true)
    expect(chartConstructor({ config })).toBeInstanceOf(compose.CustomChart)
  })

  it('leaves a typed chart typed', () => {
    const config = { reports: [{ metrics: [{ type: 'funnel' }] }] }
    expect(isCustomChart({ config })).toBe(false)
    expect(chartConstructor({ config })).toBeInstanceOf(compose.FunnelChart)
    expect(isCustomChart({ config: { custom: [] } })).toBe(false)
  })
})

describe('custom chart starters', () => {
  it('reads value columns off the aliases, or count without one', () => {
    expect(columnRoles(['dimension_0', 'count', 'sum_amount'])).toEqual({
      dimensions: ['dimension_0'],
      values: ['sum_amount'],
    })
    expect(columnRoles(['dimension_0', 'count']).values).toEqual(['count'])
  })

  for (const starter of customChartStarters) {
    it(`${starter.id} validates against report 0 and draws its rows`, async () => {
      await registerAllEchartsModules()

      const r = report(['region', 'stage'].slice(0, starter.dimensions))
      const option = starter.build(compose.customChartColumns(r))

      expect(compose.validateCustomChart({ reports: [r], custom: { option } })).toEqual([])

      const chart = new compose.CustomChart({ config: { reports: [r], custom: { option } } })
      const drawn = drawnSeries(chart.makeOptions({ rows: [rows] }))

      expect(drawn.length).toBeGreaterThan(0)
      for (const [, count] of drawn) expect(count).toBeGreaterThan(0)
    })
  }

  // echarts takes a heatmap's value from its third column and a gauge's from its
  // first, so a starter binding them through encode draws the wrong column.
  it.each([
    ['heatmap', 2],
    ['gauge', 0],
  ])('%s reads the value column where echarts looks for it', async (id, position) => {
    await registerAllEchartsModules()

    const starter = customChartStarters.find(s => s.id === id)
    const r = report(['region', 'stage'].slice(0, starter.dimensions))
    const option = starter.build(compose.customChartColumns(r))
    const chart = new compose.CustomChart({ config: { reports: [r], custom: { option } } })

    const ec = init(null, null, { renderer: 'svg', ssr: true, width: 400, height: 300 })
    ec.setOption(chart.makeOptions({ rows: [rows] }))
    const data = ec.getModel().getSeriesByIndex(0).getData()
    const read = []
    for (let i = 0; i < data.count(); i++) read.push(data.get(data.dimensions[position], i))
    ec.dispose()

    expect(read).toEqual(rows.map(r => r.sum_amount))
  })

  // echarts' default range is 0 to 100; a starter leaves it out so the chart
  // takes the range of the values it draws.
  it('ranges the heatmap legend and the gauge over the data', async () => {
    await registerAllEchartsModules()

    const draw = (id, dims) => {
      const option = customChartStarters
        .find(s => s.id === id)
        .build(compose.customChartColumns(report(dims)))
      const chart = new compose.CustomChart({
        config: { reports: [report(dims)], custom: { option } },
      })
      return chart.makeOptions({ rows: [rows] })
    }

    expect(draw('heatmap', ['region', 'stage']).visualMap).toMatchObject({ min: 4, max: 10 })
    expect(draw('gauge', []).series[0].max).toBe(10)
  })

  it('a new custom chart starts valid but for its module', () => {
    const config = newCustomConfig()
    expect(compose.validateCustomChart(config)).toEqual([])
    expect(config.reports[0]).toMatchObject({ dimensions: [], metrics: [{ field: 'count' }] })
    expect(isCustomChart({ config })).toBe(true)
  })
})

describe('custom chart errors and parsing', () => {
  it('translates a code with its params, falling back to the validator message', () => {
    const t = vi.fn((key, params) =>
      key === 'chart.edit.custom.error.unknown_column'
        ? `bad ${params.column} at ${params.path}`
        : key,
    )
    expect(
      customChartErrorText(t, {
        code: 'unknown_column',
        path: 'series.0.encode.x',
        message: 'm',
        params: { column: 'x' },
      }),
    ).toBe('bad x at series.0.encode.x')
    expect(customChartErrorText(t, { code: 'other', path: '', message: 'raw' })).toBe('raw')
  })

  it('parses JSON and reports what the parser said', () => {
    expect(parseCustomOption('{"series":[]}')).toEqual({ option: { series: [] } })
    expect(parseCustomOption('{series').error).toBeTruthy()
  })
})

describe('customChartIssues', () => {
  it('names incomplete reports and holds the option checks while the text does not parse', () => {
    const config = {
      reports: [{ moduleID: '', dimensions: [{}], metrics: [{}, { field: 'amount' }] }],
      custom: { option: { series: [{ encode: { x: 'nope' } }] } },
    }

    expect(customChartIssues(config, 'Unexpected token').map(i => i.code)).toEqual([
      'missing_module',
      'missing_dimension_field',
      'missing_metric_field',
      'missing_metric_aggregate',
      'invalid_json',
    ])

    expect(customChartIssues(config).map(i => i.code)).toContain('unknown_column')
  })

  it('finds nothing in a complete chart', () => {
    const config = newCustomConfig()
    config.reports[0].moduleID = '1'
    expect(customChartIssues(config)).toEqual([])
  })
})

describe('orderRowsBySelectOptions', () => {
  const stage = {
    name: 'stage',
    kind: 'Select',
    options: { options: [{ value: 'visit' }, { value: 'signup' }, { value: 'won' }] },
  }
  const region = { name: 'region', kind: 'String' }

  it('puts a Select dimension in option order, values it does not offer last', () => {
    const rows = ['gone', 'won', 'signup', 'visit'].map(v => ({ dimension_0: v }))
    const out = orderRowsBySelectOptions(rows, [{ field: 'stage' }], [stage])
    expect(out.map(r => r.dimension_0)).toEqual(['visit', 'signup', 'won', 'gone'])
  })

  it('keeps another dimension grouped in the order it came in', () => {
    const rows = [
      { dimension_0: 'east', dimension_1: 'won' },
      { dimension_0: 'east', dimension_1: 'visit' },
      { dimension_0: 'north', dimension_1: 'signup' },
      { dimension_0: 'north', dimension_1: 'visit' },
    ]
    const out = orderRowsBySelectOptions(
      rows,
      [{ field: 'region' }, { field: 'stage' }],
      [region, stage],
    )
    expect(out.map(r => `${r.dimension_0} ${r.dimension_1}`)).toEqual([
      'east visit',
      'east won',
      'north visit',
      'north signup',
    ])
  })

  it('returns rows without a Select dimension as they are', () => {
    const rows = [{ dimension_0: 'b' }, { dimension_0: 'a' }]
    expect(orderRowsBySelectOptions(rows, [{ field: 'region' }], [region])).toBe(rows)
  })
})
