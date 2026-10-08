// A field's values on a record, each as stored (`raw`) and as shown (`text`):
// the server's formatted value where the field has formatters and the value is
// the one it formatted, the stored value otherwise. A link or an option is
// found by `raw`; `text` is only what a person reads.
export function shownValues(record, field) {
  const name = field.name
  const raw = field.isSystem ? record?.[name] : record?.values?.[name]
  const shown = field.isSystem || !record?.shownValue ? raw : record.shownValue(name)
  const list = v => (Array.isArray(v) ? v : v === undefined || v === null ? [] : [v])
  const rr = list(raw)
  const ss = list(shown)
  return rr.map((r, i) => ({
    raw: r,
    text: ss[i] ?? r,
    formatted: ss[i] !== undefined && ss[i] !== r,
  }))
}
