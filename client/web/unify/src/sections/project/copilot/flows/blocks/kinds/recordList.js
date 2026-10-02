import { choiceField, moduleField, textField, titleText } from '../engine'

// Flow 6.17, RecordList: a module's records as a table, with the record
// page its rows open set up with it when the module has none.

const K = 'project.console.copilot.blocks.kinds.RecordList'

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
    return {
      moduleID: r.module.moduleID,
      fields: [],
      perPage: PER_PAGE.includes(String(r.a.perPage)) ? Number(r.a.perPage) : 10,
      hideAddButton: !r.a.create,
      hideImportButton: !io,
      allowExport: io,
      enableRecordPageNavigation: !!r.a.open,
    }
  },
  summary: r =>
    r.t(`${K}.summary`, {
      module: r.module.name,
      perPage: PER_PAGE.includes(String(r.a.perPage)) ? r.a.perPage : '10',
      title: titleText(r),
    }),
}
