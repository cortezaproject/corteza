import { fieldChoices, textField } from '../engine'

// Flow 6.19, RecordRevisions: the changes made to the open record, field by
// field. Only a record page has a record to show the history of, and only a
// module with revisions switched on keeps one.

const K = 'project.console.companion.blocks.kinds.RecordRevisions'

// The picked fields that are still fields of the module, in the module's order.
const picked = r => {
  const chosen = Array.isArray(r.a.displayedFields) ? r.a.displayedFields : []
  return fieldChoices(r.pageModule)
    .filter(f => chosen.includes(f.value))
    .map(f => f.value)
}

export default {
  kind: 'RecordRevisions',
  key: '6.19',
  module: 'page',
  recordPageOnly: true,
  intents: [
    { key: 'who', tag: 'common' },
    { key: 'evidence', tag: 'article12' },
    { key: 'explain', tag: 'highRisk' },
  ],
  switches: [
    { key: 'newest', on: true },
    { key: 'preload', on: false },
  ],
  deps: ['pageModule', 'revisions'],
  defaults: r => ({
    title: r.pageModule ? r.t(`${K}.defaultTitle`, { module: r.pageModule.name }) : '',
    displayedFields: [],
  }),
  fields: r => [
    textField(r, 'title'),
    {
      key: 'displayedFields',
      type: 'multiselect',
      wide: true,
      label: r.t(`${K}.fields.displayedFields.label`),
      value: picked(r),
      options: fieldChoices(r.pageModule),
      placeholder: r.t(`${K}.fields.displayedFields.placeholder`),
      hint: r.t(`${K}.fields.displayedFields.hint`),
    },
  ],
  options: r => ({
    displayedFields: picked(r),
    sortDirection: r.a.newest ? 'desc' : 'asc',
    preload: !!r.a.preload,
    refreshRate: 0,
    showRefresh: false,
  }),
  summary: r =>
    picked(r).length
      ? r.t(`${K}.summarySome`, {
          module: r.pageModule.name,
          fields: fieldChoices(r.pageModule)
            .filter(f => picked(r).includes(f.value))
            .map(f => f.label)
            .join(', '),
        })
      : r.t(`${K}.summaryAll`, { module: r.pageModule.name }),
}
