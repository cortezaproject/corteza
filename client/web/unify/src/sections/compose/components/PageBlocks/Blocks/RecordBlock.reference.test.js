import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { ref, computed, toValue } from 'vue'

// A reference block shows the record a Record field of the page's record points
// to — a record of another module. This file pins that it stays that record:
// an inline save and a stale-save reload touch it alone, never the page's, and
// an empty reference field draws an empty record rather than none.

const route = { name: 'page.record', params: { recordID: 'P-rec' } }

vi.mock('vue-router', () => ({ useRoute: () => route, useRouter: () => ({ push: () => {} }) }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))
vi.mock('./PageBlock.vue', () => ({
  default: { props: ['block', 'namespace'], template: '<div><slot /></div>' },
}))

let pageModule
let refModule
let conflictOptions

const moduleStore = {
  getByID: id => (id === 'M-page' ? pageModule : id === 'M-ref' ? refModule : null),
  findByID: vi.fn(async ({ moduleID }) => moduleStore.getByID(moduleID)),
}
const recordStore = { findByID: vi.fn(), update: vi.fn() }

vi.mock('@planetcrust/human-vue', () => ({
  // Pass-through conflict; its options are kept so a test can call reload
  useSaveConflict: options => {
    conflictOptions = options
    return {
      run: () => options.save(undefined),
      overwrite: () => options.save(undefined),
      reload: () => options.reload(),
      keepEditing: vi.fn(),
      open: ref(false),
      conflict: ref(null),
      busy: ref(false),
    }
  },
  usePresence: () => ({ others: ref([]), count: ref(0) }),
  useUserResolver: () => ({ formatUser: u => u?.name || u?.userID || '', findCached: () => null }),
  useDeferredBusy: src => computed(() => !!toValue(src)),
  useModuleStore: () => moduleStore,
  useRecordStore: () => recordStore,
  usePageStore: () => ({ set: [] }),
  components: {
    CSaveConflictDialog: { name: 'CSaveConflictDialog', template: '<div />' },
    CPresencePill: { name: 'CPresencePill', template: '<div />' },
    // Reads a system field off the record, the way the real viewers do
    CFieldViewer: {
      props: ['field', 'record'],
      template:
        '<div class="viewer" :data-field="field.name"' +
        ' :data-value="String(field.isSystem ? record[field.name] : record.values[field.name])" />',
    },
    CFieldEditor: {
      props: ['field', 'modelValue'],
      emits: ['update:modelValue'],
      template:
        '<div class="editor" :data-field="field.name"' +
        " @click=\"$emit('update:modelValue', 'Edited')\" />",
    },
  },
}))

vi.mock('@planetcrust/human-js', () => ({
  compose: {
    Record: class {
      constructor(mod, raw = {}) {
        if (!mod?.fields?.length) throw new Error('module has no fields')
        this.recordID = raw.recordID ?? '0'
        this.moduleID = mod.moduleID
        this.values = { ...(raw.values || {}) }
      }
      setValue(name, value) {
        this.values[name] = value
      }
      serialize() {
        return { recordID: this.recordID, values: this.values }
      }
    },
  },
}))

import RecordBlock from './RecordBlock.vue'

const NAME = { fieldID: 'F-name', name: 'name', label: 'Name', kind: 'String' }
const CREATED_AT = { name: 'createdAt', label: 'Created at', kind: 'DateTime', isSystem: true }

function makeRecord(recordID, moduleID, values) {
  return {
    recordID,
    moduleID,
    values,
    updatedAt: '2026-10-01T00:00:00Z',
    setValue(name, value) {
      this.values[name] = value
    },
    serialize() {
      return { recordID, values: this.values }
    },
    clone() {
      return makeRecord(recordID, moduleID, { ...this.values })
    },
  }
}

let pageRecord
let refRecord
let ctx

beforeEach(() => {
  vi.clearAllMocks()
  pageModule = {
    moduleID: 'M-page',
    namespaceID: 'N1',
    fields: [{ fieldID: 'F-account', name: 'account', label: 'Account', kind: 'Record' }],
  }
  refModule = {
    moduleID: 'M-ref',
    namespaceID: 'N1',
    fields: [NAME],
    filterFields: names => [NAME, CREATED_AT].filter(f => names.includes(f.name)),
  }
  pageRecord = makeRecord('P-rec', 'M-page', { account: 'R-ref' })
  refRecord = makeRecord('R-ref', 'M-ref', { name: 'Acme' })
  recordStore.findByID.mockImplementation(async () => refRecord)
  recordStore.update.mockImplementation(async rec =>
    makeRecord(rec.recordID, rec.moduleID, { ...rec.values }),
  )
  ctx = {
    mode: computed(() => 'view'),
    record: ref(pageRecord),
    isNew: computed(() => false),
    isSaving: ref(false),
    adoptSaved: vi.fn(),
    reload: vi.fn(),
  }
})

function mountBlock(options = {}) {
  return mount(RecordBlock, {
    props: {
      block: {
        blockID: 'B1',
        kind: 'Record',
        options: {
          fields: ['name', 'createdAt'],
          referenceField: 'F-account',
          referenceModuleID: 'M-ref',
          inlineRecordEditEnabled: true,
          inlineRecordCopyEnabled: true,
          ...options,
        },
      },
      namespace: { namespaceID: 'N1' },
      page: { pageID: 'P1', moduleID: 'M-page' },
    },
    global: {
      stubs: {
        Button: {
          props: ['icon'],
          emits: ['click'],
          template: '<button class="btn" :data-icon="icon" @click="$emit(\'click\')" />',
        },
        Select: true,
        ProgressSpinner: true,
        Skeleton: true,
        FormField: { template: '<div><slot :invalid="false" :error="null" /></div>' },
      },
      directives: { tooltip: {} },
      mocks: { $t: k => k },
      provide: {
        $ComposeAPI: {},
        $SystemAPI: { expressionEvaluate: vi.fn(async () => ({})) },
        $Auth: { user: { userID: 'U1' } },
        $toast: {
          toastSuccess: vi.fn(),
          toastWarning: vi.fn(),
          toastDanger: vi.fn(),
          toastErrorHandler: () => vi.fn(),
        },
        recordViewContext: ctx,
      },
    },
  })
}

const editButton = w => w.find('button[title="block.record.inlineEdit.button.title"]')
const copyButton = w => w.find('button[title="block.record.inlineCopy.button.title"]')
const viewerValue = (w, name) => w.find(`.viewer[data-field="${name}"]`).attributes('data-value')

describe('RecordBlock reference mode', () => {
  it('keeps an inline save on the referenced record, off the page record', async () => {
    const w = mountBlock()
    await flushPromises()
    expect(viewerValue(w, 'name')).toBe('Acme')

    await editButton(w).trigger('click')
    await w.find('.editor[data-field="name"]').trigger('click')
    await w.find('.btn[data-icon="pi pi-check"]').trigger('click')
    await flushPromises()

    expect(recordStore.update).toHaveBeenCalledTimes(1)
    expect(recordStore.update.mock.calls[0][0].recordID).toBe('R-ref')
    expect(ctx.adoptSaved).not.toHaveBeenCalled()
    expect(ctx.record.value.recordID).toBe('P-rec')
    expect(viewerValue(w, 'name')).toBe('Edited')
  })

  it('reloads the referenced record on a stale save, not the page record', async () => {
    mountBlock()
    await flushPromises()
    recordStore.findByID.mockClear()
    const fresh = makeRecord('R-ref', 'M-ref', { name: 'Theirs' })
    recordStore.findByID.mockImplementation(async () => fresh)

    await conflictOptions.reload()

    expect(ctx.reload).not.toHaveBeenCalled()
    expect(recordStore.findByID).toHaveBeenCalledWith(
      expect.objectContaining({ moduleID: 'M-ref', recordID: 'R-ref', force: true }),
    )
  })

  it('draws an empty record of the reference module when the field is empty', async () => {
    pageRecord.values.account = ''
    const w = mountBlock()
    await flushPromises()

    expect(w.find('.viewer[data-field="name"]').exists()).toBe(true)
    expect(viewerValue(w, 'name')).toBe('undefined')
    expect(w.find('.viewer[data-field="createdAt"]').exists()).toBe(true)
    expect(recordStore.findByID).not.toHaveBeenCalled()
  })

  it('offers no inline edit or copy on the empty record', async () => {
    pageRecord.values.account = ''
    const w = mountBlock()
    await flushPromises()

    expect(editButton(w).exists()).toBe(false)
    expect(copyButton(w).exists()).toBe(false)
  })

  it('draws an empty record when the page has no record yet', async () => {
    ctx.record.value = null
    const w = mountBlock()
    await flushPromises()

    expect(w.find('.viewer[data-field="createdAt"]').exists()).toBe(true)
    expect(editButton(w).exists()).toBe(false)
  })
})
