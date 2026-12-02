import { describe, expect, it } from 'vitest'
import { viewDataKey } from './recordLookup'
import {
  formOf,
  formatValue,
  groupLabel,
  isTotal,
  metricTitleOf,
  metricsOf,
  parseReport,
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
      { key: 'total', value: 120, change: -0.2, series: [100, 150, 120] },
    ])
    expect(formOf(r, ['a', 'b', 'c'])).toBe('total')
  })

  it('gives no change when the bucket before is zero', () => {
    const view = { module: { name: 'Deals' }, bucket: 'DATE', metrics: [{ key: 'total' }] }
    const r = report(
      [
        { dimension_0: '2026-01-01', total: 0 },
        { dimension_0: '2026-01-02', total: 5 },
      ],
      view,
    )
    expect(tilesOf(r)[0].change).toBeUndefined()
  })
})
