import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { ref, computed, toValue } from 'vue'

// A value that links to another record opens it on click; the block tells each
// field viewer how, through its extra options.

const route = { name: 'page.record', params: { recordID: 'R1' } }

vi.mock('vue-router', () => ({ useRoute: () => route }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))
vi.mock('./PageBlock.vue', () => ({
  default: { props: ['block', 'namespace'], template: '<div><slot /></div>' },
}))

const moduleStore = { getByID: () => module_ }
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
  components: {
    CSaveConflictDialog: { name: 'CSaveConflictDialog', template: '<div />' },
    CPresencePill: { name: 'CPresencePill', template: '<div />' },
    CFieldViewer: {
      name: 'CFieldViewer',
      props: ['field', 'record', 'extraOptions'],
      template: '<div class="viewer" :data-field="field.name" />',
    },
    CFieldEditor: {
      props: ['field', 'modelValue'],
      emits: ['update:modelValue'],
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
  options: { moduleID: 'M1' },
}

let module_
let record

beforeEach(() => {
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

function mountBlock(options = {}) {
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
          mode: computed(() => 'view'),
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
