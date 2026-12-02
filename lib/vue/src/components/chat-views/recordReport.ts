// What the record report view reads out of a compose_record_report result, and
// the chart form it picks for it.

import type { ViewField } from './recordLookup'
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
  // "metrics" draws headline figures rather than a chart.
  display?: string
}

export type Unit = { prefix?: string; suffix?: string; label?: string }

export type Report = {
  rows: Record<string, unknown>[]
  refs: Record<string, string>
  units: Record<string, Unit>
  view?: ReportView
}

export type Form = 'total' | 'line' | 'bar' | 'barHorizontal'

// The key report rows carry each group under, and its value when there is no
// grouping.
export const dimensionKey = 'dimension_0'
const wholeSet = '*'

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

export function formOf(report: Report, labels: string[]): Form {
  if (isTotal(report) || report.view?.display === 'metrics') return 'total'
  if (report.view?.dimension?.kind === 'DateTime') return 'line'
  const long = labels.some(l => l.length > 12)
  return long || labels.length > 8 ? 'barHorizontal' : 'bar'
}

type SelectOption = { value: string; text?: string } | string

// The name a person reads for a group: a Select option's text, a referenced
// record's or user's name, or the value as stored. Empty groups get `empty`.
export function groupLabel(value: unknown, report: Report, empty: string): string {
  if (value === null || value === undefined || value === '') return empty

  const v = String(value)
  const dim = report.view?.dimension

  if (dim?.kind === 'Select' && Array.isArray(dim.options)) {
    const opt = (dim.options as SelectOption[]).find(
      o => (typeof o === 'string' ? o : o.value) === v,
    )
    if (opt && typeof opt !== 'string' && opt.text) return opt.text
  }

  return report.refs[v] ?? v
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

// One headline figure: its value, and over a date bucket its change against
// the bucket before and the series it ends.
export type Tile = {
  key: string
  value: unknown
  change?: number
  series?: number[]
}

// The headline figures a report draws: each metric's value over the whole set,
// or, grouped by a date bucket, the latest bucket's with its change and the
// series. Groups that are not one date bucket give each metric's first row.
export function tilesOf(report: Report): Tile[] {
  const metrics = metricsOf(report)
  const byDate = !!report.view?.bucket && report.rows.length > 1
  if (!byDate) return metrics.map(m => ({ key: m.key, value: report.rows[0]?.[m.key] }))

  const rows = [...report.rows].sort((a, b) =>
    String(a[dimensionKey] ?? '').localeCompare(String(b[dimensionKey] ?? '')),
  )
  return metrics.map(m => {
    const series = rows.map(r => Number(r[m.key]) || 0)
    const last = series[series.length - 1]
    const prev = series[series.length - 2]
    const tile: Tile = { key: m.key, value: rows[rows.length - 1][m.key], series }
    if (prev) tile.change = (last - prev) / Math.abs(prev)
    return tile
  })
}
