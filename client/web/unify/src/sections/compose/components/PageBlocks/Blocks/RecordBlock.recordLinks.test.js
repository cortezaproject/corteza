import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { ref, computed, toValue } from 'vue'

// A value that links to another record opens it on click; the block tells each
// field viewer how, through its extra options.

const route = { name: 'page.record', params: { recordID: 'R1' } }

const { push, resolve, pages } = vi.hoisted(() => ({
  push: vi.fn(),
  resolve: vi.fn(r => ({ href: `/resolved/${r.params?.pageID}/${r.params?.recordID}` })),
  pages: [],
}))

vi.mock('vue-router', () => ({ useRoute: () => route, useRouter: () => ({ push, resolve }) }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))
vi.mock('./PageBlock.vue', () => ({
  default: { props: ['block', 'namespace'], template: '<div><slot /></div>' },
}))

// The module a related record would be created in, and whether the user may.
let relatedModule
const moduleStore = { getByID: id => (id === 'M2' ? relatedModule : module_) }
const recordStore = { findByID: vi.fn(), update: vi.fn(rec => Promise.resolve(rec)) }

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
  useUserResolver: () => ({ formatUser: u => u?.name || u?.userID || '', findCached: () => null }),
  useDeferredBusy: src => computed(() => !!toValue(src)),
  useModuleStore: () => moduleStore,
  useRecordStore: () => recordStore,
  usePageStore: () => ({ set: pages }),
  components: {
    CSaveConflictDialog: { name: 'CSaveConflictDialog', template: '<div />' },
    CPresencePill: { name: 'CPresencePill', template: '<div />' },
    CFieldViewer: {
      name: 'CFieldViewer',
      props: ['field', 'record', 'extraOptions'],
      template: '<div class="viewer" :data-field="field.name" />',
    },
    CFieldEditor: {
      name: 'CFieldEditor',
      props: ['field', 'modelValue', 'canAddRecord'],
      emits: ['update:modelValue', 'add-record'],
      template:
        '<div class="editor" :data-field="field.name" :data-value="String(modelValue)"' +
        " @click=\"$emit('update:modelValue', 'U-next')\" />",
    },
  },
}))

vi.mock('@planetcrust/human-js', () => ({
  compose: {
    Record: class {
      constructor() {
        this.values = {}
      }
    },
  },
}))

import RecordBlock from './RecordBlock.vue'

const TITLE = { fieldID: 'F-title', name: 'title', label: 'Title', kind: 'String' }
const RELATED = {
  fieldID: 'F-related',
  name: 'related',
  label: 'Related',
  kind: 'Record',
  options: { moduleID: 'M2' },
}

let module_
let record

beforeEach(() => {
  relatedModule = { moduleID: 'M2', canCreateRecord: true }
  pages.splice(0, pages.length, { pageID: 'P2', moduleID: 'M2' })
  push.mockClear()
  module_ = {
    moduleID: 'M1',
    namespaceID: 'N1',
    fields: [TITLE, RELATED],
    filterFields: names => [TITLE, RELATED].filter(f => names.includes(f.name)),
  }
  record = {
    recordID: 'R1',
    values: { title: 'Hello', related: 'R2' },
    setValue: vi.fn(),
    serialize: () => ({ recordID: 'R1', values: record.values }),
  }
})

function mountBlock(options = {}, mode = 'view') {
  return mount(RecordBlock, {
    props: {
      block: {
        blockID: 'B1',
        kind: 'Record',
        options: { fields: ['title', 'related'], ...options },
      },
      namespace: { namespaceID: 'N1' },
      page: { pageID: 'P1', moduleID: 'M1' },
    },
    global: {
      stubs: {
        Button: true,
        Select: true,
        ProgressSpinner: true,
        Skeleton: true,
        FormField: { template: '<div><slot :invalid="false" :error="null" /></div>' },
      },
      directives: { tooltip: {} },
      mocks: { $t: k => k },
      provide: {
        $ComposeAPI: {},
        $SystemAPI: { expressionEvaluate: vi.fn() },
        $Auth: { user: { userID: 'U1' } },
        $toast: { toastSuccess: vi.fn(), toastErrorHandler: () => vi.fn() },
        recordViewContext: {
          mode: computed(() => mode),
          record: ref(record),
          isNew: computed(() => false),
          isSaving: ref(false),
        },
      },
    },
  })
}

function relatedViewer(w) {
  return w
    .findAllComponents({ name: 'CFieldViewer' })
    .find(v => v.props('field').name === 'related')
}

describe('RecordBlock opening a related record', () => {
  it('opens related records in view mode by default', async () => {
    const w = mountBlock()
    await flushPromises()

    expect(relatedViewer(w).props('extraOptions')).toEqual({
      recordSelectorDisplayOption: 'sameTab',
      openRecordInEditMode: false,
    })
  })

  it('tells the viewer to open related records in edit mode when the block asks for it', async () => {
    const w = mountBlock({ openRecordInEditMode: true })
    await flushPromises()

    expect(relatedViewer(w).props('extraOptions')).toEqual({
      recordSelectorDisplayOption: 'sameTab',
      openRecordInEditMode: true,
    })
  })

  it.each(['newTab', 'modal'])(
    'tells the viewer to open related records the way the block asks (%s)',
    async displayOption => {
      const w = mountBlock({ recordSelectorDisplayOption: displayOption })
      await flushPromises()

      expect(relatedViewer(w).props('extraOptions')).toEqual({
        recordSelectorDisplayOption: displayOption,
        openRecordInEditMode: false,
      })
    },
  )
})

describe('RecordBlock adding a related record from the record selector', () => {
  const mountEditing = options => mountBlock(options, 'edit')

  function relatedEditor(w) {
    return w
      .findAllComponents({ name: 'CFieldEditor' })
      .find(e => e.props('field').name === 'related')
  }

  it('offers no add button unless the block asks for one', async () => {
    const w = mountEditing({})
    await flushPromises()
    expect(relatedEditor(w).props('canAddRecord')).toBe(false)
  })

  it('offers the add button on Record fields only', async () => {
    const w = mountEditing({ recordSelectorShowAddRecordButton: true })
    await flushPromises()
    expect(relatedEditor(w).props('canAddRecord')).toBe(true)
    const title = w
      .findAllComponents({ name: 'CFieldEditor' })
      .find(e => e.props('field').name === 'title')
    expect(title.props('canAddRecord')).toBe(false)
  })

  it('offers no add button when the related module has no record page', async () => {
    pages.splice(0, pages.length)
    const w = mountEditing({ recordSelectorShowAddRecordButton: true })
    await flushPromises()
    expect(relatedEditor(w).props('canAddRecord')).toBe(false)
  })

  it('offers no add button to a user who may not create related records', async () => {
    relatedModule.canCreateRecord = false
    const w = mountEditing({ recordSelectorShowAddRecordButton: true })
    await flushPromises()
    expect(relatedEditor(w).props('canAddRecord')).toBe(false)
  })

  it('opens a new related record in the same tab by default', async () => {
    const w = mountEditing({ recordSelectorShowAddRecordButton: true })
    await flushPromises()
    relatedEditor(w).vm.$emit('add-record')
    expect(push).toHaveBeenCalledWith({
      name: 'page.record',
      params: { pageID: 'P2', recordID: '0' },
    })
  })

  it('opens a new related record in a modal over the page', async () => {
    const w = mountEditing({
      recordSelectorShowAddRecordButton: true,
      recordSelectorAddRecordDisplayOption: 'modal',
    })
    await flushPromises()
    relatedEditor(w).vm.$emit('add-record')
    expect(push.mock.calls[0][0].query).toMatchObject({ recordPageID: 'P2', recordID: '0' })
  })

  it('opens a new related record in a new tab', async () => {
    const open = vi.spyOn(window, 'open').mockImplementation(() => null)
    const w = mountEditing({
      recordSelectorShowAddRecordButton: true,
      recordSelectorAddRecordDisplayOption: 'newTab',
    })
    await flushPromises()
    relatedEditor(w).vm.$emit('add-record')
    expect(open).toHaveBeenCalledWith('/resolved/P2/0')
    expect(push).not.toHaveBeenCalled()
    open.mockRestore()
  })
})
