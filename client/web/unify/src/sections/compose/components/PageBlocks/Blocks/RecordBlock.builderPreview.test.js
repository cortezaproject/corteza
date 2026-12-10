import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { ref, computed, toValue } from 'vue'

// In the page builder the canvas always shows a Record block as edited; the
// preview card picks view or edit through `blockPreviewMode`, and the block's
// field conditions are evaluated for that mode.

const route = { name: 'admin.pages.builder', params: {} }

vi.mock('vue-router', () => ({ useRoute: () => route, useRouter: () => ({ push: () => {} }) }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))
vi.mock('./PageBlock.vue', () => ({
  default: { props: ['block', 'namespace'], template: '<div><slot /></div>' },
}))

const moduleStore = { getByID: () => module_ }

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
  useUserResolver: () => ({ formatUser: u => u?.name || '', findCached: () => null }),
  useDeferredBusy: src => computed(() => !!toValue(src)),
  useModuleStore: () => moduleStore,
  useRecordStore: () => ({ findByID: vi.fn() }),
  usePageStore: () => ({ set: [] }),
  components: {
    CSaveConflictDialog: { name: 'CSaveConflictDialog', template: '<div />' },
    CPresencePill: { name: 'CPresencePill', template: '<div />' },
    CFieldViewer: {
      props: ['field', 'record'],
      template: '<div class="viewer" :data-field="field.name" />',
    },
    CFieldEditor: {
      props: ['field', 'modelValue'],
      template: '<div class="editor" :data-field="field.name" />',
    },
  },
}))

vi.mock('@planetcrust/human-js', () => ({
  compose: {
    Record: class {
      constructor() {
        this.values = {}
      }
      serialize() {
        return { values: this.values }
      }
    },
  },
}))

import RecordBlock from './RecordBlock.vue'

const TITLE = { fieldID: 'F-title', name: 'title', label: 'Title', kind: 'String' }

let module_
let expressionEvaluate

beforeEach(() => {
  module_ = {
    moduleID: 'M1',
    namespaceID: 'N1',
    fields: [TITLE],
    filterFields: names => [TITLE].filter(f => names.includes(f.name)),
  }
  expressionEvaluate = vi.fn(() => Promise.resolve({ 'F-title': true }))
})

function mountBlock({ previewMode } = {}) {
  const provide = {
    $ComposeAPI: {},
    $SystemAPI: { expressionEvaluate },
    $Auth: { user: { userID: 'U1' } },
    $toast: { toastSuccess: vi.fn(), toastErrorHandler: () => vi.fn() },
  }
  if (previewMode) provide.blockPreviewMode = previewMode
  return mount(RecordBlock, {
    props: {
      block: {
        blockID: 'B1',
        kind: 'Record',
        options: {
          fields: ['title'],
          fieldConditions: [{ field: 'F-title', condition: 'isView' }],
        },
      },
      namespace: { namespaceID: 'N1' },
      page: { pageID: 'P1', moduleID: 'M1', isRecordPage: true },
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
      provide,
    },
  })
}

describe('RecordBlock in the page builder', () => {
  it('edits on the canvas, where no preview mode is provided', async () => {
    const w = mountBlock()
    await flushPromises()

    expect(w.find('.editor[data-field="title"]').exists()).toBe(true)
    expect(w.find('.viewer[data-field="title"]').exists()).toBe(false)
    expect(expressionEvaluate).not.toHaveBeenCalled()
  })

  it('shows the fields read-only when the preview is on View', async () => {
    const w = mountBlock({ previewMode: ref('view') })
    await flushPromises()

    expect(w.find('.viewer[data-field="title"]').exists()).toBe(true)
    expect(w.find('.editor[data-field="title"]').exists()).toBe(false)
  })

  it('shows inputs when the preview is on Edit', async () => {
    const w = mountBlock({ previewMode: ref('edit') })
    await flushPromises()

    expect(w.find('.editor[data-field="title"]').exists()).toBe(true)
    expect(w.find('.viewer[data-field="title"]').exists()).toBe(false)
  })

  it('evaluates field conditions for the preview mode', async () => {
    mountBlock({ previewMode: ref('view') })
    await flushPromises()
    expect(expressionEvaluate).toHaveBeenCalledTimes(1)
    expect(expressionEvaluate.mock.calls[0][0].variables).toMatchObject({
      isView: true,
      isEdit: false,
    })

    expressionEvaluate.mockClear()
    mountBlock({ previewMode: ref('edit') })
    await flushPromises()
    expect(expressionEvaluate.mock.calls[0][0].variables).toMatchObject({
      isView: false,
      isEdit: true,
    })
  })
})
