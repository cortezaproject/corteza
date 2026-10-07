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

      const r = report(['region', 'stage'].slice(0, Math.max(starter.dimensions, 1)))
      const option = starter.build(compose.customChartColumns(r))

      expect(compose.validateCustomChart({ reports: [r], custom: { option } })).toEqual([])

      const chart = new compose.CustomChart({ config: { reports: [r], custom: { option } } })
      const drawn = drawnSeries(chart.makeOptions({ rows: [rows] }))

      expect(drawn.length).toBeGreaterThan(0)
      for (const [, count] of drawn) expect(count).toBeGreaterThan(0)
    })
  }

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
