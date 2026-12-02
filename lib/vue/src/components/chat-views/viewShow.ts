// What a system_view_show call asked to draw: a table, a chart or metrics,
// from figures the assistant supplied.

import { type ToolResultLike, viewDataKey } from './toolResult'

export type ShowSpec = {
  kind: 'table' | 'chart' | 'metrics'
  title?: string
  columns?: { key: string; label?: string }[]
  rows?: Record<string, string | number | boolean>[]
  chartType?: 'bar' | 'line' | 'pie'
  labels?: string[]
  series?: { name?: string; values: number[] }[]
  metrics?: { label: string; value: string; note?: string }[]
}

const kinds = new Set(['table', 'chart', 'metrics'])

// The spec a result carries, or undefined when it holds nothing to draw.
export function specOf(result: ToolResultLike | undefined): ShowSpec | undefined {
  const spec = result?._meta?.[viewDataKey] as ShowSpec | undefined
  if (!spec || !kinds.has(spec.kind)) return undefined
  if (spec.kind === 'table' && !(spec.columns?.length && spec.rows?.length)) return undefined
  if (spec.kind === 'chart' && !(spec.labels?.length && spec.series?.length)) return undefined
  if (spec.kind === 'metrics' && !spec.metrics?.length) return undefined
  return spec
}

// A table cell as text; a true or false one as the words given for it.
export function cellText(
  v: unknown,
  locale?: string,
  words: { yes: string; no: string } = { yes: 'Yes', no: 'No' },
): string {
  if (v === null || v === undefined) return ''
  if (typeof v === 'number') return v.toLocaleString(locale, { maximumFractionDigits: 2 })
  if (typeof v === 'boolean') return v ? words.yes : words.no
  return String(v)
}

// Whether a column holds only numbers: at least one, and nothing else.
export function isNumberColumn(rows: Record<string, unknown>[], key: string) {
  const values = rows.map(r => r[key]).filter(v => v !== null && v !== undefined && v !== '')
  return values.length > 0 && values.every(v => typeof v === 'number')
}
