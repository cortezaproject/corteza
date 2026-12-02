import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { ref } from 'vue'
import PrimeVue from 'primevue/config'
import DataTable from 'primevue/datatable'
import Column from 'primevue/column'
import { compose } from '@planetcrust/human-js'

// A bulk delete asks first, naming how many records go and which of the
// selected ones stay because the person may not delete them, and sends only
// those they may; bulk edit shows for, and changes, only records they may
// change.

vi.mock('vue-router', () => ({
  useRoute: () => ({ name: 'page', params: {}, query: {} }),
  useRouter: () => ({ push: () => {}, resolve: () => ({}) }),
}))
vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (k, p) => (p ? `${k} ${JSON.stringify(p)}` : k) }),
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
  default: { name: 'RecordListFilter', emits: ['reset'], template: '<div class="filter" />' },
}))
vi.mock('@/reminders/store', () => ({ useReminderStore: () => ({}) }))

const stores = vi.hoisted(() => ({ modules: {}, confirm: null, bulkDelete: null }))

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
    CFieldViewer: { props: ['field', 'record'], template: '<span class="viewer" />' },
    CInputSearch: { template: '<input />' },
    CFieldPicker: { template: '<div />' },
    CPager: { template: '<div />' },
    // A native select so a test can pick a segment the way a user does
    CSegmented: {
      name: 'CSegmented',
      props: ['options', 'modelValue', 'optionValue', 'testId'],
      emits: ['update:modelValue'],
      template: `<select :data-test-id="testId" :value="modelValue" @change="$emit('update:modelValue', $event.target.value)">
        <option v-for="o in options" :key="o[optionValue]" :value="o[optionValue]">{{ o.label }}</option>
      </select>`,
    },
  },
  useConfirmDelete: () => ({ confirmDelete: o => (stores.confirm = o) }),
  useGrowOnlyColumns: () => {},
  usePermissions: () => ({ open: () => {} }),
  useTableBusy: () => ({ masked: ref(false), sortingColumn: ref(null), sortStarted: () => {} }),
  useUserResolver: () => ({ resolveUsers: () => Promise.resolve() }),
  useModuleStore: () => ({ getByID: id => stores.modules[id] }),
  useRecordStore: () => ({
    resolveRecordLabels: () => Promise.resolve(),
    setNavigationIDs: () => {},
    bulkDelete: (...a) => stores.bulkDelete(...a),
  }),
  usePageStore: () => ({ set: [] }),
}))

import RecordListBlock from './RecordListBlock.vue'

const accounts = new compose.Module({
  moduleID: '100',
  namespaceID: '900',
  fields: [{ name: 'name', kind: 'String', label: 'Name', canReadRecordValue: true }],
})

let recordListCancellable
// Drill-down handlers the list registered, by event name
let handlers

beforeEach(() => {
  localStorage.clear()
  stores.confirm = null
  stores.bulkDelete = vi.fn(async () => ({}))
  handlers = {}
  stores.modules = { 100: accounts }
  recordListCancellable = vi.fn(() => ({
    cancel: () => {},
    response: () => Promise.resolve({ filter: { total: 0 }, set: [] }),
  }))
})

function mountList(extra = {}) {
  return mount(RecordListBlock, {
    props: {
      block: {
        blockID: 'B1',
        kind: 'RecordList',
        options: {
          moduleID: '100',
          fields: ['name'],
          hideConfigureFieldsButton: true,
          showDeletedRecordsOption: true,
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
        Chip: {
          props: ['removable'],
          emits: ['remove'],
          template: '<span class="chip" @click="$emit(\'remove\')"><slot /></span>',
        },
        Menu: true,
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
        $eventBus: {
          on: (name, handler) => {
            handlers[name] = handler
            return () => {}
          },
        },
      },
    },
  })
}

const row = (id, name, { del = true, upd = true } = {}) => ({
  recordID: id,
  values: { name },
  canDeleteRecord: del,
  canUpdateRecord: upd,
})

const select = async (w, rows) => {
  w.vm.$.setupState.selectedRecords = rows
  await flushPromises()
}

describe('RecordListBlock bulk delete', () => {
  it('asks first, then deletes every selected record the person may delete', async () => {
    const w = mountList()
    await flushPromises()
    await select(w, [row('1', 'A'), row('2', 'B')])
    w.vm.$.setupState.deleteSelected()
    expect(stores.bulkDelete).not.toHaveBeenCalled()
    expect(stores.confirm.header).toContain('"count":2')
    expect(stores.confirm.message).toContain('bulkDelete.restore')
    stores.confirm.onConfirm()
    await flushPromises()
    expect(stores.bulkDelete.mock.calls[0][0].recordID).toEqual(['1', '2'])
  })

  it('names the selected records that stay and sends only the others', async () => {
    const w = mountList()
    await flushPromises()
    await select(w, [row('1', 'A'), row('2', 'Kept', { del: false }), row('3', 'C')])
    w.vm.$.setupState.deleteSelected()
    expect(stores.confirm.header).toContain('"count":3')
    expect(stores.confirm.message).toContain('someKept {"count":2,"selected":3}')
    expect(stores.confirm.message).toContain('keptNamed {"names":"“Kept”"}')
    expect(stores.confirm.acceptProps.label).toContain('"count":2')
    stores.confirm.onConfirm()
    await flushPromises()
    expect(stores.bulkDelete.mock.calls[0][0].recordID).toEqual(['1', '3'])
  })

  it('says nothing was deleted when the server refuses a whole-result delete', async () => {
    const w = mountList()
    await flushPromises()
    const toast = vi.fn()
    w.vm.$.setupState.$toast.toastErrorHandler = title => err => toast(title, err)
    await select(w, [row('1', 'A')])
    w.vm.$.setupState.selectedAllRecords = true
    w.vm.$.setupState.totalRecords = 40
    stores.bulkDelete = vi.fn(async () => {
      throw new Error('denied')
    })
    w.vm.$.setupState.deleteSelected()
    expect(stores.confirm.message).toContain('bulkDelete.allPages')
    stores.confirm.onConfirm()
    await flushPromises()
    expect(toast.mock.calls[0][0]).toBe('block.recordList.bulkDelete.refused')
  })
})

describe('RecordListBlock bulk edit', () => {
  it('shows only when some selected record may be changed, and changes only those', async () => {
    const w = mountList({ bulkRecordEditEnabled: true })
    await flushPromises()
    await select(w, [row('1', 'A', { upd: false })])
    expect(w.vm.$.setupState.canUpdateSelected).toBe(false)
    await select(w, [row('1', 'A', { upd: false }), row('2', 'B')])
    expect(w.vm.$.setupState.canUpdateSelected).toBe(true)
    expect(w.vm.$.setupState.bulkEditTarget).toEqual({ recordID: ['2'] })
  })
})
