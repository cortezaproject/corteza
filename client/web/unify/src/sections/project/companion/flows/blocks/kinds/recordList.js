import { choiceField, moduleField, textField, titleText } from '../engine'

// Flow 6.17, RecordList: a module's records as a table, with the record
// page its rows open set up with it when the module has none. On a record
// page, a module with a relation to the page's module can list only the
// records that point at the record shown.

// The relation of the listed module that points at the record page's module.
export const relatedField = r =>
  r.recordPage && r.module && r.pageModule
    ? r.module.fields.find(f => f.kind === 'Record' && f.target === r.pageModule.moduleID) || null
    : null

const K = 'project.console.companion.blocks.kinds.RecordList'

export const PER_PAGE = ['5', '10', '25', '50']

export default {
  kind: 'RecordList',
  key: '6.17',
  module: 'pick',
  intents: [
    { key: 'working', tag: 'common' },
    { key: 'queue' },
    { key: 'register', seeds: { create: false, importexport: false } },
  ],
  switches: [
    { key: 'create', on: true },
    { key: 'importexport', on: false },
    { key: 'open', on: true },
    {
      key: 'related',
      on: true,
      recordPageOnly: true,
      offered: r => !!relatedField(r),
      params: r => ({ page: r.pageModule?.name || '', module: r.module?.name || '' }),
    },
  ],
  deps: ['modules', 'detailPage'],
  defaults: r => ({
    title: r.module ? r.t(`${K}.defaultTitle`, { module: r.module.name }) : '',
    perPage: '10',
  }),
  fields: r => [
    moduleField(r),
    choiceField(r, 'perPage', PER_PAGE, { value: String(r.a.perPage) }),
    textField(r, 'title'),
  ],
  options: r => {
    const io = !!r.a.importexport
    const related = r.a.related ? relatedField(r) : null
    return {
      moduleID: r.module.moduleID,
      fields: [],
      perPage: PER_PAGE.includes(String(r.a.perPage)) ? Number(r.a.perPage) : 10,
      hideAddButton: !r.a.create,
      hideImportButton: !io,
      allowExport: io,
      recordDisplayOption: r.a.open ? 'sameTab' : 'doNothing',
      ...(related ? { refField: related.name } : {}),
    }
  },
  summary: r =>
    r.t(`${K}.summary`, {
      module: r.module.name,
      perPage: PER_PAGE.includes(String(r.a.perPage)) ? r.a.perPage : '10',
      title: titleText(r),
    }),
}
