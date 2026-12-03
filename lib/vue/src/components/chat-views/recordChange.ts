import type { RefView, Row, ViewField } from './recordLookup'

// What a record update would change, as the server previews it for the person
// asked to approve it: the record's name and module, then each field whose
// value changes with its value now and after. A Record or User value is an ID
// refs names and references says where it opens for the reader.
export type RecordChange = {
  title: string
  module: string
  link?: string
  fields: ViewField[]
  now: Row
  after: Row
  refs: Record<string, string>
  references: Record<string, RefView>
  unchanged: number
}

// The rows a change table shows before the rest fold away.
export const CHANGE_ROWS_SHOWN = 4

type Values = Record<string, string | string[]>

// A preview as a change, or null for one that is not a record change.
export function parseRecordChange(preview: unknown): RecordChange | null {
  if (!preview || typeof preview !== 'object') return null
  const p = preview as Record<string, any>
  if (!Array.isArray(p.fields) || !p.module || typeof p.module !== 'object') return null

  const row = (values: unknown, key: string): Row => ({
    _dataKey: key,
    recordID: '',
    values: values && typeof values === 'object' ? (values as Values) : {},
  })

  return {
    title: typeof p.title === 'string' ? p.title : '',
    module: typeof p.module.name === 'string' ? p.module.name : '',
    link: typeof p.link === 'string' && p.link ? p.link : undefined,
    fields: p.fields as ViewField[],
    now: row(p.now, 'now'),
    after: row(p.after, 'after'),
    refs: p.refs && typeof p.refs === 'object' ? p.refs : {},
    references: p.references && typeof p.references === 'object' ? p.references : {},
    unchanged: typeof p.unchanged === 'number' ? p.unchanged : 0,
  }
}

// Whether a row holds a value for the field.
export function holds(row: Row, field: ViewField) {
  return [row.values[field.name]].flat().filter(Boolean).length > 0
}
