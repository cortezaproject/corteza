import { describe, expect, it } from 'vitest'
import { viewDataKey } from './recordLookup'
import {
  categoryForm,
  formOf,
  formatValue,
  groupChip,
  groupLabel,
  groupTilesOf,
  isTimeAxis,
  isTotal,
  metricTitleOf,
  metricsOf,
  parseReport,
  periodLabel,
  previousLabel,
  tilesOf,
  unitOf,
} from './recordReport'

const report = (rows: Record<string, unknown>[], view?: object, extra: object = {}) =>
  parseReport({ structuredContent: { rows, ...extra }, _meta: view ? { [viewDataKey]: view } : {} })

const selectView = {
  module: { name: 'Deals' },
  dimension: { name: 'stage', kind: 'Select', options: [{ value: 'won', text: 'Won' }, 'lead'] },
  metrics: [{ key: 'total', field: 'amount' }],
}

describe('metricsOf', () => {
  it('charts the metrics asked for', () => {
    expect(metricsOf(report([], selectView)).map(m => m.key)).toEqual(['total'])
  })

  it('charts the record count when no metric was asked for', () => {
    expect(metricsOf(report([], { module: { name: 'x' }, metrics: [] }))).toEqual([
      { key: 'count' },
    ])
  })
})

describe('metricTitleOf', () => {
  const t = (key: string, p?: object) => `${key}${p ? JSON.stringify(p) : ''}`

  it('titles a count, an aggregate of a field, and an alias in words', () => {
    expect(metricTitleOf({ key: 'count' }, t)).toBe('mcpApp.recordReport.count')
    expect(metricTitleOf({ key: 'n', aggregate: 'COUNT' }, t)).toBe('mcpApp.recordReport.count')
    expect(metricTitleOf({ key: 'total', aggregate: 'SUM', label: 'Amount (EUR)' }, t)).toBe(
      'mcpApp.recordReport.metric.SUM{"field":"Amount (EUR)"}',
    )
    expect(metricTitleOf({ key: 'weighted_value', field: 'amount' }, t)).toBe('Weighted value')
    expect(metricTitleOf({ key: 'avgDealSize' }, t)).toBe('Avg deal size')
    expect(metricTitleOf({ key: 'AVG(quantity * price)' }, t)).toBe('AVG(quantity * price)')
  })
})

describe('formOf', () => {
  it('shows a report over the whole set as a total', () => {
    const r = report([{ dimension_0: '*', count: 9 }])
    expect(isTotal(r)).toBe(true)
    expect(formOf(r, ['*'])).toBe('total')
  })

  it('draws a date dimension as a line', () => {
    const r = report(
      [
        { dimension_0: '2026-08-01', count: 1 },
        { dimension_0: '2026-08-02', count: 2 },
      ],
      {
        ...selectView,
        dimension: { name: 'due', kind: 'DateTime' },
      },
    )
    expect(formOf(r, ['a', 'b'])).toBe('line')
  })

  it('lays bars on their side when labels are long or many', () => {
    const r = report([{ dimension_0: 'a' }, { dimension_0: 'b' }], selectView)
    expect(formOf(r, ['short', 'labels'])).toBe('bar')
    expect(formOf(r, ['a label longer than twelve', 'b'])).toBe('barHorizontal')
    expect(
      formOf(
        r,
        Array.from({ length: 9 }, (_, i) => String(i)),
      ),
    ).toBe('barHorizontal')
  })
})

describe('groupLabel', () => {
  it('reads Select option text, then refs, then the stored value', () => {
    const r = report([], selectView, { refs: { '42': 'Alice Novak' } })
    expect(groupLabel('won', r, '(empty)')).toBe('Won')
    expect(groupLabel('lead', r, '(empty)')).toBe('lead')
    expect(groupLabel('42', r, '(empty)')).toBe('Alice Novak')
    expect(groupLabel(null, r, '(empty)')).toBe('(empty)')
  })

  it('names a record or person the reader may not read by its kind, never its ID', () => {
    const r = report(
      [],
      { ...selectView, dimension: { name: 'account', kind: 'Record' } },
      {
        refs: { '11': 'Northwind' },
      },
    )
    expect(groupLabel('11', r, '(empty)', 'Record')).toBe('Northwind')
    expect(groupLabel('519', r, '(empty)', 'Record')).toBe('Record')
    expect(groupLabel('', r, '(empty)', 'Record')).toBe('(empty)')
  })
})

describe('groupChip', () => {
  const byAccount = {
    ...selectView,
    dimension: { name: 'account', kind: 'Record' },
    references: { '11': { url: '/account/11' }, '12': {} },
  }

  it('links a group only where its view gives one, and mutes one the reader may not read', () => {
    const r = report([], byAccount, { refs: { '11': 'Northwind', '12': 'Sava' } })
    expect(groupChip('11', r)).toMatchObject({
      kind: 'compose:record',
      label: 'Northwind',
      readable: true,
      url: '/account/11',
    })
    expect(groupChip('12', r)).toMatchObject({ readable: true })
    expect(groupChip('12', r)?.url).toBeUndefined()
    expect(groupChip('519', r)).toMatchObject({ readable: false, label: '' })
    expect(groupChip('', r)).toBeUndefined()
  })

  it('draws a person as a user chip and any other dimension as text', () => {
    const owner = { ...selectView, dimension: { name: 'ownedBy', kind: 'User' } }
    expect(groupChip('21', report([], owner, { refs: { '21': 'Maja' } }))?.kind).toBe('system:user')
    expect(groupChip('won', report([], selectView))).toBeUndefined()
  })
})

describe('units', () => {
  it('finds a metric unit by the field it aggregates', () => {
    const r = report([], selectView, { units: { amount: { prefix: '€ ' } } })
    expect(formatValue(1234.5, unitOf(r.view!.metrics[0], r), 'en')).toBe('€ 1,234.5')
    expect(formatValue(3, unitOf({ key: 'count' }, r), 'en')).toBe('3')
  })
})

describe('tilesOf', () => {
  // TL;DR: a report over the whole set is one figure per metric.
  it('gives each metric its value over the whole set', () => {
    const r = report([{ dimension_0: '*', count: 4, total: 900 }], {
      ...selectView,
      dimension: undefined,
    })
    expect(tilesOf(r)).toEqual([{ key: 'total', value: 900 }])
  })

  // TL;DR: grouped by a date bucket, a figure is the latest bucket's, with
  // its change against the one before and the series it ends.
  // Example: pipeline by month 100, 150, 120 shows 120, down 20%.
  it('takes the latest date bucket, its change and the series', () => {
    const view = {
      module: { name: 'Deals' },
      bucket: 'MONTH',
      metrics: [{ key: 'total' }],
      display: 'metrics',
    }
    const r = report(
      [
        { dimension_0: '2026-03-01', total: 120 },
        { dimension_0: '2026-01-01', total: 100 },
        { dimension_0: '2026-02-01', total: 150 },
      ],
      view,
    )
    expect(tilesOf(r)).toEqual([
      {
        key: 'total',
        value: 120,
        period: '2026-03-01',
        previous: 150,
        previousPeriod: '2026-02-01',
        change: -0.2,
        series: [100, 150, 120],
      },
    ])
    expect(formOf(r, ['a', 'b', 'c'])).toBe('total')
  })

  // TL;DR: a bucket before that held 0 gives no ratio, only that it rose
  // from 0; two buckets of 0 are no change.
  it('says a figure rose from zero', () => {
    const view = { module: { name: 'Deals' }, bucket: 'DATE', metrics: [{ key: 'total' }] }
    const r = report(
      [
        { dimension_0: '2026-01-01', total: 0 },
        { dimension_0: '2026-01-02', total: 5 },
      ],
      view,
    )
    expect(tilesOf(r)[0]).toMatchObject({ fromZero: true, period: '2026-01-02' })
    expect(tilesOf(r)[0].change).toBeUndefined()

    const flat = report(
      [
        { dimension_0: '2026-01-01', total: 0 },
        { dimension_0: '2026-01-02', total: 0 },
      ],
      view,
    )
    expect(tilesOf(flat)[0]).toMatchObject({ change: 0 })
    expect(tilesOf(flat)[0].fromZero).toBeUndefined()
  })

  it('orders week numbers as numbers and names the latest one', () => {
    const view = { module: { name: 'Deals' }, bucket: 'WEEK', metrics: [{ key: 'count' }] }
    const r = report(
      [
        { dimension_0: 10, count: 2 },
        { dimension_0: 9, count: 4 },
      ],
      view,
    )
    expect(tilesOf(r)[0]).toMatchObject({ value: 2, period: 10, series: [4, 2], change: -0.5 })
  })

  it('names the bucket of a single date group', () => {
    const view = { module: { name: 'Deals' }, bucket: 'MONTH', metrics: [{ key: 'count' }] }
    const r = report([{ dimension_0: '2026-08-01', count: 5 }], view)
    expect(tilesOf(r)).toEqual([{ key: 'count', value: 5, period: '2026-08-01' }])
  })
})

describe('figures per group', () => {
  // TL;DR: asked for figures over groups that are not dates, each group gets
  // its own tile, up to six; more are charted.
  // Example: count and total per stage, three stages, three tiles.
  const metricsView = {
    ...selectView,
    metrics: [{ key: 'count' }, { key: 'total', field: 'amount' }],
    display: 'metrics',
  }
  const rows = (n: number) =>
    Array.from({ length: n }, (_, i) => ({ dimension_0: `s${i}`, count: i, total: i * 10 }))

  it('gives each group its metrics', () => {
    const r = report(rows(3), metricsView)
    expect(formOf(r, ['a', 'b', 'c'])).toBe('groups')
    expect(groupTilesOf(r)[1]).toEqual({
      group: 's1',
      values: [
        { key: 'count', value: 1 },
        { key: 'total', value: 10 },
      ],
    })
  })

  it('charts more than six groups', () => {
    const r = report(rows(7), metricsView)
    expect(
      formOf(
        r,
        rows(7).map(x => x.dimension_0),
      ),
    ).toBe('bar')
  })

  it('keeps a date grouping as the latest figure', () => {
    const r = report(rows(3), { ...metricsView, dimension: undefined, bucket: 'MONTH' })
    expect(formOf(r, ['a', 'b', 'c'])).toBe('total')
  })
})

describe('date groups', () => {
  it('sits days, months and years on a time axis, weeks and quarters on categories', () => {
    const view = (bucket?: string, kind = 'DateTime') => ({
      module: { name: 'x' },
      bucket,
      dimension: { name: 'createdAt', kind },
      metrics: [],
    })
    const two = [{ dimension_0: 'a' }, { dimension_0: 'b' }]
    for (const b of ['DATE', 'MONTH', 'YEAR']) expect(isTimeAxis(report(two, view(b)))).toBe(true)
    for (const b of ['WEEK', 'QUARTER']) expect(isTimeAxis(report(two, view(b)))).toBe(false)
    expect(isTimeAxis(report(two, view(undefined)))).toBe(true)
    expect(isTimeAxis(report(two, view(undefined, 'Select')))).toBe(false)
    expect(formOf(report(two, view('WEEK')), ['a', 'b'])).toBe('line')
  })

  it('names a bucket the way a person reads it', () => {
    const t = (key: string, p?: { n?: string }) => `${key.split('.').pop()} ${p?.n}`
    expect(periodLabel('2026-08-01', 'MONTH', t, 'en')).toBe('August 2026')
    expect(periodLabel('2026-01-01', 'YEAR', t, 'en')).toBe('2026')
    expect(periodLabel('2026-07-31', 'DATE', t, 'en')).toBe('Jul 31, 2026')
    expect(periodLabel(33, 'WEEK', t, 'en')).toBe('WEEK 33')
    expect(periodLabel(3, 'QUARTER', t, 'en')).toBe('QUARTER 3')
    expect(periodLabel('soon', 'MONTH', t, 'en')).toBe('soon')
  })
})

describe('categoryForm', () => {
  it('lays bars on their side for a long label or more than eight', () => {
    expect(categoryForm(['Helios', 'Vitala'])).toBe('bar')
    expect(categoryForm(['Helios — production line automation', 'b'])).toBe('barHorizontal')
    expect(categoryForm(Array.from({ length: 9 }, (_, i) => String(i)))).toBe('barHorizontal')
  })
})

describe('previousLabel', () => {
  const t = (key: string, p?: object) => `${key} ${JSON.stringify(p)}`

  // TL;DR: the bucket before is named shortly within the same year and in
  // full across a new year; weeks and quarters by their number.
  it('names the bucket before shortly within one year', () => {
    expect(previousLabel('2026-10-01', '2026-11-01', 'MONTH', t, 'en')).toBe('October')
    expect(previousLabel('2025-12-01', '2026-01-01', 'MONTH', t, 'en')).toBe('December 2025')
    expect(previousLabel('2026-12-02', '2026-12-03', 'DATE', t, 'en')).toBe('Dec 2')
    expect(previousLabel(2025, 2026, 'YEAR', t, 'en')).toBe('2025')
    expect(previousLabel(46, 47, 'WEEK', t, 'en')).toBe('mcpApp.view.bucket.WEEK {"n":"46"}')
  })
})
