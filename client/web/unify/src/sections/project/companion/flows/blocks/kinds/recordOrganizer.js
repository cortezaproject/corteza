import { fieldChoices, moduleField } from '../engine'

// Flow 6.18, RecordOrganizer: a board of a module's records in columns, one
// per value of a Select field. In @Human one block is one column — the
// records whose group field holds its value — so the board is one block per
// value, side by side, over the same module; a card dragged between them
// takes the value of the column it lands in.

const K = 'project.console.companion.blocks.kinds.RecordOrganizer'

// The field kinds a card's label can be written from.
export const LABEL_KINDS = ['String']

// The field kinds a card's second line can show.
export const DESCRIPTION_KINDS = [
  'String',
  'Email',
  'Url',
  'Number',
  'DateTime',
  'Select',
  'Bool',
  'User',
  'Record',
]

// More columns than this wrap onto another row.
export const SIDE_BY_SIDE = 4

// The Select fields of `module` that have values to make columns of.
const selects = module =>
  (module?.fields || []).filter(f => f.kind === 'Select' && f.values?.length)

const kept = (choices, name) => choices.find(f => f.value === name)?.value || ''

// The field whose values are the columns: the one picked, else the first.
export const groupField = r =>
  selects(r.module).find(f => f.name === r.a.groupField) || selects(r.module)[0] || null

// The answer holding the values picked for `field`, so each field keeps its own.
export const groupsKey = field => `groups-${field?.name || ''}`

// The values that become columns, in the field's order: every one until
// some are picked.
export const columns = r => {
  const field = groupField(r)
  const all = field?.values || []
  const chosen = r.a[groupsKey(field)]
  return Array.isArray(chosen) ? all.filter(v => chosen.includes(v.value)) : all
}

// A column's width: the screen shared between up to four, never under 12.
export const columnWidth = n => Math.max(12, Math.floor(48 / Math.max(1, Math.min(n, 48))))

const labels = r => fieldChoices(r.module, LABEL_KINDS)
const label = r => kept(labels(r), r.a.labelField) || labels(r)[0]?.value || ''

// The fields a card's second line can show: neither its label nor the column.
const descriptionsOf = (module, labelName, groupName) =>
  fieldChoices(module, DESCRIPTION_KINDS).filter(
    f => f.value !== labelName && f.value !== groupName,
  )
const descriptions = r => descriptionsOf(r.module, label(r), groupField(r)?.name)
const description = r =>
  r.a.desc ? kept(descriptions(r), r.a.descriptionField) || descriptions(r)[0]?.value || '' : ''

const positions = r => fieldChoices(r.module, ['Number'])
const position = r =>
  r.a.drag ? kept(positions(r), r.a.positionField) || positions(r)[0]?.value || '' : ''

const nameOf = (choices, value) => choices.find(f => f.value === value)?.label || '—'

// The options of the column for `group`, every option written.
const columnOptions = (r, group) => ({
  moduleID: r.module.moduleID,
  labelField: label(r),
  descriptionField: description(r),
  filter: '',
  positionField: position(r),
  groupField: groupField(r)?.name || '',
  group,
  refreshRate: 0,
  showRefresh: false,
  magnifyOption: '',
  displayOption: 'sameTab',
  addRecordDisplayOption: '',
})

export default {
  kind: 'RecordOrganizer',
  key: '6.18',
  module: 'pick',
  moduleFits: m => selects(m).length > 0,
  fixedWidth: true,
  intents: [{ key: 'pipeline', tag: 'common' }, { key: 'owner' }, { key: 'triage' }],
  switches: [
    { key: 'desc', on: true },
    { key: 'drag', on: true },
  ],
  deps: ['modules', 'detailPage'],
  // Read before any answer: the label and the column as they start out.
  defaults: r => ({
    desc:
      descriptionsOf(
        r.module,
        fieldChoices(r.module, LABEL_KINDS)[0]?.value,
        selects(r.module)[0]?.name,
      ).length > 0,
    drag: positions(r).length > 0,
  }),
  fields: r => {
    const field = groupField(r)
    const all = field?.values || []
    return [
      moduleField(r),
      {
        key: 'groupField',
        type: 'select',
        label: r.t(`${K}.fields.groupField.label`),
        value: field?.name || '',
        options: selects(r.module).map(f => ({ value: f.name, label: f.label })),
        placeholder: r.t(`${K}.fields.groupField.placeholder`),
        hint: r.t(`${K}.fields.groupField.hint`),
      },
      {
        key: groupsKey(field),
        type: 'multiselect',
        wide: true,
        label: r.t(`${K}.fields.groups.label`),
        value: columns(r).map(v => v.value),
        options: all.map(v => ({ value: v.value, label: v.text })),
        placeholder: r.t(`${K}.fields.groups.placeholder`),
        hint: r.t(`${K}.fields.groups.hint`, { most: SIDE_BY_SIDE }),
        error: r.problems.find(p => p.key === 'groups')?.text || '',
      },
      {
        key: 'labelField',
        type: 'select',
        label: r.t(`${K}.fields.labelField.label`),
        value: label(r),
        options: labels(r),
        placeholder: r.t(`${K}.fields.labelField.placeholder`),
        hint: r.t(`${K}.fields.labelField.hint`),
        error: r.problems.find(p => p.key === 'labelField')?.text || '',
      },
    ]
  },
  notes: r => {
    const n = columns(r).length
    if (!n) return []
    const w = columnWidth(n)
    return [
      r.t(
        n > SIDE_BY_SIDE ? `${K}.columnsWrap` : `${K}.columnsNote`,
        { count: n, w, most: SIDE_BY_SIDE },
        n,
      ),
    ]
  },
  inputs: r => ({
    desc: {
      key: 'descriptionField',
      type: 'select',
      label: r.t(`${K}.fields.descriptionField.label`),
      value: description(r),
      options: descriptions(r),
      placeholder: r.t(`${K}.fields.descriptionField.placeholder`),
      error: r.problems.find(p => p.key === 'descriptionField')?.text || '',
    },
    drag: {
      key: 'positionField',
      type: 'select',
      label: r.t(`${K}.fields.positionField.label`),
      value: position(r),
      options: positions(r),
      placeholder: r.t(`${K}.fields.positionField.placeholder`),
      error: r.problems.find(p => p.key === 'positionField')?.text || '',
    },
  }),
  problems: r => {
    const out = []
    if (!columns(r).length) out.push({ key: 'groups', step: 3, text: r.t(`${K}.problems.groups`) })
    if (!label(r))
      out.push({
        key: 'labelField',
        step: 3,
        text: r.t(`${K}.problems.label`, { module: r.module.name }),
      })
    if (r.a.desc && !description(r))
      out.push({
        key: 'descriptionField',
        step: 4,
        text: r.t(`${K}.problems.description`, { module: r.module.name }),
      })
    if (r.a.drag && !position(r))
      out.push({
        key: 'positionField',
        step: 4,
        text: r.t(`${K}.problems.position`, { module: r.module.name }),
      })
    return out
  },
  title: r => columns(r)[0]?.text || '',
  cellTitle: r => groupField(r)?.label || '',
  options: r => columnOptions(r, columns(r)[0]?.value || ''),
  // One block per column, side by side, each titled with its value.
  parts: r => {
    const list = columns(r)
    const w = columnWidth(list.length)
    return list.map(v => ({ title: v.text, w, options: columnOptions(r, v.value) }))
  },
  what: r => {
    const n = columns(r).length
    return r.t(`${K}.what`, { count: n, w: columnWidth(n), h: r.a.h }, n)
  },
  summary: r => {
    const n = columns(r).length
    return r.t(
      `${K}.summary`,
      {
        count: n,
        module: r.module.name,
        field: groupField(r)?.label || '—',
        label: nameOf(labels(r), label(r)),
      },
      n,
    )
  },
}
