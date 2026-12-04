// What the record report view reads out of a compose_record_report result, and
// the chart form it picks for it.

import { type RefChip, type RefView, type ViewField, isRefKind } from './recordLookup'
import { type ToolResultLike as ToolResult, viewDataKey } from './toolResult'

// A metric's key in the rows and the field it aggregates; one aggregate of one
// field (SUM(amount)) also has the aggregate and the field's label.
export type Metric = { key: string; field?: string; aggregate?: string; label?: string }

export type ReportView = {
  module: { name: string; handle?: string }
  dimension?: ViewField
  // The date bucket wrapping the dimension: DATE, WEEK, MONTH, QUARTER, YEAR.
  bucket?: string
  metrics: Metric[]
  // "metrics" draws headline figures rather than a chart; "table" opens on
  // the table.
  display?: string
  // A saved chart's report: the chart it draws, and which of the result's
  // figures it is.
  chart?: { name: string; url?: string }
  report?: number
  // The records and people a Record or User dimension's groups are that the
  // reader may read, by ID: where each opens for them.
  references?: Record<string, RefView>
}

export type Unit = { prefix?: string; suffix?: string; label?: string }

export type Report = {
  rows: Record<string, unknown>[]
  refs: Record<string, string>
  units: Record<string, Unit>
  view?: ReportView
}

// total: headline figures; groups: a figure tile per group; the rest a chart.
export type Form = 'total' | 'groups' | 'line' | 'bar' | 'barHorizontal'

// The key report rows carry each group under, and its value when there is no
// grouping.
export const dimensionKey = 'dimension_0'
const wholeSet = '*'

// A chart of one series is drawn in the console's coral, as the map's pins.
export const oneSeriesColor = '#E56B5B'

// Categorical hues in fixed order, validated for light and dark surfaces with
// the dataviz validate_palette.js (all checks pass; three hues sit under 3:1
// on dark, which the table view and direct labels relieve).
export const palette = [
  '#007df4',
  '#007900',
  '#f5008a',
  '#865900',
  '#00a26f',
  '#a83a00',
  '#7e6fff',
  '#bc001d',
]

export function parseReport(result: ToolResult): Report {
  const data = (result.structuredContent ?? {}) as Record<string, unknown>
  return {
    rows: Array.isArray(data.rows) ? (data.rows as Record<string, unknown>[]) : [],
    refs: (data.refs as Record<string, string>) ?? {},
    units: (data.units as Record<string, Unit>) ?? {},
    view: result._meta?.[viewDataKey] as ReportView | undefined,
  }
}

// A looked-up chart's report as a report: the rows of the figures its view
// names, read as the chart shows them.
export function parseChart(result: ToolResult): Report {
  const data = (result.structuredContent ?? {}) as Record<string, unknown>
  const view = result._meta?.[viewDataKey] as ReportView | undefined
  const figures = Array.isArray(data.figures) ? (data.figures as Record<string, unknown>[]) : []
  const f = figures[view?.report ?? 0] ?? {}
  return {
    rows: Array.isArray(f.rows) ? (f.rows as Record<string, unknown>[]) : [],
    refs: {},
    units: (f.units as Record<string, Unit>) ?? {},
    view,
  }
}

// The metrics to chart: those asked for, or the record count when none were.
export function metricsOf(report: Report): Metric[] {
  return report.view?.metrics?.length ? report.view.metrics : [{ key: 'count' }]
}

const titledAggregates = new Set(['SUM', 'AVG', 'MIN', 'MAX'])

// A metric's title: a count says so, one aggregate of a field names both
// ("Total Amount (EUR)"), and anything else is its key, an alias written as
// words ("weighted_value" is "Weighted value").
export function metricTitleOf(m: Metric, t: (key: string, params?: object) => string): string {
  if (m.key === 'count' || m.aggregate === 'COUNT') return t('mcpApp.recordReport.count')
  if (m.aggregate && m.label && titledAggregates.has(m.aggregate))
    return t(`mcpApp.recordReport.metric.${m.aggregate}`, { field: m.label })
  if (!/^[A-Za-z_][A-Za-z0-9_]*$/.test(m.key)) return m.key
  const words = m.key
    .replace(/([a-z0-9])([A-Z])/g, '$1 $2')
    .replace(/_+/g, ' ')
    .trim()
    .toLowerCase()
  return words.charAt(0).toUpperCase() + words.slice(1)
}

export function isTotal(report: Report) {
  return report.rows.length <= 1 && (report.rows[0]?.[dimensionKey] ?? wholeSet) === wholeSet
}

// Whether the groups are dates: a date bucket, or a DateTime field as it is.
export function isDateGrouping(report: Report) {
  return !!report.view?.bucket || report.view?.dimension?.kind === 'DateTime'
}

// Whether the groups sit on a time axis, so uneven gaps read as uneven. A
// WEEK or QUARTER bucket returns its number within the year, not a date.
export function isTimeAxis(report: Report) {
  const bucket = report.view?.bucket
  if (bucket) return ['DATE', 'MONTH', 'YEAR'].includes(bucket)
  return report.view?.dimension?.kind === 'DateTime'
}

// The most groups drawn as a figure each; more are charted.
export const groupTilesMax = 6

// Bars stand on their side when a label is long or there are many, so every
// label has room beside its bar.
export function categoryForm(labels: string[]): 'bar' | 'barHorizontal' {
  const long = labels.some(l => l.length > 12)
  return long || labels.length > 8 ? 'barHorizontal' : 'bar'
}

export function formOf(report: Report, labels: string[]): Form {
  if (isTotal(report)) return 'total'
  if (report.view?.display === 'metrics') {
    if (isDateGrouping(report)) return 'total'
    if (report.rows.length <= groupTilesMax) return 'groups'
  }
  if (isDateGrouping(report)) return 'line'
  return categoryForm(labels)
}

// A count's axis steps in whole numbers.
export function isCount(m: Metric) {
  return m.key === 'count' || m.aggregate === 'COUNT'
}

type SelectOption = { value: string; text?: string } | string

// The name a person reads for a group: a Select option's text, a referenced
// record's or user's name, or the value as stored. Empty groups get `empty`,
// and a record or person the reader may not read `hidden` (its kind), never
// its ID.
export function groupLabel(value: unknown, report: Report, empty: string, hidden = ''): string {
  if (value === null || value === undefined || value === '') return empty

  const v = String(value)
  const dim = report.view?.dimension

  if (dim?.kind === 'Select' && Array.isArray(dim.options)) {
    const opt = (dim.options as SelectOption[]).find(
      o => (typeof o === 'string' ? o : o.value) === v,
    )
    if (opt && typeof opt !== 'string' && opt.text) return opt.text
  }

  if (dim && isRefKind(dim.kind)) return report.refs[v] ?? hidden
  return report.refs[v] ?? v
}

// A Record or User group as a chip draws it: the name the result's refs give
// it, where it opens from the view's references. An ID that neither holds is
// one the reader may not read. Undefined for an empty group or any other
// dimension.
export function groupChip(value: unknown, report: Report): RefChip | undefined {
  const dim = report.view?.dimension
  if (!dim || !isRefKind(dim.kind) || value === null || value === undefined || value === '')
    return undefined
  const id = String(value)
  const views = report.view?.references ?? {}
  return {
    id,
    kind: dim.kind === 'User' ? 'system:user' : 'compose:record',
    label: report.refs[id] ?? '',
    readable: id in report.refs || id in views,
    ...views[id],
  }
}

// The name a person reads for a date bucket: a day, "Week 33", "August 2026",
// "Q3", "2026". Anything it cannot read is shown as stored.
export function periodLabel(
  value: unknown,
  bucket: string,
  t: (key: string, params?: object) => string,
  locale?: string,
): string {
  if (value === null || value === undefined || value === '') return ''
  const v = String(value)
  if (bucket === 'WEEK' || bucket === 'QUARTER') return t(`mcpApp.view.bucket.${bucket}`, { n: v })

  const date = new Date(/^\d{4}-\d{2}-\d{2}$/.test(v) ? `${v}T00:00:00Z` : v)
  if (Number.isNaN(date.getTime())) return v
  const utc = { timeZone: 'UTC' }
  if (bucket === 'YEAR') return String(date.getUTCFullYear())
  if (bucket === 'MONTH')
    return date.toLocaleDateString(locale, { ...utc, month: 'long', year: 'numeric' })
  return date.toLocaleDateString(locale, { ...utc, dateStyle: 'medium' })
}

// The bucket before a headline figure's, named shortly: a month or a day of
// the same year as `period` without its year.
export function previousLabel(
  previous: unknown,
  period: unknown,
  bucket: string,
  t: (key: string, params?: object) => string,
  locale?: string,
): string {
  const full = periodLabel(previous, bucket, t, locale)
  if (bucket !== 'MONTH' && bucket !== 'DATE') return full
  const at = (v: unknown) => {
    const s = String(v ?? '')
    return new Date(/^\d{4}-\d{2}-\d{2}$/.test(s) ? `${s}T00:00:00Z` : s)
  }
  const prev = at(previous)
  const cur = at(period)
  if (Number.isNaN(prev.getTime()) || prev.getUTCFullYear() !== cur.getUTCFullYear()) return full
  const utc = { timeZone: 'UTC' }
  return bucket === 'MONTH'
    ? prev.toLocaleDateString(locale, { ...utc, month: 'long' })
    : prev.toLocaleDateString(locale, { ...utc, day: 'numeric', month: 'short' })
}

export function unitOf(metric: Metric, report: Report): Unit {
  return (metric.field && report.units[metric.field]) || {}
}

export function formatValue(value: unknown, unit: Unit, locale?: string) {
  if (value === null || value === undefined) return ''
  const n = typeof value === 'number' ? value : Number(value)
  const text = Number.isFinite(n)
    ? n.toLocaleString(locale, { maximumFractionDigits: 2 })
    : String(value)
  return `${unit.prefix ?? ''}${text}${unit.suffix ?? ''}`
}

// One headline figure: its value, the date bucket it is for, and over several
// buckets the bucket before with its value, the change against it and the
// series it ends. A bucket before that held 0 gives no ratio, only that it
// rose from 0.
export type Tile = {
  key: string
  value: unknown
  period?: unknown
  previous?: number
  previousPeriod?: unknown
  change?: number
  fromZero?: boolean
  series?: number[]
}

// One group's figures: the group as the report returned it, and each
// metric's value in it.
export type GroupTile = {
  group: unknown
  values: { key: string; value: unknown }[]
}

// Date groups in time order: numbers (a week, a quarter) by value, dates as
// text.
function byBucket(a: Record<string, unknown>, b: Record<string, unknown>) {
  const x = a[dimensionKey]
  const y = b[dimensionKey]
  if (typeof x === 'number' && typeof y === 'number') return x - y
  return String(x ?? '').localeCompare(String(y ?? ''))
}

// The headline figures a report draws: each metric's value over the whole
// set, or, grouped by dates, the latest group's with the bucket it is for,
// its change and the series.
export function tilesOf(report: Report): Tile[] {
  const metrics = metricsOf(report)
  if (!isDateGrouping(report))
    return metrics.map(m => ({ key: m.key, value: report.rows[0]?.[m.key] }))

  const rows = [...report.rows].sort(byBucket)
  const lastRow = rows[rows.length - 1]
  return metrics.map(m => {
    const tile: Tile = { key: m.key, value: lastRow?.[m.key] }
    if (report.view?.bucket && lastRow) tile.period = lastRow[dimensionKey]
    if (rows.length < 2) return tile

    const series = rows.map(r => Number(r[m.key]) || 0)
    const last = series[series.length - 1]
    const prev = series[series.length - 2]
    tile.series = series
    tile.previous = prev
    tile.previousPeriod = rows[rows.length - 2][dimensionKey]
    if (prev !== 0) tile.change = (last - prev) / Math.abs(prev)
    else if (last !== 0) tile.fromZero = true
    else tile.change = 0
    return tile
  })
}

// A figure tile per group, in the order returned, for a report grouped by
// something that is not a date.
export function groupTilesOf(report: Report): GroupTile[] {
  const metrics = metricsOf(report)
  return report.rows.map(r => ({
    group: r[dimensionKey],
    values: metrics.map(m => ({ key: m.key, value: r[m.key] })),
  }))
}
