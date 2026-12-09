import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { ref, computed, toValue } from 'vue'

// Where a Record block puts its fields: the horizontal layout's label column
// and the text line its labels sit on, and the wrap layout's padding and rows.

const route = { name: 'page.record', params: { recordID: 'P-rec' } }

vi.mock('vue-router', () => ({ useRoute: () => route, useRouter: () => ({ push: () => {} }) }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))
vi.mock('./PageBlock.vue', () => ({
  default: { props: ['block', 'namespace'], template: '<div><slot /></div>' },
}))

let pageModule

const moduleStore = {
  getByID: id => (id === 'M-page' ? pageModule : null),
  findByID: vi.fn(async ({ moduleID }) => moduleStore.getByID(moduleID)),
}

vi.mock('@planetcrust/human-vue', () => ({
  useSaveConflict: () => ({
    run: vi.fn(),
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
  useRecordStore: () => ({ findByID: vi.fn(), update: vi.fn(), getByID: () => null }),
  usePageStore: () => ({ set: [] }),
  components: {
    CSaveConflictDialog: { name: 'CSaveConflictDialog', template: '<div />' },
    CFieldViewer: { props: ['field', 'record'], template: '<div class="viewer" />' },
    CFieldEditor: { props: ['field', 'modelValue'], template: '<div class="editor" />' },
  },
}))

vi.mock('@planetcrust/human-js', () => ({
  compose: {
    Record: class {
      constructor(mod, raw = {}) {
        this.recordID = raw.recordID ?? '0'
        this.moduleID = mod.moduleID
        this.values = { ...(raw.values || {}) }
      }
    },
  },
}))

import RecordBlock from './RecordBlock.vue'

let mode
let observers
const RealResizeObserver = globalThis.ResizeObserver

beforeEach(() => {
  mode = ref('view')
  pageModule = {
    moduleID: 'M-page',
    namespaceID: 'N1',
    fields: [
      { fieldID: 'F-title', name: 'title', label: 'Title', kind: 'String' },
      { fieldID: 'F-active', name: 'active', label: 'Active', kind: 'Bool' },
    ],
  }
  observers = []
  globalThis.ResizeObserver = class {
    constructor(cb) {
      this.cb = cb
      observers.push(this)
    }
    observe() {}
    disconnect() {}
  }
})

afterEach(() => {
  globalThis.ResizeObserver = RealResizeObserver
})

function mountBlock(options = {}) {
  return mount(RecordBlock, {
    props: {
      block: { blockID: 'B1', kind: 'Record', options: { fields: [], ...options } },
      namespace: { namespaceID: 'N1' },
      page: { pageID: 'P1', moduleID: 'M-page' },
    },
    global: {
      stubs: {
        Button: true,
        FormField: { template: '<div><slot :invalid="false" :error="null" /></div>' },
      },
      directives: { tooltip: {} },
      mocks: { $t: k => k },
      provide: {
        $ComposeAPI: {},
        $Auth: { user: { userID: 'U1' } },
        recordViewContext: {
          mode,
          record: ref({
            recordID: 'P-rec',
            moduleID: 'M-page',
            values: { title: 'Page title', active: '1' },
          }),
          isNew: computed(() => false),
        },
      },
    },
  })
}

const container = w => w.find('.field-item').element.parentElement
const classesOf = el => [...el.classList]
// A field's label line, found by the kind of field it names
const labelLine = (w, index) => w.findAll('.field-item')[index].find('label').element.parentElement

describe('RecordBlock horizontal layout', () => {
  it('gives every row the same label column, a third of the row', async () => {
    const w = mountBlock({ horizontalFieldLayoutEnabled: true })
    await flushPromises()

    const rows = w.findAll('.field-item > .grid')
    expect(rows).toHaveLength(2)
    rows.forEach(row => {
      expect(row.classes()).toContain('grid-cols-[33.333%_minmax(0,1fr)]')
      expect(row.classes()).not.toContain('grid-cols-[auto_1fr]')
    })
  })

  it('wraps a label longer than its column instead of widening it', async () => {
    const w = mountBlock({ horizontalFieldLayoutEnabled: true })
    await flushPromises()

    const label = w.find('.field-item label')
    expect(label.classes()).toEqual(expect.arrayContaining(['min-w-0', 'text-description']))
    expect(classesOf(label.element.parentElement.parentElement)).not.toContain('min-w-32')
  })

  it('sits a label on its value’s text line when viewing', async () => {
    const w = mountBlock({ horizontalFieldLayoutEnabled: true })
    await flushPromises()

    expect(classesOf(labelLine(w, 0))).toContain('pt-[calc((1lh-1.25rem)/2)]')
    expect(classesOf(labelLine(w, 0)).some(c => c.startsWith('mt-['))).toBe(false)
  })

  it('drops a label to its input’s text line when editing, but not beside a checkbox', async () => {
    mode.value = 'edit'
    const w = mountBlock({ horizontalFieldLayoutEnabled: true })
    await flushPromises()

    expect(classesOf(labelLine(w, 0))).toEqual(
      expect.arrayContaining([
        'pt-[calc((1lh-1.25rem)/2)]',
        'mt-[calc(var(--p-form-field-padding-y)+1px)]',
      ]),
    )
    expect(classesOf(labelLine(w, 1)).some(c => c.startsWith('mt-[') || c.startsWith('pt-['))).toBe(
      false,
    )
  })

  it('stacks label over value in a padded column without it', async () => {
    const w = mountBlock({ horizontalFieldLayoutEnabled: false })
    await flushPromises()

    expect(w.find('.field-item > .grid').exists()).toBe(false)
    expect(classesOf(container(w))).toEqual(
      expect.arrayContaining(['p-4', 'flex', 'flex-col', 'gap-5']),
    )
  })
})

describe('RecordBlock wrap layout', () => {
  it('starts its columns at the block’s edge and keeps rows at their own height', async () => {
    const w = mountBlock({ recordFieldLayoutOption: 'wrap' })
    await flushPromises()

    const classes = classesOf(container(w))
    expect(classes).toEqual(
      expect.arrayContaining(['px-1', 'py-4', 'flex-wrap', 'content-start', 'gap-y-5']),
    )
    // p-4 on top of each column's own px-3 pads the sides twice
    expect(classes).not.toContain('p-4')
  })

  it('spaces rows by the container’s gap, not a margin under every field', async () => {
    const w = mountBlock({ recordFieldLayoutOption: 'wrap' })
    await flushPromises()

    // Before the observer has measured: one column, padded like the rest.
    expect(w.find('.field-item').classes()).toEqual(expect.arrayContaining(['w-full', 'px-3']))

    observers.at(-1).cb([{ contentRect: { width: 1100 } }])
    await flushPromises()

    w.findAll('.field-item').forEach(item => {
      expect(item.classes()).toEqual(expect.arrayContaining(['w-1/4', 'px-3']))
      expect(item.classes()).not.toContain('mb-4')
    })
  })

  it('lays the single row out with a minimum width per field', async () => {
    const w = mountBlock({ recordFieldLayoutOption: 'noWrap' })
    await flushPromises()

    expect(classesOf(container(w))).toEqual(expect.arrayContaining(['p-4', 'flex', 'gap-6']))
    expect(w.find('.field-item').classes()).toContain('min-w-52')
  })
})
