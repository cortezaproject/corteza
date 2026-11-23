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
  customChartColumnLabels,
  customChartStarterFamilies,
  isUntouchedReport,
  newCustomReport,
  starterMisfit,
  starterPreview,
  thumbnailOption,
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

// A calendar draws dates; every other starter draws the rows above.
const dateRows = [
  { dimension_0: '2026-01-02', count: 2, sum_amount: 10 },
  { dimension_0: '2026-01-05', count: 1, sum_amount: 4 },
]
const rowsFor = id => (id === 'calendar' ? dateRows : rows)

const drawStarter = id => {
  const starter = customChartStarters.find(s => s.id === id)
  const r = report(['region', 'stage'].slice(0, starter.dimensions))
  const option = starter.build(compose.customChartColumns(r))
  const chart = new compose.CustomChart({ config: { reports: [r], custom: { option } } })
  const ec = init(null, null, { renderer: 'svg', ssr: true, width: 400, height: 300 })
  ec.setOption(chart.makeOptions({ rows: [rowsFor(id)] }))
  return ec
}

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
      const drawn = drawnSeries(chart.makeOptions({ rows: [rowsFor(starter.id)] }))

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

  it('stacks and groups one named series per value of the second dimension', async () => {
    await registerAllEchartsModules()

    for (const id of ['stackedBar', 'groupedBar', 'stackedArea']) {
      const ec = drawStarter(id)
      const series = ec.getOption().series
      ec.dispose()
      expect(series.map(s => s.name)).toEqual(['Won', 'Lost'])
      expect(series.map(s => s.data)).toEqual([
        [
          ['EU', 10],
          ['US', 8],
        ],
        [
          ['EU', 4],
          ['US', 0],
        ],
      ])
    }
  })

  it('draws the horizontal bar largest at the top, and the funnel in row order', async () => {
    await registerAllEchartsModules()

    const values = (ec, dim) => {
      const data = ec.getModel().getSeriesByIndex(0).getData()
      const out = []
      for (let i = 0; i < data.count(); i++) out.push(data.get(dim, i))
      ec.dispose()
      return out
    }

    // Category index 0 is the bottom of a vertical category axis.
    expect(values(drawStarter('horizontalBar'), 'sum_amount')).toEqual([4, 8, 10])
    const funnel = drawStarter('funnel')
    const names = funnel.getOption().series[0]
    expect(values(funnel, 'sum_amount')).toEqual([10, 4, 8])
    expect(names.sort).toBe('none')
  })

  it('spans the calendar over the dates it draws', async () => {
    await registerAllEchartsModules()
    const ec = drawStarter('calendar')
    expect(ec.getOption().calendar[0].range).toEqual(['2026-01-02', '2026-01-05'])
    ec.dispose()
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

describe('the newer starters', () => {
  const drawPreview = async id => {
    await registerAllEchartsModules()
    const starter = customChartStarters.find(s => s.id === id)
    const { report, rows } = starterPreview(starter)
    const option = starter.build(compose.customChartColumns(report))
    const chart = new compose.CustomChart({ config: { reports: [report], custom: { option } } })
    return { option: chart.makeOptions({ rows: [rows] }), rows }
  }

  it('races the bars through a frame per value, each aligned to the axis names', async () => {
    const { option } = await drawPreview('barRace')
    expect(option.timeline.data).toEqual(['2022', '2023', '2024', '2025'])
    expect(option.yAxis.data).toEqual(['North', 'South', 'East', 'West', 'Central'])
    expect(option.options).toHaveLength(4)
    expect(option.options[0].title.text).toBe('2022')
    for (const frame of option.options) expect(frame.series[0].data).toHaveLength(5)

    // Running totals only ever grow.
    const [first, last] = [option.options[0], option.options[3]].map(f => f.series[0].data)
    last.forEach((v, i) => expect(v).toBeGreaterThanOrEqual(first[i]))

    expect(drawnSeries(option)).toEqual([['bar', 5]])
  })

  it('fills the liquid to the first value over the second', async () => {
    const { option } = await drawPreview('liquidFill')
    expect(option.series[0].data).toEqual([0.62])
  })

  it.each([
    ['stage', 16],
    ['violin', 72],
    ['barRange', 5],
    ['segmentedDoughnut', 1],
  ])('draws %s as an add-on series over every row', async (id, count) => {
    const { option } = await drawPreview(id)
    expect(drawnSeries(option)).toEqual([['custom', count]])
  })
})

describe('the template picker', () => {
  it('files every starter under a family the picker shows, with a reference page', () => {
    for (const s of customChartStarters) {
      expect(customChartStarterFamilies).toContain(s.family)
      expect(s.docs).toMatch(/^[a-zA-Z.-]+$/)
    }
    for (const f of customChartStarterFamilies) {
      expect(customChartStarters.some(s => s.family === f)).toBe(true)
    }
  })

  it('says why a starter does not fit the dimension count', () => {
    const t = (k, p) => `${k}:${p?.count ?? ''}`
    const find = id => customChartStarters.find(s => s.id === id)
    expect(starterMisfit(t, find('sankey'), 1)).toBe('chart.edit.custom.starter.needsDimensions:2')
    expect(starterMisfit(t, find('pie'), 2)).toBe('chart.edit.custom.starter.atMostDimensions:1')
    expect(starterMisfit(t, find('gauge'), 1)).toBe('chart.edit.custom.starter.noDimensions:')
    expect(starterMisfit(t, find('treemap'), 3)).toBe('')
    expect(starterMisfit(t, find('candlestick'), 1, false, 3)).toBe(
      'chart.edit.custom.starter.needsValues:4',
    )
    expect(starterMisfit(t, find('candlestick'), 1, true, 4)).toBe('')
    expect(starterMisfit(t, find('stage'), 2)).toBe('chart.edit.custom.starter.needsDimensions:3')
  })
})

describe('customChartColumnLabels', () => {
  const t = (k, p = {}) => `${k.split('.').pop()}(${Object.values(p).join(',')})`

  it('names every column by what it holds, in the order the rows carry them', () => {
    const report = {
      dimensions: [
        { field: 'region', modifier: '(no grouping / buckets)' },
        { field: 'createdAt', modifier: 'MONTH' },
      ],
      metrics: [
        { field: 'count' },
        { field: 'amount', aggregate: 'SUM' },
        { field: 'days', aggregate: 'AVG', alias: 'avgDays' },
      ],
    }
    const fields = [
      { name: 'region', label: 'Region' },
      { name: 'createdAt', label: 'Created' },
      { name: 'amount', label: 'Amount' },
    ]

    expect(customChartColumnLabels(t, report, fields)).toEqual([
      { column: 'dimension_0', label: 'Region' },
      { column: 'dimension_1', label: 'bucketed(Created,month())' },
      { column: 'count', label: 'count()' },
      { column: 'sum_amount', label: 'metric(sum(),Amount)' },
      { column: 'avgDays', label: 'metric(avg(),days)' },
    ])
  })

  it('names a metric by its field alone when asked for plain names', () => {
    const report = { metrics: [{ field: 'amount', aggregate: 'SUM' }] }
    const labels = customChartColumnLabels(t, report, [{ name: 'amount', label: 'Amount' }], {
      plain: true,
    })
    expect(labels.at(-1)).toEqual({ column: 'sum_amount', label: 'Amount' })
  })

  it('names the one row of a report without dimensions', () => {
    expect(customChartColumnLabels(t, { metrics: [{ field: 'count' }] })).toEqual([
      { column: 'dimension_0', label: 'everything()' },
      { column: 'count', label: 'count()' },
    ])
  })
})

describe('starter labels', () => {
  for (const starter of customChartStarters) {
    it(`${starter.id} names nothing after a column, only after its label`, async () => {
      await registerAllEchartsModules()

      const r = report(['region', 'stage'].slice(0, Math.max(starter.dimensions, 1)))
      const columns = compose.customChartColumns(r)
      const label = c => `Label of ${c}`
      const option = starter.build(columns, label)

      // An axis name or radar indicator is the label, never the column; a
      // shaper's own `name` names the column it reads.
      const names = []
      const walk = v => {
        if (Array.isArray(v)) return v.forEach(walk)
        if (!v || typeof v !== 'object' || '$report' in v) return
        if (typeof v.name === 'string') names.push(v.name)
        Object.values(v).forEach(walk)
      }
      walk(option)
      for (const n of names) expect(columns).not.toContain(n)

      const chart = new compose.CustomChart({ config: { reports: [r], custom: { option } } })
      const ec = init(null, null, { renderer: 'svg', ssr: true, width: 400, height: 300 })
      ec.setOption(
        chart.makeOptions({
          rows: [rowsFor(starter.id)],
          columnLabels: [Object.fromEntries(columns.map(c => [c, label(c)]))],
        }),
      )

      // A series drawn from the report dataset is named by its value column's label.
      const drawn = ec.getOption().series
      ec.getModel().eachSeries((s, i) => {
        if (drawn[i].data === undefined) expect(s.name).toMatch(/^Label of /)
      })
      ec.dispose()
    })
  }
})

describe("a new report's defaults", () => {
  it('touches only a report still as it was added', () => {
    expect(isUntouchedReport(newCustomReport())).toBe(true)
    expect(isUntouchedReport({ ...newCustomReport(), dimensions: [{ field: 'a' }] })).toBe(false)
    expect(isUntouchedReport({ metrics: [{ field: 'amount', aggregate: 'SUM' }] })).toBe(false)
  })
})

describe('template thumbnails', () => {
  for (const starter of customChartStarters) {
    it(`${starter.id} draws its made-up rows as a picture`, async () => {
      await registerAllEchartsModules()

      const { report, rows } = starterPreview(starter)
      const values = columnRoles(compose.customChartColumns(report)).values.length
      expect(starterMisfit(t => t, starter, (report.dimensions || []).length, false, values)).toBe(
        '',
      )

      const option = starter.build(compose.customChartColumns(report))
      expect(compose.validateCustomChart({ reports: [report], custom: { option } })).toEqual([])

      const chart = new compose.CustomChart({ config: { reports: [report], custom: { option } } })
      const picture = thumbnailOption(chart.makeOptions({ rows: [rows] }))
      expect(picture.legend).toEqual({ show: false })
      expect(picture.animation).toBe(false)
      for (const s of picture.series) expect(s.silent).toBe(true)

      const drawn = drawnSeries(picture)
      expect(drawn.length).toBeGreaterThan(0)
      for (const [, count] of drawn) expect(count).toBeGreaterThan(0)
    })
  }
})
