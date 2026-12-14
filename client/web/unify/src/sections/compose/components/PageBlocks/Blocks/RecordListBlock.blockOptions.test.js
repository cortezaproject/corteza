import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { ref } from 'vue'
import PrimeVue from 'primevue/config'
import DataTable from 'primevue/datatable'
import Column from 'primevue/column'
import { compose } from '@planetcrust/human-js'

// Block options the list reads: summaries, page navigation, paging, the value
// click target, wrapped columns, perPage "All", the search mode, the legacy
// parent link, the reminder title, the builder's columns and the inline
// pencil's values dialog.

const tt = (k, p) => (p && typeof p === 'object' ? `${k}${JSON.stringify(p)}` : k)

vi.mock('vue-router', () => ({
  useRoute: () => ({ name: 'page', params: {}, query: {} }),
  useRouter: () => ({ push: (...a) => spies.push(...a), resolve: () => ({}) }),
}))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: tt }) }))
vi.mock('./PageBlock.vue', () => ({
  default: {
    name: 'PageBlock',
    props: ['block', 'record'],
    emits: ['refreshBlock'],
    template: '<div><slot /><div class="footer"><slot name="footer" /></div></div>',
  },
}))
vi.mock('./CBulkRecordEditModal.vue', () => ({
  default: {
    name: 'CBulkRecordEditModal',
    props: {
      visible: Boolean,
      allowAddField: Boolean,
      selectedFields: Array,
      target: Object,
      initialRecord: Object,
      modalTitle: String,
    },
    template: '<div />',
  },
}))
vi.mock('./CInlineFieldEditor.vue', () => ({
  default: {
    name: 'CInlineFieldEditor',
    props: ['field'],
    template: '<div class="editor" :data-field="field.name" />',
  },
}))
vi.mock('../Shared/AutomationButtons.vue', () => ({ default: { template: '<div />' } }))
vi.mock('../../Public/Record/Importer/index.vue', () => ({ default: { template: '<div />' } }))
vi.mock('../../Public/Record/Exporter/index.vue', () => ({ default: { template: '<div />' } }))
vi.mock('../../Common/RecordListFilter.vue', () => ({
  default: { name: 'RecordListFilter', props: ['presets'], template: '<div class="filter" />' },
}))

const spies = vi.hoisted(() => ({
  startCreate: null,
  growOptions: null,
  modules: {},
  pages: [],
  push: null,
}))

vi.mock('@/reminders/store', () => ({
  useReminderStore: () => ({ startCreate: (...a) => spies.startCreate(...a) }),
}))

vi.mock('@planetcrust/human-vue', () => ({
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
    CFieldViewer: {
      name: 'CFieldViewer',
      props: ['field', 'record', 'extraOptions'],
      template: '<span class="viewer" :data-field="field.name" />',
    },
    CInputSearch: { template: '<input />' },
    CFieldPicker: { template: '<div />' },
    CPager: { name: 'CPager', template: '<div class="pager" />' },
    CSegmented: { template: '<div />' },
  },
  useConfirmDelete: () => ({ confirmDelete: () => {} }),
  useGrowOnlyColumns: (root, sources, opts) => {
    spies.growOptions = opts
  },
  usePermissions: () => ({ open: () => {} }),
  useTableBusy: () => ({ masked: ref(false), sortingColumn: ref(null), sortStarted: () => {} }),
  useUserResolver: () => ({ resolveUsers: () => Promise.resolve() }),
  useModuleStore: () => ({ getByID: id => spies.modules[id] }),
  useRecordStore: () => ({
    resolveRecordLabels: () => Promise.resolve(),
    setNavigationIDs: () => {},
  }),
  usePageStore: () => ({ set: spies.pages }),
}))

import RecordListBlock from './RecordListBlock.vue'

const deals = new compose.Module({
  moduleID: '100',
  name: 'Deals',
  namespaceID: '900',
  fields: [
    { fieldID: '501', name: 'name', kind: 'String', label: 'Name', canReadRecordValue: true },
    { fieldID: '502', name: 'stage', kind: 'String', label: 'Stage', canReadRecordValue: true },
    { fieldID: '503', name: 'amount', kind: 'Number', label: 'Amount', canReadRecordValue: true },
    {
      fieldID: '504',
      name: 'account',
      kind: 'Record',
      label: 'Account',
      options: { moduleID: '300' },
      canReadRecordValue: true,
    },
  ],
})

let recordListCancellable
let reply

beforeEach(() => {
  localStorage.clear()
  spies.modules = { 100: deals }
  spies.startCreate = vi.fn()
  spies.growOptions = null
  spies.pages = []
  spies.push = vi.fn()
  reply = {
    filter: { total: 1 },
    set: [
      {
        recordID: '1',
        moduleID: '100',
        namespaceID: '900',
        canUpdateRecord: true,
        values: [
          { name: 'name', value: 'Big deal' },
          { name: 'stage', value: 'Won' },
          { name: 'account', value: '9' },
        ],
      },
    ],
  }
  recordListCancellable = vi.fn(() => ({
    cancel: () => {},
    response: () => Promise.resolve(reply),
  }))
})

const blockOf = extra => ({
  blockID: 'B1',
  kind: 'RecordList',
  options: {
    moduleID: '100',
    fields: ['name', 'stage'],
    hideConfigureFieldsButton: true,
    ...extra,
  },
})

function mountList(extra = {}, { roles = [], page = { pageID: 'P1' }, record } = {}) {
  return mount(RecordListBlock, {
    props: {
      block: blockOf(extra),
      namespace: { namespaceID: '900' },
      page,
      record,
    },
    global: {
      plugins: [[PrimeVue, { unstyled: true }]],
      components: { DataTable, Column },
      stubs: {
        Button: {
          props: ['icon', 'label'],
          template: '<button :data-icon="icon">{{ label }}<slot /></button>',
        },
        Menu: true,
        Chip: true,
        Divider: true,
        Select: true,
        Dialog: true,
        Badge: true,
        CFormGroup: true,
        InputText: true,
        'router-link': true,
      },
      directives: { tooltip: {}, ripple: {} },
      mocks: { $t: tt },
      provide: {
        $ComposeAPI: { recordListCancellable, recordList: vi.fn() },
        $toast: { toastDanger: vi.fn() },
        $Auth: { user: { userID: '7', roles } },
      },
    },
  })
}

const lastCall = () => recordListCancellable.mock.calls.at(-1)[0]
const footer = w => w.find('.footer')

describe('RecordListBlock summaries', () => {
  const summaries = [
    { label: 'Total', field: 'amount', metric: 'sum', roles: [] },
    { label: 'Finance only', field: 'amount', metric: 'avg', roles: ['R2'] },
    { label: 'Incomplete', field: '', metric: 'max', roles: [] },
  ]

  it('asks for the summaries the user may see and shows their values', async () => {
    reply.summaries = { 'sum amount': { name: 'sum', value: '42' } }
    const w = mountList({ summaries }, { roles: ['R1'] })
    await flushPromises()

    expect(JSON.parse(lastCall().summaries)).toEqual([{ name: 'sum', field: 'amount' }])
    const shown = w.findAll('[data-test-id="record-list-summary"]').map(s => s.text())
    expect(shown).toEqual(['Total:42'])
  })

  it('adds the summaries the user saved only while the block lets users add their own', async () => {
    localStorage.setItem(
      'recordListCustomSummaries-P1-B1',
      JSON.stringify([{ label: 'Mine', field: 'amount', metric: 'max' }]),
    )

    const off = mountList({ summaries: summaries.slice(0, 1) })
    await flushPromises()
    expect(JSON.parse(lastCall().summaries)).toHaveLength(1)
    expect(off.find('[data-test-id="record-list-summary-add"]').exists()).toBe(false)

    const on = mountList({ summaries: summaries.slice(0, 1), customSummaries: true })
    await flushPromises()
    expect(JSON.parse(lastCall().summaries)).toEqual([
      { name: 'sum', field: 'amount' },
      { name: 'max', field: 'amount' },
    ])
    expect(on.find('[data-test-id="record-list-summary-add"]').exists()).toBe(true)
  })

  it('stores a summary the user adds and asks for it', async () => {
    const w = mountList({ customSummaries: true })
    await flushPromises()
    const state = w.vm.$.setupState
    state.openCustomSummary()
    state.customSummaryDraft = { label: 'Top', field: 'amount', metric: 'max' }
    state.saveCustomSummary()
    await flushPromises()

    expect(JSON.parse(localStorage.getItem('recordListCustomSummaries-P1-B1'))).toEqual([
      { label: 'Top', field: 'amount', metric: 'max' },
    ])
    expect(JSON.parse(lastCall().summaries)).toEqual([{ name: 'max', field: 'amount' }])
  })

  it('sends no summaries when there are none', async () => {
    mountList()
    await flushPromises()
    expect(lastCall().summaries).toBeUndefined()
  })
})

describe('RecordListBlock page navigation', () => {
  it('asks for numbered pages and jumps by their cursors', async () => {
    reply.filter = {
      total: 45,
      nextPage: 'c2',
      pageNavigation: [
        { page: 1, items: 20, cursor: null },
        { page: 2, items: 20, cursor: 'c2' },
        { page: 3, items: 5, cursor: 'c3' },
      ],
    }
    const w = mountList({ fullPageNavigation: true })
    await flushPromises()

    expect(lastCall().incPageNavigation).toBe(true)
    const pages = () => w.findAll('[data-test-id="record-list-pages"] button').map(b => b.text())
    expect(pages()).toEqual(['1', '2', '3'])

    w.findAll('[data-test-id="record-list-pages"] button')[2].element.click()
    await flushPromises()
    expect(lastCall().pageCursor).toBe('c3')
    expect(lastCall().incPageNavigation).toBeUndefined()
    expect(w.vm.$.setupState.currentPageIndex).toBe(2)
    expect(w.vm.$.setupState.pageCursors).toEqual(['c2', 'c3'])
  })

  it('leaves a gap between the far pages', async () => {
    reply.filter = {
      total: 200,
      pageNavigation: Array.from({ length: 10 }, (_, i) => ({
        page: i + 1,
        items: 20,
        cursor: `c${i + 1}`,
      })),
    }
    const w = mountList({ fullPageNavigation: true })
    await flushPromises()
    expect(w.vm.$.setupState.pageLinks.map(l => (l.gap ? '…' : l.page))).toEqual([1, 2, 3, '…', 10])
  })

  it('keeps first, previous and next without full page navigation', async () => {
    const w = mountList()
    await flushPromises()
    expect(lastCall().incPageNavigation).toBeUndefined()
    expect(w.find('[data-test-id="record-list-pages"]').exists()).toBe(false)
    expect(w.findComponent({ name: 'CPager' }).exists()).toBe(true)
  })
})

describe('RecordListBlock paging footer', () => {
  it('says the range through the translation', async () => {
    const w = mountList()
    await flushPromises()
    expect(footer(w).text()).toContain(
      'block.recordList.pagination.showing{"from":1,"to":1,"count":1}',
    )
  })

  it('keeps the total when paging is hidden, without the page buttons', async () => {
    const w = mountList({ hidePaging: true })
    await flushPromises()
    expect(footer(w).text()).toContain('block.recordList.pagination.showing')
    expect(w.findComponent({ name: 'CPager' }).exists()).toBe(false)
  })

  it('drops the paging row once paging, the total and the page size picker are all off', async () => {
    const w = mountList({ hidePaging: true, showTotalCount: false })
    await flushPromises()
    expect(footer(w).text()).toBe('')
  })
})

describe('RecordListBlock perPage', () => {
  it('lists every record for a perPage of 0', async () => {
    reply.filter = { total: 3 }
    const w = mountList({ perPage: 0, showRecordPerPageOption: true })
    await flushPromises()
    expect(lastCall().limit).toBe(0)
    expect(footer(w).text()).toContain('{"from":1,"to":3,"count":3}')
    const sizes = w.vm.$.setupState.pageSizeOptions
    expect(sizes.at(-1)).toEqual({ value: 0, label: 'block.recordList.pagination.all' })
  })

  it('keeps the configured size', async () => {
    mountList({ perPage: 5 })
    await flushPromises()
    expect(lastCall().limit).toBe(5)
  })
})

describe('RecordListBlock cell viewers', () => {
  // TL;DR: cell viewers learn where a linked record opens, and that files
  // are drawn compact for a table cell.
  it('tells the viewers where a linked record opens and to keep files compact', async () => {
    const w = mountList({ recordSelectorDisplayOption: 'newTab' })
    await flushPromises()
    const viewer = w.findAllComponents({ name: 'CFieldViewer' })[0]
    expect(viewer.props('extraOptions')).toEqual({
      recordSelectorDisplayOption: 'newTab',
      fileSize: 'compact',
    })
  })

  it('wraps the columns textStyles names, by field name or ID', async () => {
    const w = mountList({ textStyles: { wrappedFields: ['name', '502'] } })
    await flushPromises()
    const cell = f =>
      w.findAll('.viewer').find(v => v.attributes('data-field') === f).element.parentElement
    expect(cell('name').className).toContain('whitespace-normal')
    expect(cell('stage').className).toContain('whitespace-normal')
    expect(spies.growOptions.flexible('name')).toBe(true)
    expect(spies.growOptions.flexible('stage')).toBe(true)

    const plain = mountList()
    await flushPromises()
    const plainCell = plain.findAll('.viewer')[0].element.parentElement
    expect(plainCell.className).not.toContain('whitespace-normal')
    expect(spies.growOptions.flexible('name')).toBe(false)
  })

  it('keeps a wrapped column at least 16rem wide', async () => {
    const w = mountList({ textStyles: { wrappedFields: ['name'] } })
    await flushPromises()
    const cell = f =>
      w.findAll('.viewer').find(v => v.attributes('data-field') === f).element.parentElement
    expect(cell('name').className).toContain('min-w-64')
    expect(cell('stage').className).not.toContain('min-w-64')
  })
})

describe('RecordListBlock column widths', () => {
  it('stretches only the last column, so the others sit at their content width', async () => {
    const w = mountList({ fields: ['name', 'stage', 'amount'] })
    await flushPromises()
    const widths = w
      .findAll('th[data-field]')
      .map(th => [th.attributes('data-field'), th.element.style.width])
    expect(widths).toEqual([
      ['name', ''],
      ['stage', ''],
      ['amount', '100%'],
    ])
  })

  it('never holds the stretched column at a measured width', async () => {
    mountList({ fields: ['name', 'stage', 'amount'] })
    await flushPromises()
    expect(spies.growOptions.flexible('amount')).toBe(true)
    expect(spies.growOptions.flexible('stage')).toBe(false)
  })
})

describe('RecordListBlock search mode', () => {
  it('searches on submit when the block stores no mode', async () => {
    const w = mountList()
    await flushPromises()
    expect(w.vm.$.setupState.searchSubmittable).toBe(true)
  })

  it('searches while typing only when the block says so', async () => {
    const w = mountList({ searchSubmitMode: 'typing' })
    await flushPromises()
    expect(w.vm.$.setupState.searchSubmittable).toBe(false)
  })
})

describe('RecordListBlock linkToParent', () => {
  const recordPage = { pageID: 'P1', moduleID: '300' }
  const record = { recordID: '42', moduleID: '300', values: {} }

  it("lists the page record's children through the field pointing at its module", async () => {
    mountList({ linkToParent: true }, { page: recordPage, record })
    await flushPromises()
    expect(lastCall().query).toContain('account')
    expect(lastCall().query).toContain('42')
  })

  it('lists every record without it', async () => {
    mountList({}, { page: recordPage, record })
    await flushPromises()
    expect(lastCall().query || '').not.toContain('account')
  })

  it('leaves an explicit refField alone', async () => {
    mountList({ linkToParent: true, refField: 'name' }, { page: recordPage, record })
    await flushPromises()
    expect(lastCall().query).not.toContain('account')
    expect(lastCall().query).toContain('name')
  })
})

describe('RecordListBlock reminders', () => {
  it('titles a reminder with the first filled column, columns stored as names', async () => {
    const w = mountList()
    await flushPromises()
    const state = w.vm.$.setupState
    state.createReminder(state.records[0])
    expect(spies.startCreate.mock.calls[0][0].payload.title).toBe('Big deal')
  })

  it('names the record link after the record, not after the button', async () => {
    spies.pages = [{ pageID: 'P9', moduleID: '100' }]
    const w = mountList()
    await flushPromises()
    const state = w.vm.$.setupState
    state.createReminder(state.records[0])
    expect(spies.startCreate.mock.calls[0][0].payload.link).toMatchObject({
      label: 'Big deal',
      params: { pageID: 'P9' },
    })
  })

  it('names the link of a record with empty columns after its module and ID', async () => {
    spies.pages = [{ pageID: 'P9', moduleID: '100' }]
    const w = mountList()
    await flushPromises()
    const state = w.vm.$.setupState
    state.createReminder({ recordID: '5550004012', values: {} })
    const { link } = spies.startCreate.mock.calls[0][0].payload
    expect(link.label).toBe('Deals …4012')
  })

  it('reads columns stored as objects too', async () => {
    const w = mountList({ fields: [{ name: 'stage' }] })
    await flushPromises()
    const state = w.vm.$.setupState
    state.createReminder(state.records[0])
    expect(spies.startCreate.mock.calls[0][0].payload.title).toBe('Won')
  })
})

describe('RecordListBlock builder columns', () => {
  it('follows a change of the block columns', async () => {
    const w = mountList()
    await flushPromises()
    expect(w.vm.$.setupState.columns.map(c => c.name)).toEqual(['name', 'stage'])

    await w.setProps({ block: blockOf({ fields: ['stage'] }) })
    await flushPromises()
    expect(w.vm.$.setupState.columns.map(c => c.name)).toEqual(['stage'])
  })
})

describe('RecordListBlock values dialog', () => {
  const pencil = (w, field) =>
    w
      .findAll('.viewer')
      .find(v => v.attributes('data-field') === field)
      .element.parentElement.querySelector('[data-icon="pi pi-pencil"]')
  const modals = w => w.findAllComponents({ name: 'CBulkRecordEditModal' })

  it('opens the record in the values dialog when fields may be added', async () => {
    const w = mountList({ inlineRecordEditEnabled: true, inlineRecordEditAllowAddField: true })
    await flushPromises()
    pencil(w, 'stage').click()
    await flushPromises()

    const [modal] = modals(w)
    expect(modal.props('visible')).toBe(true)
    expect(modal.props('allowAddField')).toBe(true)
    expect(modal.props('selectedFields')).toEqual(['stage'])
    expect(modal.props('target')).toEqual({ recordID: ['1'] })
    expect(w.findAll('.editor')).toHaveLength(0)
  })

  it('edits the cell in place otherwise', async () => {
    const w = mountList({ inlineRecordEditEnabled: true })
    await flushPromises()
    pencil(w, 'stage').click()
    await flushPromises()
    expect(modals(w)).toHaveLength(0)
    expect(w.findAll('.editor').map(e => e.attributes('data-field'))).toEqual(['stage'])
  })

  it('lets the bulk edit pick its fields', async () => {
    const w = mountList()
    await flushPromises()
    const state = w.vm.$.setupState
    state.selectedRecords = [state.records[0]]
    await flushPromises()
    const [bulk] = modals(w)
    expect(bulk.props('allowAddField')).toBe(true)
  })
})

describe('RecordListBlock linked record clicks', () => {
  const viewer = (w, field) => w.findAll('.viewer').find(v => v.attributes('data-field') === field)

  it("leaves a click on a linked record's value to the value, not the row", async () => {
    spies.pages = [{ pageID: 'RP', moduleID: '100' }]
    const w = mountList({ fields: ['name', 'account'], recordSelectorDisplayOption: 'modal' })
    await flushPromises()

    await viewer(w, 'account').trigger('click')
    expect(spies.push).not.toHaveBeenCalled()

    await viewer(w, 'name').trigger('click')
    expect(spies.push).toHaveBeenCalledWith(
      expect.objectContaining({ name: 'page.record', params: { pageID: 'RP', recordID: '1' } }),
    )
  })
})
