// Sets the given field values on a new record: only fields the module has,
// a list for a multi-value field and its first entry for a single one.
// `values` is what a workflow's redirect-to-record prompt handed over.
export function applyPrefillValues(record, module, values) {
  if (!record || !values || typeof values !== 'object') return

  for (const [name, value] of Object.entries(values)) {
    const field = module?.fields?.find(f => f.name === name)
    if (!field || value === undefined || value === null) continue

    const list = Array.isArray(value) ? value : [value]
    record.setValue(name, field.isMulti ? list : list[0])
  }
}
