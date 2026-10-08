import { choiceField, fieldChoices, moduleField, textField } from '../engine'

// Flow 6.13, Metric: one tile counting a module's records, or adding up,
// averaging or taking the least or most of one of its number fields.

const K = 'project.console.companion.blocks.kinds.Metric'

export const OPERATIONS = ['count', 'sum', 'avg', 'min', 'max']

const numberFields = r => fieldChoices(r.module, ['Number'])

const op = r => (OPERATIONS.includes(r.a.op) ? r.a.op : 'count')

// The number field the tile reads: the one picked, while it is still a
// number field of the module.
const pickedField = r => numberFields(r).find(f => f.value === r.a.field)?.value || ''

export default {
  kind: 'Metric',
  key: '6.13',
  module: 'pick',
  intents: [
    { key: 'count', tag: 'common', seeds: { op: 'count' } },
    { key: 'total', seeds: { op: 'sum' } },
    { key: 'attention' },
  ],
  switches: [{ key: 'compare', on: false }],
  deps: ['modules'],
  defaults: r => ({
    label: r.module ? r.t(`${K}.defaultLabel`, { module: r.module.name }) : '',
    op: 'count',
    field: fieldChoices(r.module, ['Number'])[0]?.value || '',
  }),
  fields: r => [
    moduleField(r),
    textField(r, 'label'),
    choiceField(r, 'op', OPERATIONS),
    ...(op(r) === 'count'
      ? []
      : [
          {
            key: 'field',
            type: 'select',
            label: r.t(`${K}.fields.field.label`),
            value: pickedField(r),
            options: numberFields(r),
            placeholder: r.t(`${K}.fields.field.placeholder`),
            hint: r.t(`${K}.fields.field.hint`),
            error: r.problems.find(p => p.key === 'field')?.text || '',
          },
        ]),
  ],
  problems: r => {
    const out = []
    if (!String(r.a.label || '').trim())
      out.push({ key: 'label', step: 3, text: r.t(`${K}.problems.label`) })
    if (op(r) !== 'count' && !pickedField(r))
      out.push({
        key: 'field',
        step: 3,
        text: numberFields(r).length
          ? r.t(`${K}.problems.field`)
          : r.t(`${K}.problems.noNumbers`, { module: r.module.name }),
      })
    return out
  },
  title: () => '',
  cellTitle: r => String(r.a.label || '').trim(),
  options: r => ({
    metrics: [
      {
        label: String(r.a.label || '').trim(),
        moduleID: r.module.moduleID,
        metricField: op(r) === 'count' ? 'count' : pickedField(r),
        operation: op(r) === 'count' ? '' : op(r),
        filter: '',
        comparison: { enabled: !!r.a.compare, type: 'period', period: 'month', customFilter: '' },
      },
    ],
    refreshRate: 0,
    showRefresh: false,
  }),
  summary: r =>
    r.t(`${K}.summary`, {
      label: String(r.a.label || '').trim() || '—',
      what:
        op(r) === 'count'
          ? r.t(`${K}.counts`, { module: r.module.name })
          : r.t(`${K}.aggregates`, {
              operation: r.t(`${K}.ops.${op(r)}`),
              field: numberFields(r).find(f => f.value === pickedField(r))?.label || '—',
              module: r.module.name,
            }),
    }),
}
