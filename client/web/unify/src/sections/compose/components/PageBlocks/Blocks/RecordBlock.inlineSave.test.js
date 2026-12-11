import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { ref, computed, toValue } from 'vue'

// An inline save sends a copy of the record with the edited values in it. The
// record the block shows — the page's own, a referenced one, or the block's own
// off a record page — takes them only from a save that succeeded, so a refused
// or cancelled edit leaves it as it was loaded.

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
  // Pass-through conflict; its options are kept so a test can read the stamp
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
    CFieldMessage: { template: '<small class="field-message"><slot /></small>' },
    CFieldViewer: {
      props: ['field', 'record'],
      template:
        '<div class="viewer" :data-field="field.name" :data-value="String(record.values[field.name])" />',
    },
    CFieldEditor: {
      props: ['field', 'modelValue'],
      emits: ['update:modelValue'],
      template:
        '<div class="editor" :data-field="field.name" :data-value="String(modelValue)"' +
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
    },
  },
}))

import RecordBlock from './RecordBlock.vue'

const NAME = { fieldID: 'F-name', name: 'name', label: 'Name', kind: 'String' }
const NOTE = { fieldID: 'F-note', name: 'note', label: 'Note', kind: 'String' }
const ACCOUNT = { fieldID: 'F-account', name: 'account', label: 'Account', kind: 'Record' }

function makeRecord(recordID, moduleID, values, updatedAt = '2026-10-01T00:00:00Z') {
  return {
    recordID,
    moduleID,
    values,
    updatedAt,
    setValue(name, value) {
      this.values[name] = value
    },
    clone() {
      return makeRecord(this.recordID, this.moduleID, { ...this.values }, this.updatedAt)
    },
  }
}

// A refusal the server sends for a value: it names the field it is about
const refusal = field => ({
  message: 'invalid',
  details: [{ message: 'value is required', meta: { field } }],
})

let pageRecord
let refRecord
let ctx

beforeEach(() => {
  vi.clearAllMocks()
  route.params = { recordID: 'P-rec' }
  pageModule = { moduleID: 'M-page', namespaceID: 'N1', fields: [NAME, NOTE, ACCOUNT] }
  refModule = { moduleID: 'M-ref', namespaceID: 'N1', fields: [NAME, NOTE] }
  pageRecord = makeRecord('P-rec', 'M-page', { name: 'Loaded', note: 'Kept', account: 'R-ref' })
  refRecord = makeRecord('R-ref', 'M-ref', { name: 'Loaded', note: 'Kept' })
  recordStore.findByID.mockImplementation(async ({ recordID }) =>
    recordID === 'R-ref' ? refRecord : pageRecord,
  )
  recordStore.update.mockImplementation(async rec =>
    makeRecord(rec.recordID, rec.moduleID, { ...rec.values }, '2026-10-02T00:00:00Z'),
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

function mountBlock({ options = {}, withCtx = true } = {}) {
  const provide = {
    $ComposeAPI: {},
    $SystemAPI: { expressionEvaluate: vi.fn(async () => ({})) },
    $Auth: { user: { userID: 'U1' } },
    $toast: {
      toastSuccess: vi.fn(),
      toastWarning: vi.fn(),
      toastDanger: vi.fn(),
      toastErrorHandler: () => vi.fn(),
    },
  }
  if (withCtx) provide.recordViewContext = ctx
  return mount(RecordBlock, {
    props: {
      block: {
        blockID: 'B1',
        kind: 'Record',
        options: { fields: [], inlineRecordEditEnabled: true, ...options },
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
      provide,
    },
  })
}

const fieldItem = (w, name) =>
  w.findAll('.field-item').find(el => el.find(`[data-field="${name}"]`).exists())

async function editField(w, name) {
  await fieldItem(w, name)
    .find('button[title="block.record.inlineEdit.button.title"]')
    .trigger('click')
  await w.find(`.editor[data-field="${name}"]`).trigger('click')
}

async function save(w) {
  await w.find('.btn[data-icon="pi pi-check"]').trigger('click')
  await flushPromises()
}

async function cancel(w) {
  await w.find('.btn[data-icon="pi pi-times"]').trigger('click')
  await flushPromises()
}

const viewerValue = (w, name) => w.find(`.viewer[data-field="${name}"]`).attributes('data-value')

describe('RecordBlock inline save on the page record', () => {
  it('leaves the page record as loaded when the save is refused and cancelled', async () => {
    recordStore.update.mockRejectedValueOnce(refusal('name'))
    const w = mountBlock()
    await flushPromises()

    await editField(w, 'name')
    await save(w)

    expect(pageRecord.values.name).toBe('Loaded')
    // The refusal sits under the field still being edited, its value kept
    expect(w.find('.editor[data-field="name"]').attributes('data-value')).toBe('Edited')
    expect(fieldItem(w, 'name').find('.field-message').text()).toBe('value is required')

    await cancel(w)

    expect(pageRecord.values.name).toBe('Loaded')
    expect(viewerValue(w, 'name')).toBe('Loaded')
    expect(ctx.adoptSaved).not.toHaveBeenCalled()
  })

  it('sends only the field edited next, not the one refused before', async () => {
    recordStore.update.mockRejectedValueOnce(refusal('name'))
    const w = mountBlock()
    await flushPromises()

    await editField(w, 'name')
    await save(w)
    await cancel(w)

    await editField(w, 'note')
    await save(w)

    expect(recordStore.update).toHaveBeenCalledTimes(2)
    const sent = recordStore.update.mock.calls[1][0]
    expect(sent.values).toEqual({ name: 'Loaded', note: 'Edited', account: 'R-ref' })
  })

  it('sends a copy carrying the loaded stamp and hands the response to the page', async () => {
    const w = mountBlock()
    await flushPromises()

    await editField(w, 'note')
    expect(conflictOptions.stamp()).toBe('2026-10-01T00:00:00Z')
    await save(w)

    const sent = recordStore.update.mock.calls[0][0]
    expect(sent).not.toBe(pageRecord)
    expect(sent.values.note).toBe('Edited')
    expect(pageRecord.values.note).toBe('Kept')

    expect(ctx.adoptSaved).toHaveBeenCalledTimes(1)
    const adopted = ctx.adoptSaved.mock.calls[0][0]
    expect(adopted.values.note).toBe('Edited')
    expect(adopted.updatedAt).toBe('2026-10-02T00:00:00Z')
    expect(w.find('.editor').exists()).toBe(false)
  })

  it('overwrites with the values still being edited', async () => {
    recordStore.update.mockRejectedValueOnce(refusal('note'))
    const w = mountBlock()
    await flushPromises()

    await editField(w, 'note')
    await save(w)
    expect(pageRecord.values.note).toBe('Kept')

    // The conflict dialog's Overwrite runs the same save again
    await w.findComponent({ name: 'CSaveConflictDialog' }).vm.$emit('overwrite')
    await flushPromises()

    expect(recordStore.update).toHaveBeenCalledTimes(2)
    expect(recordStore.update.mock.calls[1][0].values.note).toBe('Edited')
    expect(ctx.adoptSaved).toHaveBeenCalledTimes(1)
  })
})

describe('RecordBlock inline save on a referenced record', () => {
  it('leaves the referenced record as loaded when the save is refused and cancelled', async () => {
    recordStore.update.mockRejectedValueOnce(refusal('name'))
    const w = mountBlock({
      options: { fields: [], referenceField: 'F-account', referenceModuleID: 'M-ref' },
    })
    await flushPromises()
    expect(viewerValue(w, 'name')).toBe('Loaded')

    await editField(w, 'name')
    await save(w)
    await cancel(w)

    expect(refRecord.values.name).toBe('Loaded')
    expect(viewerValue(w, 'name')).toBe('Loaded')

    await editField(w, 'note')
    await save(w)

    expect(recordStore.update.mock.calls[1][0].values).toEqual({ name: 'Loaded', note: 'Edited' })
    expect(viewerValue(w, 'note')).toBe('Edited')
    expect(ctx.adoptSaved).not.toHaveBeenCalled()
  })
})

describe('RecordBlock inline save off a record page', () => {
  it('leaves its own record as loaded when the save is refused and cancelled', async () => {
    recordStore.update.mockRejectedValueOnce(refusal('name'))
    const w = mountBlock({ withCtx: false })
    await flushPromises()
    expect(viewerValue(w, 'name')).toBe('Loaded')

    await editField(w, 'name')
    await save(w)
    await cancel(w)

    expect(pageRecord.values.name).toBe('Loaded')
    expect(viewerValue(w, 'name')).toBe('Loaded')

    await editField(w, 'note')
    await save(w)

    expect(recordStore.update.mock.calls[1][0].values.name).toBe('Loaded')
    expect(viewerValue(w, 'note')).toBe('Edited')
  })
})
