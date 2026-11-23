import { expect } from 'chai'
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'

import Chart from './chart'
import CustomChart, {
  buildCustomOption,
  customChartColumns,
  resolveShapers,
  withThemeText,
  withThemeSurfaces,
  validateCustomChart,
  withDataRanges,
  withNamedTooltips,
  withNumberFormat,
  withSeriesNames,
} from './custom'

/**
 * The fixture is shared with the server's validator
 * (server/compose/agentic): both sides must find the same columns and the same
 * set of {code, path} errors for every case.
 */
const FIXTURE_PATH = resolve(
  __dirname,
  '../../../../../../server/compose/agentic/testdata/custom_chart_cases.json',
)

interface Case {
  name: string
  reports: Array<any>
  option: unknown
  columns: Array<Array<string>>
  errors: Array<{ code: string; path: string }>
}

const { cases }: { cases: Array<Case> } = JSON.parse(readFileSync(FIXTURE_PATH, 'utf8'))

const asSet = (ee: Array<{ code: string; path: string }>) =>
  ee.map(({ code, path }) => `${code} @ ${path}`).sort()

describe('custom chart validation matches the shared fixture', () => {
  for (const c of cases) {
    it(c.name, () => {
      expect(c.reports.map(customChartColumns)).to.deep.equal(c.columns)

      const errors = validateCustomChart({ reports: c.reports, custom: { option: c.option } })
      expect(asSet(errors)).to.deep.equal(asSet(c.errors))
    })
  }

  it('names the available columns in an unknown_column message', () => {
    const [e] = validateCustomChart({
      reports: [{ dimensions: [{ field: 'a', conditions: {} }], metrics: [] }],
      custom: { option: { series: [{ type: 'bar', encode: { x: 'nope' } }] } },
    })
    expect(e.code).to.equal('unknown_column')
    expect(e.message).to.contain('dimension_0, count')
  })

  it('flags an option over 64 KiB', () => {
    const big = { series: [{ type: 'bar', name: 'x'.repeat(70 * 1024) }] }
    const errors = validateCustomChart({ reports: [], custom: { option: big } })
    expect(asSet(errors)).to.deep.equal(['option_too_large @ '])
  })
})

const rows = [
  { dimension_0: 'EU', dimension_1: 'Jan', count: '2', sum_amount: 10 },
  { dimension_0: 'EU', dimension_1: 'Feb', count: '3', sum_amount: 5 },
  { dimension_0: 'US', dimension_1: 'Jan', count: '1', sum_amount: 7 },
]

describe('custom chart shapers', () => {
  it('rows picks the named columns per row', () => {
    const out = resolveShapers(
      { data: { $report: 0, as: 'rows', columns: ['dimension_1', 'sum_amount'] } },
      [rows],
    )
    expect(out.data).to.deep.equal([
      ['Jan', 10],
      ['Feb', 5],
      ['Jan', 7],
    ])
  })

  it('nodes lists each value once, first seen first', () => {
    const out = resolveShapers(
      { data: { $report: 0, as: 'nodes', columns: ['dimension_0', 'dimension_1'] } },
      [rows],
    )
    expect(out.data).to.deep.equal([
      { name: 'EU' },
      { name: 'Jan' },
      { name: 'Feb' },
      { name: 'US' },
    ])
  })

  it('links reads source, target and a numeric value', () => {
    const out = resolveShapers(
      {
        links: {
          $report: 0,
          as: 'links',
          source: 'dimension_0',
          target: 'dimension_1',
          value: 'count',
        },
      },
      [rows],
    )
    expect(out.links).to.deep.equal([
      { source: 'EU', target: 'Jan', value: 2 },
      { source: 'EU', target: 'Feb', value: 3 },
      { source: 'US', target: 'Jan', value: 1 },
    ])
  })

  it('links drops a link from a node to itself', () => {
    const out = resolveShapers(
      {
        links: {
          $report: 0,
          as: 'links',
          source: 'dimension_0',
          target: 'dimension_1',
          value: 'count',
        },
      },
      [
        [
          { dimension_0: 'Empty', dimension_1: 'Empty', count: 1 },
          { dimension_0: 'Ann', dimension_1: 'High', count: 2 },
        ],
      ],
    )
    expect(out.links).to.deep.equal([{ source: 'Ann', target: 'High', value: 2 }])
  })

  it('tree nests by level and sums the leaves', () => {
    const out = resolveShapers(
      {
        data: { $report: 0, as: 'tree', levels: ['dimension_0', 'dimension_1'], value: 'count' },
      },
      [[...rows, { dimension_0: 'EU', dimension_1: 'Jan', count: '4' }]],
    )
    expect(out.data).to.deep.equal([
      {
        name: 'EU',
        children: [
          { name: 'Jan', value: 6 },
          { name: 'Feb', value: 3 },
        ],
      },
      { name: 'US', children: [{ name: 'Jan', value: 1 }] },
    ])
  })

  // Example: leave stacked by type drew September's 3 days on top of October's
  // 12 — echarts stacks by row position, and one filtered dataset per series
  // gives each series different rows.
  it('pivot gives every split value a column on every index row', () => {
    const leave = [
      { dimension_0: '2026-09-01', dimension_1: 'Unpaid', sum_days: 3 },
      { dimension_0: '2026-10-01', dimension_1: 'Annual', sum_days: 5 },
      { dimension_0: '2026-10-01', dimension_1: 'Sick', sum_days: '2' },
      { dimension_0: '2026-11-01', dimension_1: 'Annual', sum_days: 5 },
    ]
    const out = resolveShapers(
      {
        source: {
          $report: 0,
          as: 'pivot',
          index: 'dimension_0',
          split: 'dimension_1',
          value: 'sum_days',
        },
      },
      [leave],
    )
    expect(out.source).to.deep.equal([
      { dimension_0: '2026-09-01', Unpaid: 3, Annual: 0, Sick: 0 },
      { dimension_0: '2026-10-01', Unpaid: 0, Annual: 5, Sick: 2 },
      { dimension_0: '2026-11-01', Unpaid: 0, Annual: 5, Sick: 0 },
    ])
  })

  it('series gives every split value a named series over every index value', () => {
    const leave = [
      { dimension_0: 'Sep', dimension_1: 'Unpaid', sum_days: 3 },
      { dimension_0: 'Oct', dimension_1: 'Annual', sum_days: 5 },
      { dimension_0: 'Oct', dimension_1: 'Annual', sum_days: '2' },
    ]
    const template = { type: 'bar', stack: 'days', label: { show: true } }
    const shaper = {
      $report: 0,
      as: 'series',
      index: 'dimension_0',
      split: 'dimension_1',
      value: 'sum_days',
      template,
    }
    const out = resolveShapers({ series: shaper }, [leave])
    expect(out.series).to.deep.equal([
      {
        ...template,
        name: 'Unpaid',
        data: [
          ['Sep', 3],
          ['Oct', 0],
        ],
      },
      {
        ...template,
        name: 'Annual',
        data: [
          ['Sep', 0],
          ['Oct', 7],
        ],
      },
    ])
    expect(out.series[0].label).to.not.equal(out.series[1].label)
  })

  it('series inside a list adds its series to the list beside the others', () => {
    const out = resolveShapers(
      {
        series: [
          { type: 'line', name: 'Total' },
          { $report: 0, as: 'series', index: 'dimension_0', split: 'dimension_1', value: 'count' },
        ],
      },
      [rows],
    )
    expect(out.series.map((s: any) => s.name)).to.deep.equal(['Total', 'Jan', 'Feb'])
  })

  it('items names a value, or a list of values, per row', () => {
    const one = resolveShapers({ $report: 0, as: 'items', name: 'dimension_0', value: 'count' }, [
      rows,
    ])
    expect(one).to.deep.equal(rows.map(r => ({ name: r.dimension_0, value: Number(r.count) })))

    const many = resolveShapers(
      { $report: 0, as: 'items', name: 'dimension_1', value: ['count', 'sum_amount'] },
      [rows],
    )
    expect(many[0]).to.deep.equal({
      name: rows[0].dimension_1,
      value: [Number(rows[0].count), rows[0].sum_amount],
    })
  })

  it('boxplot gives min, quartiles and max per group, first seen first', () => {
    const salaries = [
      { dimension_1: 'Sales', salary: 10 },
      { dimension_1: 'Ops', salary: 7 },
      { dimension_1: 'Sales', salary: '40' },
      { dimension_1: 'Sales', salary: 20 },
      { dimension_1: 'Sales', salary: 30 },
      { dimension_1: 'Sales', salary: 'n/a' },
    ]
    const out = resolveShapers(
      { $report: 0, as: 'boxplot', group: 'dimension_1', value: 'salary' },
      [salaries],
    )
    expect(out).to.deep.equal([
      ['Sales', 10, 17.5, 25, 32.5, 40],
      ['Ops', 7, 7, 7, 7, 7],
    ])
  })

  const race = [
    { dimension_0: '2025', dimension_1: 'North', sum_amount: 5 },
    { dimension_0: '2025', dimension_1: 'South', sum_amount: '3' },
    { dimension_0: '2026', dimension_1: 'East', sum_amount: 4 },
    { dimension_0: '2026', dimension_1: 'North', sum_amount: 1 },
    { dimension_0: '2026', dimension_1: 'North', sum_amount: 2 },
  ]

  it('values lists a column’s distinct values, first seen first', () => {
    const out = resolveShapers({ $report: 0, as: 'values', column: 'dimension_1' }, [race])
    expect(out).to.deep.equal(['North', 'South', 'East'])
  })

  it('frames gives a titled frame per index value, aligned to the split’s values', () => {
    const shaper = { $report: 0, as: 'frames', index: 'dimension_0', split: 'dimension_1' }
    const out = resolveShapers({ ...shaper, value: 'sum_amount' }, [race])
    expect(out).to.deep.equal([
      { title: { text: '2025' }, series: [{ data: [5, 3, 0] }] },
      { title: { text: '2026' }, series: [{ data: [3, 0, 4] }] },
    ])

    const running = resolveShapers({ ...shaper, value: 'sum_amount', cumulative: true }, [race])
    expect(running.map((f: any) => f.series[0].data)).to.deep.equal([
      [5, 3, 0],
      [8, 3, 4],
    ])
  })

  it('fraction divides each value by a number or by a column', () => {
    const levels = [
      { avg: 4, max: 8 },
      { avg: '1', max: 0 },
      { avg: 'n/a', max: 2 },
    ]
    const byNumber = resolveShapers({ $report: 0, as: 'fraction', value: 'avg', max: 5 }, [levels])
    expect(byNumber).to.deep.equal([0.8, 0.2, 0])

    const byColumn = resolveShapers({ $report: 0, as: 'fraction', value: 'avg', max: 'max' }, [
      levels,
    ])
    expect(byColumn).to.deep.equal([0.5, 0, 0])
  })

  it('reads the report a shaper names and leaves the option untouched', () => {
    const option = { series: [{ data: { $report: 1, as: 'rows', columns: ['count'] } }] }
    const out = resolveShapers(option, [rows, [{ count: 9 }]])
    expect(out.series[0].data).to.deep.equal([[9]])
    expect(option.series[0].data).to.have.property('$report', 1)
  })

  it('a shaper naming no report becomes an empty list', () => {
    const out = resolveShapers({ data: { $report: 5, as: 'rows', columns: ['count'] } }, [rows])
    expect(out.data).to.deep.equal([])
  })
})

describe('buildCustomOption', () => {
  it('puts the reports first in dataset and the option’s own datasets after', () => {
    const own = { transform: { type: 'sort' }, fromDatasetIndex: 0 }
    const out = buildCustomOption({ dataset: own, series: [] }, [rows, []])
    expect(out.dataset).to.deep.equal([{ source: rows }, { source: [] }, own])
  })

  it('keeps an array of own datasets in order after the reports', () => {
    const own = [{ source: [[1]] }, { source: [[2]] }]
    const out = buildCustomOption({ dataset: own, series: [] }, [rows])
    expect(out.dataset).to.deep.equal([{ source: rows }, ...own])
  })

  it('gives a report column its label as displayName, and leaves the rest bare', () => {
    const out = buildCustomOption(
      {},
      [[], []],
      {},
      [['dimension_0', 'count'], ['count']],
      [{ dimension_0: 'Region', count: '' }],
    )
    expect(out.dataset[0].dimensions).to.deep.equal([
      { name: 'dimension_0', displayName: 'Region' },
      'count',
    ])
    expect(out.dataset[1].dimensions).to.deep.equal(['count'])
  })

  it('lays the defaults under the option: the option wins every key it sets', () => {
    const defaults = {
      color: ['#111', '#222', '#333'],
      textStyle: { fontFamily: 'Inter', fontSize: 13, color: '#000' },
      animation: true,
    }
    const out = buildCustomOption(
      { color: ['#f00'], textStyle: { color: '#fff' }, series: [{ type: 'bar' }] },
      [rows],
      defaults,
    )
    expect(out.color).to.deep.equal(['#f00'])
    expect(out.textStyle).to.deep.equal({ fontFamily: 'Inter', fontSize: 13, color: '#fff' })
    expect(out.animation).to.equal(true)
    expect(defaults.color).to.have.length(3)
  })
})

describe('CustomChart', () => {
  const config = {
    reports: [
      {
        moduleID: '1',
        filter: '',
        dimensions: [
          { field: 'region', modifier: '(no grouping / buckets)' },
          { field: 'createdAt', modifier: 'MONTH' },
        ],
        metrics: [{ field: 'count' }, { field: 'amount', aggregate: 'SUM', alias: 'total' }],
      },
    ],
    custom: {
      option: {
        series: [
          { type: 'bar', encode: { x: 'dimension_0', y: 'total' } },
          { type: 'line', encode: { x: 'dimension_0', y: 'count' } },
        ],
      },
    },
  }

  it('sends every dimension and every aliased metric to the reporter', () => {
    const c = new CustomChart({ config } as any)
    expect(c.formatReporterParams(c.config.reports![0])).to.deep.equal({
      moduleID: '1',
      filter: '',
      metrics: 'SUM(amount) AS total',
      dimensions: "region, DATE_FORMAT(createdAt, '%Y-%m-01')",
    })
  })

  it('sends no dimension for a report without one', () => {
    const c = new CustomChart({
      config: { reports: [{ moduleID: '1', dimensions: [], metrics: [{ field: 'count' }] }] },
    } as any)
    expect(c.formatReporterParams(c.config.reports![0]).dimensions).to.equal('')
  })

  it('returns each report’s raw rows, unprocessed', async () => {
    const c = new CustomChart({ config } as any)
    const sent: Array<any> = []
    const out = await c.fetchReports({
      reporter: (p: any) => {
        sent.push(p)
        return Promise.resolve(rows)
      },
    })
    expect(out).to.deep.equal([rows])
    expect(sent).to.have.length(1)
  })

  it('never runs a metric fx', async () => {
    const c = new CustomChart({
      config: {
        ...config,
        reports: [{ ...config.reports[0], metrics: [{ field: 'count', fx: 'throw new Error()' }] }],
      },
    } as any)
    const [out] = await c.fetchReports({ reporter: () => Promise.resolve([{ count: 1 }]) })
    expect(out).to.deep.equal([{ count: 1 }])
  })

  it('survives being made from a plain Chart, losing the default dimension', () => {
    const plain = new Chart({
      config: { ...config, reports: [{ ...config.reports[0], dimensions: [] }] },
    } as any)
    expect(plain.config.reports![0].dimensions).to.have.length(1)

    const c = new CustomChart(plain)
    expect(c.config.reports![0].dimensions).to.deep.equal([])
    expect(c.config.custom).to.deep.equal(config.custom)
  })

  it('replaces arrays in the option when merged again, never merging them by index', () => {
    const c = new CustomChart({ config } as any)
    c.merge({
      config: {
        ...c.config,
        custom: { option: { series: [{ type: 'pie', encode: { value: 'count' } }] } },
      },
    })
    expect(c.config.custom).to.deep.equal({
      option: { series: [{ type: 'pie', encode: { value: 'count' } }] },
    })

    const copy = new CustomChart(c)
    expect(copy.config.custom).to.deep.equal(c.config.custom)
    expect(copy.config.custom).to.not.equal(c.config.custom)
  })

  it('validates with the shared rules', () => {
    const c = new CustomChart({
      config: { ...config, custom: { option: { series: [{ encode: { x: 'region' } }] } } },
    } as any)
    expect(() => c.isValid()).to.throw('"region" is not a column of report 0')
    expect(() => new CustomChart({ config } as any).isValid()).to.not.throw()
  })

  it('builds the option over its theme defaults', () => {
    const c = new CustomChart({ config: { ...config, colorScheme: '' } } as any)
    const out = c.makeOptions({ rows: [rows], themeVariables: { black: '#123' } })
    expect(out.dataset).to.deep.equal([
      { dimensions: ['dimension_0', 'dimension_1', 'count', 'total'], source: rows },
    ])
    expect(out.textStyle.color).to.equal('#123')
    expect(out.color).to.be.an('array').that.is.not.empty
    expect(out.series).to.deep.equal([
      { type: 'bar', encode: { x: 'dimension_0', y: 'total', seriesName: 'total' } },
      { type: 'line', encode: { x: 'dimension_0', y: 'count', seriesName: 'count' } },
    ])
    expect(config.custom.option.series[0].encode).to.not.have.property('seriesName')
  })

  it('labels the report columns it is given', () => {
    const c = new CustomChart({ config } as any)
    const out = c.makeOptions({ rows: [rows], columnLabels: [{ total: 'Total of Amount' }] })
    expect(out.dataset[0].dimensions).to.deep.include({
      name: 'total',
      displayName: 'Total of Amount',
    })
  })

  it('draws dark over a transparent ground and frames cells in the theme surface colour', () => {
    const option = {
      calendar: { range: '2026' },
      series: [
        { type: 'heatmap', coordinateSystem: 'calendar' },
        { type: 'pie', itemStyle: { borderColor: '#f00' } },
        { type: 'bar' },
      ],
    }
    const c = new CustomChart({ config: { reports: [{}], custom: { option } } })
    const themeVariables = { white: '#18181b', light: '#3f3f46' }

    const dark = c.makeOptions({ rows: [[]], themeVariables, darkMode: true })
    expect(dark).to.include({ darkMode: true, backgroundColor: 'transparent' })
    expect(dark.series[0].itemStyle.borderColor).to.equal('#18181b')
    expect(dark.series[1].itemStyle.borderColor).to.equal('#f00')
    expect(dark.series[2].itemStyle).to.equal(undefined)
    expect(dark.calendar.itemStyle).to.deep.equal({ color: '#18181b', borderColor: '#3f3f46' })
    expect(dark.calendar.splitLine.lineStyle.color).to.equal('#3f3f46')

    const light = c.makeOptions({
      rows: [[]],
      themeVariables: { white: '#ffffff', light: '#e5e7eb' },
    })
    expect(light.darkMode).to.equal(false)
    expect(light.series[0].itemStyle.borderColor).to.equal('#ffffff')
    expect(light.calendar.itemStyle).to.deep.equal({ color: '#ffffff', borderColor: '#e5e7eb' })
  })
})

describe('withSeriesNames', () => {
  it('names an unnamed series after its value column', () => {
    const out = withSeriesNames(
      {
        xAxis: { type: 'value' },
        yAxis: { type: 'category' },
        series: [
          { type: 'bar', encode: { y: 'dimension_0', x: 'total' } },
          { type: 'bar', datasetId: 'sorted', encode: { y: 'dimension_0', x: 'count' } },
        ],
      },
      1,
    )
    expect(out.series.map((s: any) => s.encode.seriesName)).to.deep.equal(['total', 'count'])

    const pie = withSeriesNames(
      { series: { type: 'pie', encode: { itemName: 'a', value: 'b' } } },
      1,
    )
    expect(pie.series.encode.seriesName).to.equal('b')
  })

  it('leaves a named series, its own data, its own datasets and a set seriesName alone', () => {
    const series = [
      { type: 'bar', name: 'Revenue', encode: { x: 'dimension_0', y: 'total' } },
      { type: 'bar', data: [1], encode: { x: 0, y: 1 } },
      { type: 'bar', datasetIndex: 1, encode: { x: 'dimension_0', y: 'total' } },
      { type: 'bar', encode: { x: 'dimension_0', y: 'total', seriesName: 'count' } },
      { type: 'heatmap' },
    ]
    const out = withSeriesNames({ series: JSON.parse(JSON.stringify(series)) }, 1)
    expect(out.series).to.deep.equal(series)
  })
})

describe('withNamedTooltips', () => {
  const dataset = [
    {
      dimensions: [
        { name: 'dimension_0', displayName: 'Name' },
        'age',
        { name: 'salary', displayName: 'Total of Salary' },
      ],
    },
  ]
  const series = () => ({
    type: 'scatter',
    name: 'Employees',
    encode: { tooltip: ['dimension_0', 'age', 'salary'] },
  })

  it('lists each hover column with its name', () => {
    const out = withNamedTooltips({ dataset, tooltip: {}, series: [series()] })
    const html = out.series[0].tooltip.formatter({
      seriesName: 'Employees',
      marker: '',
      value: { dimension_0: 'Eva <b>', age: 49, salary: 136048 },
    })
    expect(html).to.contain('Employees')
    expect(html).to.contain('>Name</span>').and.to.contain('Eva &lt;b&gt;')
    expect(html).to.contain('>age</span>').and.to.contain('>49</span>')
    expect(html).to.contain('>Total of Salary</span>').and.to.contain('136,048')
  })

  it('prefers the hover names given for the report the series reads', () => {
    const out = withNamedTooltips({ dataset, series: [series()] }, [{ salary: 'Salary' }])
    const html = out.series[0].tooltip.formatter({
      value: { dimension_0: 'Eva', age: 49, salary: 1 },
    })
    expect(html).to.contain('>Salary</span>').and.not.to.contain('Total of')
    expect(html).to.contain('>Name</span>')
  })

  it('leaves a hover text the option wrote, and a series listing one column', () => {
    const own = () => 'mine'
    expect(
      withNamedTooltips({ dataset, tooltip: { formatter: own }, series: [series()] }).series[0]
        .tooltip,
    ).to.equal(undefined)
    const s = { ...series(), tooltip: { formatter: own } }
    expect(withNamedTooltips({ dataset, series: [s] }).series[0].tooltip.formatter).to.equal(own)
    const one = { type: 'bar', encode: { tooltip: ['age'] } }
    expect(withNamedTooltips({ dataset, series: [one] }).series[0].tooltip).to.equal(undefined)
  })
})

describe('withNumberFormat', () => {
  it('groups the numbers echarts would print raw, with at most two decimals', () => {
    const out = withNumberFormat({
      tooltip: {},
      visualMap: { min: 0, max: 10 },
      series: [
        { type: 'bar', label: { show: true }, markPoint: { data: [{ type: 'max' }] } },
        { type: 'gauge' },
      ],
    })
    const [bar, gauge] = out.series

    expect(out.tooltip.valueFormatter(1234567.891)).to.equal('1,234,567.89')
    expect(out.visualMap.formatter(1500)).to.equal('1,500')
    expect(out.visualMap.formatter(1500, 2500.5)).to.equal('1,500 – 2,500.5')
    expect(bar.label.formatter({ value: 98765.4321 })).to.equal('98,765.43')
    expect(bar.markPoint.label.formatter({ value: 808396.65 })).to.equal('808,396.65')
    expect(gauge.detail.formatter(3.816527777)).to.equal('3.82')
  })

  it('labels heatmap cells compactly', () => {
    const out = withNumberFormat({ series: [{ type: 'heatmap', label: { show: true } }] })
    const params = { value: ['North', 'Online', 186349.53], encode: { value: [2] } }
    expect(out.series[0].label.formatter(params)).to.equal('186.3K')
  })

  it('labels a dataset row with the column on the value axis', () => {
    const horizontal = withNumberFormat({
      xAxis: { type: 'value' },
      yAxis: { type: 'category' },
      series: [{ type: 'bar', label: { show: true } }],
    })
    const params = {
      value: { dimension_0: 'Laptop', count: 3, amount: 586627.9 },
      encode: { y: [0], x: [2] },
      dimensionNames: ['dimension_0', 'count', 'amount'],
    }
    expect(horizontal.series[0].label.formatter(params)).to.equal('586,627.9')
  })

  it('leaves every formatter the option set, and a name-labelled series alone', () => {
    const own = () => 'own'
    const out = withNumberFormat({
      tooltip: { formatter: '{b}' },
      visualMap: { formatter: own },
      series: [
        { type: 'bar', label: { show: true, formatter: '{c}' } },
        { type: 'pie', label: { show: true } },
        { type: 'gauge', detail: { formatter: '{value} %' } },
      ],
    })
    expect(out.tooltip.valueFormatter).to.equal(undefined)
    expect(out.visualMap.formatter).to.equal(own)
    expect(out.series[0].label.formatter).to.equal('{c}')
    expect(out.series[1].label.formatter).to.equal(undefined)
    expect(out.series[2].detail.formatter).to.equal('{value} %')
  })
})

describe('withDataRanges', () => {
  it('ranges a visual map over the column it colours, in array or dataset data', () => {
    const heat = withDataRanges({
      visualMap: {},
      series: [
        {
          type: 'heatmap',
          data: [
            ['a', 'x', 3],
            ['b', 'x', 35],
          ],
        },
      ],
    })
    expect(heat.visualMap).to.include({ min: 3, max: 35 })

    const bubbles = withDataRanges({
      dataset: [
        {
          source: [
            { count: 1, revenue: 500 },
            { count: 2, revenue: 2500 },
          ],
        },
      ],
      visualMap: { dimension: 'revenue' },
      series: [{ type: 'scatter', encode: { x: 'count', y: 'revenue' } }],
    })
    expect(bubbles.visualMap).to.include({ min: 500, max: 2500 })
  })

  it('leaves a range the option set, and a piecewise map with its own pieces', () => {
    const out = withDataRanges({
      visualMap: [{ min: 0, max: 100 }, { pieces: [{ lt: 5 }] }],
      series: [{ type: 'heatmap', data: [['a', 'x', 300]] }],
    })
    expect(out.visualMap[0]).to.include({ min: 0, max: 100 })
    expect(out.visualMap[1]).not.to.have.property('max')
  })

  it('spans a calendar without a range from its first to its last date', () => {
    const out = withDataRanges({
      calendar: [{}, { range: '2025' }],
      series: [
        {
          type: 'heatmap',
          coordinateSystem: 'calendar',
          data: [
            ['2026-03-04', 1],
            ['2026-01-02T00:00:00Z', 2],
            ['(empty)', 3],
          ],
        },
        {
          type: 'heatmap',
          coordinateSystem: 'calendar',
          calendarIndex: 1,
          data: [['2026-09-09', 1]],
        },
      ],
    })
    expect(out.calendar[0].range).to.deep.equal(['2026-01-02', '2026-03-04'])
    expect(out.calendar[1].range).to.equal('2025')
  })

  it("rounds a gauge's max up from its value, unless the option set one", () => {
    expect(
      withDataRanges({ series: [{ type: 'gauge', data: [[8031500]] }] }).series[0].max,
    ).to.equal(10000000)
    expect(withDataRanges({ series: [{ type: 'gauge', data: [[180]] }] }).series[0].max).to.equal(
      200,
    )
    expect(
      withDataRanges({ series: [{ type: 'gauge', max: 4000000, data: [[180]] }] }).series[0].max,
    ).to.equal(4000000)
  })
})

describe('withThemeText', () => {
  it('colours the text a custom series writes itself, where the option sets none', () => {
    const option = {
      series: [
        { type: 'custom', renderItem: 'barRange' },
        { type: 'custom', renderItem: 'stage', itemPayload: { axisLabel: { color: 'red' } } },
        { type: 'custom', renderItem: 'segmentedDoughnut', itemPayload: { label: { show: true } } },
        { type: 'custom', renderItem: 'violin' },
        { type: 'bar' },
      ],
    }
    const out = withThemeText(option, '#eee')
    expect(out.series.map((s: any) => s.itemPayload)).to.deep.equal([
      { label: { color: '#eee' } },
      { axisLabel: { color: 'red' } },
      { label: { show: true, color: '#eee' } },
      undefined,
      undefined,
    ])
  })
})

describe('withNumberFormat on a segmented ring', () => {
  it('prints the value it shows formatted, keeping the rest of the template', () => {
    const option = withNumberFormat({
      series: [
        {
          type: 'custom',
          renderItem: 'segmentedDoughnut',
          itemPayload: { label: { show: true, formatter: '{c} of {b}' } },
          data: [[3.816527777777778]],
        },
      ],
    })
    expect(option.series[0].itemPayload.label.formatter).to.equal('3.82 of {b}')
  })
})

describe('withThemeSurfaces on a liquid fill', () => {
  it('fills the empty glass with the border colour unless the option sets one', () => {
    const option = withThemeSurfaces(
      {
        series: [
          { type: 'custom', renderItem: 'liquidFill' },
          {
            type: 'custom',
            renderItem: 'liquidFill',
            itemPayload: { backgroundStyle: { color: 'red' } },
          },
        ],
      },
      '#111',
      '#333',
    )
    expect(option.series.map((s: any) => s.itemPayload.backgroundStyle.color)).to.deep.equal([
      '#333',
      'red',
    ])
  })
})
