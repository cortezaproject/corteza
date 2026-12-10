import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { ref } from 'vue'
import PrimeVue from 'primevue/config'
import DataTable from 'primevue/datatable'
import Column from 'primevue/column'
import { compose } from '@planetcrust/human-js'

// Block options the list honours: the inline pencil follows `inlineEditFields`
// and Editable mode `editFields`; the timer refresh leaves unsaved work alone;
// an author's filter preset limited to roles is offered only to their members.

vi.mock('vue-router', () => ({
  useRoute: () => ({ name: 'page', params: {}, query: {} }),
  useRouter: () => ({ push: () => {}, resolve: () => ({}) }),
}))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))
vi.mock('./PageBlock.vue', () => ({
  default: {
    name: 'PageBlock',
    props: ['block', 'record'],
    emits: ['refreshBlock'],
    template: '<div><slot /><slot name="footer" /></div>',
  },
}))
vi.mock('./CBulkRecordEditModal.vue', () => ({ default: { template: '<div />' } }))
vi.mock('./CInlineFieldEditor.vue', () => ({
  default: {
    name: 'CInlineFieldEditor',
    props: ['field'],
    template: '<div class="editor" :data-field="field.name" />',
  },
}))
vi.mock('../Shared/AutomationButtons.vue', () => ({ default: { template: '<div />' } }))
vi.mock('../../Public/Record/Importer/index.vue', () => ({
  default: { template: '<div class="importer" />' },
}))
vi.mock('../../Public/Record/Exporter/index.vue', () => ({ default: { template: '<div />' } }))
vi.mock('../../Common/RecordListFilter.vue', () => ({
  default: { name: 'RecordListFilter', props: ['presets'], template: '<div class="filter" />' },
}))
vi.mock('@/reminders/store', () => ({ useReminderStore: () => ({}) }))

const stores = vi.hoisted(() => ({ modules: {} }))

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
    CPresencePill: { name: 'CPresencePill', template: '<div />' },
    CFieldViewer: {
      props: ['field', 'record'],
      template: '<span class="viewer" :data-field="field.name" />',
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
  useUserResolver: () => ({ resolveUsers: () => Promise.resolve() }),
  useModuleStore: () => ({ getByID: id => stores.modules[id] }),
  useRecordStore: () => ({
    resolveRecordLabels: () => Promise.resolve(),
    setNavigationIDs: () => {},
  }),
  usePageStore: () => ({ set: [] }),
}))

import RecordListBlock from './RecordListBlock.vue'

const deals = new compose.Module({
  moduleID: '100',
  namespaceID: '900',
  fields: [
    { fieldID: '501', name: 'name', kind: 'String', label: 'Name', canReadRecordValue: true },
    { fieldID: '502', name: 'stage', kind: 'String', label: 'Stage', canReadRecordValue: true },
  ],
})

let recordListCancellable

beforeEach(() => {
  localStorage.clear()
  stores.modules = { 100: deals }
  recordListCancellable = vi.fn(() => ({
    cancel: () => {},
    response: () =>
      Promise.resolve({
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
            ],
          },
        ],
      }),
  }))
})

function mountList(extra = {}, { roles = [], preview = false } = {}) {
  return mount(RecordListBlock, {
    props: {
      block: {
        blockID: 'B1',
        kind: 'RecordList',
        options: {
          moduleID: '100',
          fields: ['name', 'stage'],
          hideConfigureFieldsButton: true,
          ...extra,
        },
      },
      namespace: { namespaceID: '900' },
      page: { pageID: 'P1' },
    },
    global: {
      plugins: [[PrimeVue, { unstyled: true }]],
      components: { DataTable, Column },
      stubs: {
        Button: { props: ['icon'], template: '<button :data-icon="icon" />' },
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
        $Auth: { user: { userID: '7', roles } },
        ...(preview ? { blockPreview: true } : {}),
      },
    },
  })
}

// The pencil beside a column's value in the first row, if any
function pencil(w, field) {
  const viewer = w.findAll('.viewer').find(v => v.attributes('data-field') === field)
  const button = viewer.element.parentElement.querySelector('[data-icon="pi pi-pencil"]')
  return button
}

const editors = w => w.findAll('.editor').map(e => e.attributes('data-field'))

describe('RecordListBlock inline edit fields', () => {
  it('offers the inline pencil only on the inline edit fields', async () => {
    const w = mountList({ inlineRecordEditEnabled: true, inlineEditFields: ['stage'] })
    await flushPromises()
    expect(pencil(w, 'stage')).not.toBeNull()
    expect(pencil(w, 'name')).toBeNull()
  })

  it('offers the inline pencil on every column when no inline edit field is picked', async () => {
    const w = mountList({ inlineRecordEditEnabled: true, inlineEditFields: [] })
    await flushPromises()
    expect(pencil(w, 'stage')).not.toBeNull()
    expect(pencil(w, 'name')).not.toBeNull()
  })

  it('reads inline edit fields stored as field IDs or objects', async () => {
    const w = mountList({ inlineRecordEditEnabled: true, inlineEditFields: ['502'] })
    await flushPromises()
    expect(pencil(w, 'stage')).not.toBeNull()
    expect(pencil(w, 'name')).toBeNull()

    const o = mountList({ inlineRecordEditEnabled: true, inlineEditFields: [{ name: 'name' }] })
    await flushPromises()
    expect(pencil(o, 'name')).not.toBeNull()
    expect(pencil(o, 'stage')).toBeNull()
  })

  it('leaves the inline pencil alone when only Editable mode picks fields', async () => {
    const w = mountList({ inlineRecordEditEnabled: true, editFields: ['name'] })
    await flushPromises()
    expect(pencil(w, 'stage')).not.toBeNull()
    expect(pencil(w, 'name')).not.toBeNull()
  })

  it('keeps Editable mode on its own edit fields', async () => {
    const w = mountList({
      editable: true,
      editFields: ['name'],
      inlineRecordEditEnabled: true,
      inlineEditFields: ['stage'],
    })
    await flushPromises()
    expect(editors(w)).toEqual(['name'])
    expect(pencil(w, 'stage')).not.toBeNull()
  })
})

describe('RecordListBlock timed refresh', () => {
  const tick = async w => {
    w.findComponent({ name: 'PageBlock' }).vm.$emit('refreshBlock')
    await flushPromises()
  }

  async function mounted() {
    const w = mountList({ inlineRecordEditEnabled: true })
    await flushPromises()
    return w
  }

  it('refreshes from the refresh button even over an inline edit', async () => {
    const w = await mounted()
    pencil(w, 'stage').click()
    await flushPromises()

    const calls = recordListCancellable.mock.calls.length
    w.findComponent({ name: 'PageBlock' }).vm.$emit('refreshBlock', { manual: true })
    await flushPromises()
    expect(recordListCancellable.mock.calls.length).toBe(calls + 1)
  })

  it('refreshes when nothing is pending', async () => {
    const w = await mounted()
    const calls = recordListCancellable.mock.calls.length
    await tick(w)
    expect(recordListCancellable.mock.calls.length).toBe(calls + 1)
  })

  it('skips the refresh while a cell is being edited inline', async () => {
    const w = await mounted()
    pencil(w, 'stage').click()
    await flushPromises()
    expect(editors(w)).toEqual(['stage'])

    const calls = recordListCancellable.mock.calls.length
    await tick(w)
    expect(recordListCancellable.mock.calls.length).toBe(calls)
    expect(editors(w)).toEqual(['stage'])
  })

  it('skips the refresh over unsaved changes and keeps them', async () => {
    const w = await mounted()
    pencil(w, 'stage').click()
    await flushPromises()
    w.findComponent({ name: 'CInlineFieldEditor' }).vm.$emit('update:model-value', 'Lost')
    await flushPromises()
    const state = w.vm.$.setupState
    state.activeInlineEdits.clear()
    expect(Object.keys(state.dirtyRecords)).toEqual(['1'])

    const calls = recordListCancellable.mock.calls.length
    await tick(w)
    expect(recordListCancellable.mock.calls.length).toBe(calls)
    expect(Object.keys(state.dirtyRecords)).toEqual(['1'])
  })

  it('skips the refresh over staged files', async () => {
    const w = await mounted()
    w.vm.$.setupState.stagedFiles.set('1', {})

    const calls = recordListCancellable.mock.calls.length
    await tick(w)
    expect(recordListCancellable.mock.calls.length).toBe(calls)
  })

  it('skips the refresh while rows are selected, and resumes once they are not', async () => {
    const w = await mounted()
    const state = w.vm.$.setupState
    state.selectedRecords = [state.records[0]]
    await flushPromises()

    const calls = recordListCancellable.mock.calls.length
    await tick(w)
    expect(recordListCancellable.mock.calls.length).toBe(calls)
    expect(state.selectedRecords).toHaveLength(1)

    state.selectedRecords = []
    await tick(w)
    expect(recordListCancellable.mock.calls.length).toBe(calls + 1)
  })
})

describe('RecordListBlock filter preset roles', () => {
  const filterPresets = [
    { name: 'Everyone', filter: [] },
    { name: 'Sales', roles: ['R1'], filter: [] },
    { name: 'Finance', roles: ['R2', 'R3'], filter: [] },
    { name: 'Open roles', roles: [], filter: [] },
  ]

  const presetNames = w =>
    w
      .findComponent({ name: 'RecordListFilter' })
      .props('presets')
      .map(p => p.name)

  it('offers a role-limited preset only to members of one of its roles', async () => {
    const w = mountList({ filterPresets }, { roles: ['R1'] })
    await flushPromises()
    expect(presetNames(w)).toEqual(['Everyone', 'Sales', 'Open roles'])
  })

  it('offers only the unlimited presets to a user in none of the roles', async () => {
    const w = mountList({ filterPresets }, { roles: ['R9'] })
    await flushPromises()
    expect(presetNames(w)).toEqual(['Everyone', 'Open roles'])
  })

  it('matches any of the preset roles', async () => {
    const w = mountList({ filterPresets }, { roles: ['R3'] })
    await flushPromises()
    expect(presetNames(w)).toEqual(['Everyone', 'Finance', 'Open roles'])
  })
})

describe('RecordListBlock in the builder preview', () => {
  const writing = {
    inlineRecordEditEnabled: true,
    inlineEditFields: ['stage'],
    bulkRecordEditEnabled: true,
  }
  const plus = w => w.find('[data-icon="pi pi-plus"]').exists()
  const checkboxes = w => w.findAll('input[type="checkbox"]').length

  beforeEach(() => {
    deals.canCreateRecord = true
    deals.canImportRecords = true
  })

  it('offers adding, importing, selecting and inline edit on a page', async () => {
    const w = mountList(writing)
    await flushPromises()
    expect(plus(w)).toBe(true)
    expect(w.find('.importer').exists()).toBe(true)
    expect(checkboxes(w)).toBeGreaterThan(0)
    expect(pencil(w, 'stage')).not.toBeNull()
  })

  it('offers none of them in the preview, and still lists the records', async () => {
    const w = mountList(writing, { preview: true })
    await flushPromises()
    expect(w.findAll('.viewer').length).toBeGreaterThan(0)
    expect(plus(w)).toBe(false)
    expect(w.find('.importer').exists()).toBe(false)
    expect(checkboxes(w)).toBe(0)
    expect(pencil(w, 'stage')).toBeNull()
  })

  it('has no editable cells in the preview of an Editable list', async () => {
    const w = mountList({ editable: true, editFields: ['name', 'stage'] }, { preview: true })
    await flushPromises()
    expect(editors(w)).toEqual([])
  })
})
