// What the record lookup view reads out of a compose_record_lookup result.

import { type ToolResultLike as ToolResult, viewDataKey } from './toolResult'

export type ViewField = {
  name: string
  label?: string
  kind: string
  multi?: boolean
  options?: unknown
}

export type RecordView = {
  module: { name: string; handle?: string; namespace?: string }
  fields: ViewField[]
  links?: Record<string, string>
  // Where the module's records are listed, and whether a filter narrowed the
  // lookup, so that list is not what was found.
  list?: string
  filtered?: boolean
  // The fields the lookup's filter and sort use.
  named?: string[]
  // The records and people the Record and User values point at that the
  // reader may read, by ID: where each opens for them and its status.
  references?: Record<string, RefView>
  // The caller ordered the records, so the first is the answer even when
  // more match.
  sorted?: boolean
}

export type RefView = {
  url?: string
  status?: string
  statusStyle?: { backgroundColor?: string; textColor?: string }
}

// One referenced record or person as a chip draws it. A chip without a label
// names its kind.
export type RefChip = RefView & {
  id: string
  kind: string
  label: string
  readable: boolean
}

type RawValue = { name: string; value: string }

type RawRecord = {
  recordID: string
  values?: RawValue[]
}

export type Row = {
  _dataKey: string
  recordID: string
  values: Record<string, string | string[]>
}

export type Page = {
  rows: Row[]
  refs: Record<string, string>
  cursor?: string
  // How many records match in all, when the lookup asked.
  total?: number
  view?: RecordView
}

export { viewDataKey }

// Kinds whose value is the ID of something else, shown by the name the result's
// refs dictionary gives it.
const refKinds = new Set(['Record', 'User'])

export function isRefKind(kind: string) {
  return refKinds.has(kind)
}

// A multi-value field repeats its name once per value; everything else holds one.
export function toRow(rec: RawRecord, fields: ViewField[]): Row {
  const multi = new Set(fields.filter(f => f.multi).map(f => f.name))
  const values: Record<string, string | string[]> = {}

  for (const { name, value } of rec.values ?? []) {
    if (multi.has(name)) {
      values[name] = [...((values[name] as string[]) ?? []), value]
    } else {
      values[name] = value
    }
  }

  return { _dataKey: rec.recordID, recordID: rec.recordID, values }
}

// A list carries 'records'; a lookup by recordID returns the record itself.
export function parseResult(result: ToolResult): Page {
  const data = (result.structuredContent ?? {}) as Record<string, unknown>
  const view = result._meta?.[viewDataKey] as RecordView | undefined
  const fields = view?.fields ?? []

  let records: RawRecord[] = []
  if (Array.isArray(data.records)) {
    records = data.records as RawRecord[]
  } else if (typeof data.recordID === 'string') {
    records = [data as unknown as RawRecord]
  }

  return {
    rows: records.map(r => toRow(r, fields)),
    refs: (data.refs as Record<string, string>) ?? {},
    cursor: (data.nextPageCursor as string) || undefined,
    total: typeof data.total === 'number' ? data.total : undefined,
    view,
  }
}

// Columns to show: the module's fields when the server described them, or else
// whatever names the records carry, in the order first seen.
export function columnsOf(page: Page): ViewField[] {
  if (page.view?.fields?.length) {
    return page.view.fields
  }

  const seen = new Map<string, ViewField>()
  for (const row of page.rows) {
    for (const name of Object.keys(row.values)) {
      if (!seen.has(name)) seen.set(name, { name, kind: 'String' })
    }
  }
  return [...seen.values()]
}

// The chips a Record or User value draws, one per ID: the name the result's
// refs give it, and where it opens and its status from the view's references.
// An ID that neither holds is one the reader may not read.
export function refChips(
  field: ViewField,
  row: Row,
  refs: Record<string, string> = {},
  views: Record<string, RefView> = {},
): RefChip[] {
  const kind = field.kind === 'User' ? 'system:user' : 'compose:record'
  return [row.values[field.name]]
    .flat()
    .filter((id): id is string => !!id)
    .map(id => ({
      id,
      kind,
      label: refs[id] ?? '',
      readable: id in refs || id in views,
      ...views[id],
    }))
}

export function refLabel(value: string | string[] | undefined, refs: Record<string, string>) {
  if (value === undefined) return ''
  const ids = Array.isArray(value) ? value : [value]
  return ids.map(id => refs[id] ?? id).join(', ')
}

// Appends a further page to what is shown, keeping the columns the first page
// described.
export function appendPage(shown: Page, next: Page): Page {
  return {
    rows: [...shown.rows, ...next.rows],
    refs: { ...shown.refs, ...next.refs },
    cursor: next.cursor,
    total: shown.total,
    view: shown.view && {
      ...shown.view,
      links: { ...shown.view.links, ...next.view?.links },
      references: { ...shown.view.references, ...next.view?.references },
    },
  }
}

// The field a record is named by: the first String field holding a value.
export function titleField(fields: ViewField[], row: Row): ViewField | undefined {
  return fields.find(f => f.kind === 'String' && !f.multi && [row.values[f.name]].flat()[0])
}

// A field a record's status is read from: a single Select named or labelled
// as a status, state or stage.
const statusName = /(^|[^a-z])(status|state|stage)([^a-z]|$)/i

export function isStatusField(f: ViewField) {
  return (
    f.kind === 'Select' && !f.multi && (statusName.test(f.name) || statusName.test(f.label || ''))
  )
}

// The field a record's status is read from: its first status-like field
// holding a value. A record without one has no status.
export function statusField(fields: ViewField[], row: Row): ViewField | undefined {
  return fields.find(f => isStatusField(f) && hasValue(row, f))
}

function hasValue(row: Row, f: ViewField) {
  return [row.values[f.name]].flat().filter(Boolean).length > 0
}

// The most columns a record table draws.
export const tableColumnsMax = 6

// The columns a table of rows draws: the field the records are named by,
// their status, the fields the lookup's filter and sort use, then the
// fields holding a value in any row in the module's order, at most
// tableColumnsMax, in that order.
export function tableColumnsOf(fields: ViewField[], rows: Row[], named: string[] = []) {
  const held = fields.filter(f => rows.some(r => hasValue(r, f)))
  const pick = [
    rows.map(r => titleField(fields, r)).find(Boolean),
    held.find(isStatusField),
    ...named.map(n => held.find(f => f.name === n)),
    ...held,
  ]
  const out: ViewField[] = []
  for (const f of pick) {
    if (f && !out.includes(f)) out.push(f)
  }
  return out.slice(0, tableColumnsMax)
}

type SelectOption = {
  value?: string
  text?: string
  style?: { backgroundColor?: string; textColor?: string }
}

function optionOf(field: ViewField, value: string): SelectOption | undefined {
  const opts = Array.isArray(field.options) ? field.options : []
  return (opts as (SelectOption | string)[]).find(
    (o): o is SelectOption => typeof o !== 'string' && o.value === value,
  )
}

// A Select value as its option's text.
export function optionText(field: ViewField, value: string): string {
  return optionOf(field, value)?.text || value
}

// The colours a Select value's option sets, or none.
export function optionColors(field: ViewField, value: string) {
  const { backgroundColor = '', textColor = '' } = optionOf(field, value)?.style ?? {}
  return backgroundColor || textColor
    ? { background: backgroundColor, color: textColor }
    : undefined
}
