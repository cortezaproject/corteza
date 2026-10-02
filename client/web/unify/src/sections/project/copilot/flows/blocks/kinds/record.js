import { choiceField, fieldChoices, textField } from '../engine'

// Flow 6.16, Record: the record page's form for one record, with every field
// of its module or the ones picked. Only a record page has a module to show.

const K = 'project.console.copilot.blocks.kinds.Record'

export const FIELD_MODES = ['all', 'subset']

// The picked fields that are still fields of the module, in the module's order.
const picked = r => {
  const chosen = Array.isArray(r.a.fields) ? r.a.fields : []
  return fieldChoices(r.pageModule)
    .filter(f => chosen.includes(f.value))
    .map(f => f.value)
}

const subset = r => r.a.mode === 'subset'

export default {
  kind: 'Record',
  key: '6.16',
  module: 'page',
  recordPageOnly: true,
  intents: [
    { key: 'detail', tag: 'common' },
    { key: 'create' },
    { key: 'readOnly', seeds: { inline: false } },
  ],
  switches: [{ key: 'inline', on: true }],
  deps: ['pageModule'],
  defaults: r => ({ title: r.pageModule?.name || '', mode: 'all', fields: [] }),
  fields: r => [
    textField(r, 'title'),
    choiceField(r, 'mode', FIELD_MODES),
    ...(subset(r)
      ? [
          {
            key: 'fields',
            type: 'multiselect',
            wide: true,
            label: r.t(`${K}.fields.fields.label`),
            value: picked(r),
            options: fieldChoices(r.pageModule),
            placeholder: r.t(`${K}.fields.fields.placeholder`),
            hint: r.t(`${K}.fields.fields.hint`),
            error: r.problems.find(p => p.key === 'fields')?.text || '',
          },
        ]
      : []),
  ],
  problems: r =>
    subset(r) && !picked(r).length
      ? [{ key: 'fields', step: 3, text: r.t(`${K}.problems.fields`) }]
      : [],
  options: r => ({
    fields: subset(r) ? picked(r).map(name => ({ name })) : [],
    inlineRecordEditEnabled: !!r.a.inline,
  }),
  summary: r =>
    subset(r)
      ? r.t(`${K}.summarySubset`, {
          module: r.pageModule.name,
          fields: fieldChoices(r.pageModule)
            .filter(f => picked(r).includes(f.value))
            .map(f => f.label)
            .join(', '),
        })
      : r.t(`${K}.summaryAll`, { module: r.pageModule.name }),
}
