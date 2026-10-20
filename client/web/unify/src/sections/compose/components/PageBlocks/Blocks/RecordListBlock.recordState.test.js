import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { ref } from 'vue'
import PrimeVue from 'primevue/config'
import DataTable from 'primevue/datatable'
import Column from 'primevue/column'
import { compose } from '@planetcrust/human-js'
import { recordListRecordStateStorageKey } from '../../../lib/record-filter'

// Which record state the list is on is the toolbar switch's choice: it is
// fetched as the report's `deleted` flag, kept in browser storage beside the
// filter, and left alone by Reset filter.

vi.mock('vue-router', () => ({
  useRoute: () => ({ name: 'page', params: {}, query: {} }),
  useRouter: () => ({ push: () => {}, resolve: () => ({}) }),
}))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))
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
// A native select so a test can pick a segment the way a user does
vi.mock('@/sections/project/components/ScopeSegment.vue', () => ({
  default: {
    name: 'ScopeSegment',
    props: ['options', 'modelValue', 'testId'],
    emits: ['update:modelValue'],
    template: `<select :data-test-id="testId" :value="modelValue" @change="$emit('update:modelValue', $event.target.value)">
      <option v-for="o in options" :key="o.key" :value="o.key">{{ o.label }}</option>
    </select>`,
  },
}))
vi.mock('@/sections/compose/stores/reminder', () => ({ useReminderStore: () => ({}) }))

const stores = vi.hoisted(() => ({ modules: {} }))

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

const accounts = new compose.Module({
  moduleID: '100',
  namespaceID: '900',
  fields: [{ name: 'name', kind: 'String', label: 'Name', canReadRecordValue: true }],
})

const STORAGE_KEY = recordListRecordStateStorageKey('P1', 'B1')

let recordListCancellable
// Drill-down handlers the list registered, by event name
let handlers

beforeEach(() => {
  localStorage.clear()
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

const lastCall = () => recordListCancellable.mock.calls.at(-1)[0]
const filter = w => w.findComponent({ name: 'RecordListFilter' })
const segment = w => w.find('select[data-test-id="record-state"]')
const pick = (w, state) => segment(w).setValue(state)

describe('RecordListBlock record state', () => {
  it('offers the switch in the toolbar, on existing records, with no trash toggle', async () => {
    const w = mountList()
    await flushPromises()
    expect(segment(w).element.value).toBe('existing')
    expect(w.find('button[data-icon="pi pi-trash"]').exists()).toBe(false)
    expect(lastCall().deleted).toBe(0)
  })

  it('has no switch when the block does not offer it', async () => {
    const w = mountList({ showDeletedRecordsOption: false })
    await flushPromises()
    expect(segment(w).exists()).toBe(false)
  })

  it('fetches deleted records as soon as Deleted is picked, and remembers it', async () => {
    const w = mountList()
    await flushPromises()
    await pick(w, 'deleted')
    await flushPromises()
    expect(lastCall().deleted).toBe(2)
    expect(segment(w).element.value).toBe('deleted')
    expect(localStorage.getItem(STORAGE_KEY)).toBe('deleted')
  })

  it('puts the list back on existing records when Existing is picked', async () => {
    const w = mountList()
    await flushPromises()
    await pick(w, 'deleted')
    await flushPromises()
    await pick(w, 'existing')
    await flushPromises()
    expect(lastCall().deleted).toBe(0)
    expect(localStorage.getItem(STORAGE_KEY)).toBeNull()
  })

  it('leaves the choice alone on Reset filter', async () => {
    const w = mountList()
    await flushPromises()
    await pick(w, 'deleted')
    await flushPromises()
    filter(w).vm.$emit('reset')
    await flushPromises()
    expect(lastCall().deleted).toBe(2)
    expect(segment(w).element.value).toBe('deleted')
    expect(localStorage.getItem(STORAGE_KEY)).toBe('deleted')
  })

  it('restores a stored choice on load', async () => {
    localStorage.setItem(STORAGE_KEY, 'deleted')
    const w = mountList()
    await flushPromises()
    expect(lastCall().deleted).toBe(2)
    expect(segment(w).element.value).toBe('deleted')
  })

  it('ignores a stored choice when the list no longer offers it', async () => {
    localStorage.setItem(STORAGE_KEY, 'deleted')
    const w = mountList({ showDeletedRecordsOption: false })
    await flushPromises()
    expect(lastCall().deleted).toBe(0)
  })

  it("takes a deleted-only metric tile as the switch's own choice", async () => {
    const w = mountList()
    await flushPromises()
    handlers['drill-down-recordList:B1']({ name: 'Deleted', prefilter: '', deleted: 2 })
    await flushPromises()
    expect(lastCall().deleted).toBe(2)
    expect(segment(w).element.value).toBe('deleted')
    expect(w.findAll('.chip')).toHaveLength(0)
    expect(localStorage.getItem(STORAGE_KEY)).toBe('deleted')
  })

  it('puts the switch back on existing with the all-records tile', async () => {
    const w = mountList()
    await flushPromises()
    handlers['drill-down-recordList:B1']({ name: 'Deleted', prefilter: '', deleted: 2 })
    await flushPromises()
    handlers['drill-down-recordList:B1']({ name: 'All', prefilter: '', deleted: 0 })
    await flushPromises()
    expect(lastCall().deleted).toBe(0)
    expect(segment(w).element.value).toBe('existing')
    expect(localStorage.getItem(STORAGE_KEY)).toBeNull()
  })
})
