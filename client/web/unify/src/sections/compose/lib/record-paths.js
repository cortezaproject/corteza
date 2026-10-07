// Lookup columns of a record list: reference paths (account.industry,
// ownedBy.email) shown beside the module's own fields.

import { compose } from '@planetcrust/human-js'

// The server expands at most this many paths per request
export const MAX_PATH_COLUMNS = 20

// A field's label as the lists show it; system fields are translated
export function fieldLabel(field, t) {
  if (field.isSystem) return t(`field.system.${field.name}`, field.label || field.name)
  return field.label || field.name
}

// "Account › Industry"; a user property is translated
export function pathLabel(path, t) {
  const target = path.targetModule
    ? fieldLabel(path.target, t)
    : t(`block.recordList.lookupColumn.userProperty.${path.target.name}`)

  return t('block.recordList.lookupColumn.label', {
    source: fieldLabel(path.source, t),
    target,
  })
}

// A path as a list column: never sorted, edited or required, and filtered only
// with the operators the server resolves on it
export function pathColumn(path, t) {
  const filterOperators = compose.fieldPathFilterOperators(path)

  return {
    name: path.name,
    label: pathLabel(path, t),
    kind: path.target.kind,
    options: path.target.options,
    isMulti: path.isMulti,
    isPath: true,
    path,
    isRequired: false,
    isSortable: false,
    isQueryable: false,
    isFilterable: filterOperators.length > 0,
    canReadRecordValue: true,
    filterOperators,
  }
}

// The columns for the requested names, in order: module and system fields as
// the module resolves them, paths as path columns. What resolves to nothing is
// dropped, and paths past the expansion limit with it.
export function listColumns(module, names, findModule, t) {
  if (!module) return []

  const out = []
  let paths = 0

  for (const name of names || []) {
    if (compose.isFieldPath(name)) {
      if (paths >= MAX_PATH_COLUMNS) continue
      const path = compose.resolveFieldPath(module, name, findModule)
      if (path) {
        out.push(pathColumn(path, t))
        paths++
      }
      continue
    }

    const field = module.filterFields([name])[0]
    if (field) out.push(field)
  }

  return out
}

// Every path the module offers, as field picker entries
export function pathPickerFields(module, findModule, t) {
  if (!module) return []
  return compose.fieldPaths(module, findModule).map(path => ({
    name: path.name,
    label: pathLabel(path, t),
  }))
}

// The operators a filter may use on a path name of this module
export function pathFilterOperators(module, findModule) {
  return name =>
    compose.fieldPathFilterOperators(compose.resolveFieldPath(module, name, findModule))
}

// The cells for one record's path column, from the list's expansion: one
// viewer for every value when the view field is multi-valued, else one each
export function pathCells(expanded, record, column) {
  const values = expanded?.[record?.recordID]?.[column.name] || []
  if (!values.length) return []

  const field = column.path.viewField
  if (field.isMulti) return [{ field, record: { values: { [field.name]: values } } }]
  return values.map(v => ({ field, record: { values: { [field.name]: v } } }))
}

// IDs reached through the shown path columns whose target is itself a Record
// or User field, grouped the way the label resolvers take them
export function pathLabelTargets(expanded, columns) {
  const records = {}
  const users = new Set()

  for (const col of columns) {
    if (!col.isPath) continue
    const target = col.path.target
    const isRecord = target.kind === 'Record' && target.options?.moduleID
    if (!isRecord && target.kind !== 'User') continue

    for (const byPath of Object.values(expanded || {})) {
      for (const id of byPath[col.name] || []) {
        if (!id) continue
        if (isRecord) {
          ;(records[target.options.moduleID] ||= new Set()).add(id)
        } else {
          users.add(id)
        }
      }
    }
  }

  return {
    records: Object.entries(records).map(([moduleID, ids]) => ({ moduleID, recordIDs: [...ids] })),
    users: [...users],
  }
}
