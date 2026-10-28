import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { ref } from 'vue'
import PrimeVue from 'primevue/config'
import DataTable from 'primevue/datatable'
import Column from 'primevue/column'
import { compose } from '@planetcrust/human-js'

// Lookup columns: the list asks the server to expand the shown paths, draws
// what comes back through the target field, keeps it out of the records, and
// never sorts on a path.

vi.mock('vue-router', () => ({
  useRoute: () => ({ name: 'page', params: {}, query: {} }),
  useRouter: () => ({ push: () => {}, resolve: () => ({}) }),
}))
vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (k, a) => (a && typeof a === 'object' && a.source ? `${a.source} › ${a.target}` : k),
  }),
}))
vi.mock('./PageBlock.vue', () => ({
  default: { props: ['block', 'record'], template: '<div><slot /><slot name="footer" /></div>' },
}))
vi.mock('./CBulkRecordEditModal.vue', () => ({ default: { template: '<div />' } }))
vi.mock('./CInlineFieldEditor.vue', () => ({ default: { template: '<div />' } }))
vi.mock('../Shared/AutomationButtons.vue', () => ({ default: { template: '<div />' } }))
vi.mock('../../Public/Record/Importer/index.vue', () => ({ default: { template: '<div />' } }))
vi.mock('../../Public/Record/Exporter/index.vue', () => ({ default: { template: '<div />' } }))
vi.mock('../../Common/RecordListFilter.vue', () => ({
  default: { name: 'RecordListFilter', props: ['pathFields'], template: '<div class="filter" />' },
}))
vi.mock('@/sections/compose/stores/reminder', () => ({ useReminderStore: () => ({}) }))

const stores = vi.hoisted(() => ({ modules: {}, resolveRecordLabels: null, resolveUsers: null }))

vi.mock('@planetcrust/human-vue', () => ({
  // Pass-through conflict and empty presence: neither is what this test asks.
  useSaveConflict: ({ save }) => ({
    run: () => save(undefined),
    overwrite: () => save(undefined),
    reload: vi.fn(),
    keepEditing: vi.fn(),
    open: ref(false),
    conflict: ref(null),
    busy: ref(false),
  }),
  usePresence: () => ({ others: ref([]), count: ref(0) }),
  components: {
    CSaveConflictDialog: { name: 'CSaveConflictDialog', template: '<div />' },
    CPresencePill: { name: 'CPresencePill', template: '<div />' },
    // The viewer as text: which field it drew and the values it was handed
    CFieldViewer: {
      props: ['field', 'record'],
      template: `<span class="viewer" :data-field="field.name" :data-kind="field.kind" :data-multi="String(!!field.isMulti)">{{ JSON.stringify(record.values?.[field.name] ?? null) }}</span>`,
    },
    CInputSearch: { template: '<input />' },
    CFieldPicker: { template: '<div />' },
    CPager: { template: '<div />' },
    CSegmented: { template: '<div />' },
  },
  useConfirmDelete: () => ({ confirmDelete: () => {} }),
  useGrowOnlyColumns: () => {},
  usePermissions: () => ({ open: () => {} }),
  useTableBusy: () => ({ masked: ref(false), sortingColumn: ref(null), sortStarted: () => {} }),
  useUserResolver: () => ({ resolveUsers: (...a) => stores.resolveUsers(...a) }),
  useModuleStore: () => ({ getByID: id => stores.modules[id] }),
  useRecordStore: () => ({
    resolveRecordLabels: (...a) => stores.resolveRecordLabels(...a),
    setNavigationIDs: () => {},
  }),
  usePageStore: () => ({ set: [] }),
}))

import RecordListBlock from './RecordListBlock.vue'

const accounts = new compose.Module({
  moduleID: '100',
  namespaceID: '900',
  fields: [
    { name: 'name', kind: 'String', label: 'Name', canReadRecordValue: true },
    { name: 'industry', kind: 'Select', label: 'Industry', canReadRecordValue: true },
    { name: 'manager', kind: 'User', label: 'Manager', canReadRecordValue: true },
  ],
})

const contacts = new compose.Module({
  moduleID: '200',
  namespaceID: '900',
  fields: [
    { name: 'name', kind: 'String', label: 'Name', canReadRecordValue: true },
    {
      name: 'account',
      kind: 'Record',
      label: 'Account',
      options: { moduleID: '100' },
      canReadRecordValue: true,
    },
    {
      name: 'related',
      kind: 'Record',
      label: 'Related',
      isMulti: true,
      options: { moduleID: '100' },
      canReadRecordValue: true,
    },
  ],
})

let recordListCancellable

beforeEach(() => {
  stores.modules = { 100: accounts, 200: contacts }
  stores.resolveRecordLabels = vi.fn(() => Promise.resolve())
  stores.resolveUsers = vi.fn(() => Promise.resolve())
  recordListCancellable = vi.fn(() => ({
    cancel: () => {},
    response: () =>
      Promise.resolve({
        filter: { total: 1 },
        set: [
          {
            recordID: '1',
            moduleID: '200',
            namespaceID: '900',
            values: [
              { name: 'name', value: 'Ann' },
              { name: 'account', value: '11' },
              { name: 'related', value: '11' },
              { name: 'related', value: '12' },
            ],
          },
        ],
        expanded: {
          1: {
            'account.industry': ['Tech'],
            'related.name': ['Shop Co', 'Bitworks'],
            'account.manager': ['u7'],
            'ownedBy.email': ['ann@x.io'],
          },
        },
      }),
  }))
})

function mountList(fields, extra = {}) {
  return mount(RecordListBlock, {
    props: {
      block: {
        blockID: 'B1',
        kind: 'RecordList',
        options: { moduleID: '200', fields, hideConfigureFieldsButton: true, ...extra },
      },
      namespace: { namespaceID: '900' },
      page: { pageID: 'P1' },
    },
    global: {
      plugins: [[PrimeVue, { unstyled: true }]],
      components: { DataTable, Column },
      stubs: {
        Button: true,
        Menu: true,
        Chip: true,
        Divider: true,
        Select: true,
        Dialog: true,
        Badge: true,
        'router-link': true,
      },
      directives: { tooltip: {}, ripple: {} },
      mocks: { $t: k => k },
      provide: {
        $ComposeAPI: { recordListCancellable, recordList: vi.fn() },
        $toast: { toastDanger: vi.fn() },
      },
    },
  })
}

const lastCall = () => recordListCancellable.mock.calls.at(-1)[0]

describe('RecordListBlock lookup columns', () => {
  it('asks for the shown paths and draws them through the target fields', async () => {
    const w = mountList(['name', 'account.industry', 'related.name', 'ownedBy.email'])
    await flushPromises()

    expect(lastCall().expand).toBe('account.industry,related.name,ownedBy.email')

    const headers = w.findAll('th').map(th => th.text())
    expect(headers).toEqual(
      expect.arrayContaining([
        'Account › Industry',
        'Related › Name',
        'field.system.ownedBy › block.recordList.lookupColumn.userProperty.email',
      ]),
    )

    const cell = (field, kind) =>
      w
        .findAll('.viewer')
        .find(v => v.attributes('data-field') === field && v.attributes('data-kind') === kind)

    expect(cell('industry', 'Select').text()).toBe('"Tech"')
    expect(cell('name', 'String').text()).toBe('"Ann"')
    const related = w
      .findAll('.viewer')
      .find(v => v.attributes('data-field') === 'name' && v.attributes('data-multi') === 'true')
    expect(related.text()).toBe('["Shop Co","Bitworks"]')
    expect(cell('email', 'Email').text()).toBe('"ann@x.io"')
  })

  it('keeps the expanded values out of the records', async () => {
    const w = mountList(['account.industry'])
    await flushPromises()
    const record = w.vm.$.setupState.records[0]
    expect(Object.keys(record.values)).not.toContain('account.industry')
    expect(JSON.stringify(record.values)).not.toContain('Tech')
  })

  it('sends no expand without path columns', async () => {
    mountList(['name'])
    await flushPromises()
    expect(lastCall()).not.toHaveProperty('expand')
  })

  it('resolves labels for a path whose target is a reference', async () => {
    mountList(['account.manager'])
    await flushPromises()
    expect(stores.resolveUsers).toHaveBeenCalledWith(['u7'])
  })

  it('offers no sorting on a path column and keeps paths out of the presort', async () => {
    const w = mountList(['name', 'account.industry'], { presort: 'account.industry DESC, name' })
    await flushPromises()

    expect(lastCall().sort).toBe('name')
    const sortable = w
      .findAll('th')
      .filter(th => th.attributes('data-p-sortable-column') === 'true')
    expect(sortable.map(th => th.attributes('data-field'))).toEqual(['name'])
  })

  it('hands the filterable path columns to the filter', async () => {
    const w = mountList(['name', 'account.industry', 'related.name'])
    await flushPromises()
    const fields = w.findComponent({ name: 'RecordListFilter' }).props('pathFields')
    expect(fields.map(f => f.name)).toEqual(['account.industry', 'related.name'])
  })
})
