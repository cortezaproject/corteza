import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { ref, computed, toValue } from 'vue'

// Record block options read against the right thing: field conditions against
// the page record, inline copy against what the viewer shows, and the wrap
// layout against the field container actually on screen.

const route = { name: 'page.record', params: { recordID: 'P-rec' } }

vi.mock('vue-router', () => ({ useRoute: () => route, useRouter: () => ({ push: () => {} }) }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))
vi.mock('./PageBlock.vue', () => ({
  default: { props: ['block', 'namespace'], template: '<div><slot /></div>' },
}))

let pageModule
let refModule
let accountModule
const users = { 'U-ann': { userID: 'U-ann', name: 'Ann Smith' } }
const cachedRecords = {}

const moduleStore = {
  getByID: id =>
    ({ 'M-page': pageModule, 'M-ref': refModule, 'M-account': accountModule })[id] || null,
  findByID: vi.fn(async ({ moduleID }) => moduleStore.getByID(moduleID)),
}
const recordStore = {
  findByID: vi.fn(),
  update: vi.fn(),
  getByID: id => cachedRecords[id] || null,
}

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
  useUserResolver: () => ({
    formatUser: u => u?.name || u?.userID || '',
    findCached: id => users[id] || null,
  }),
  useDeferredBusy: src => computed(() => !!toValue(src)),
  useModuleStore: () => moduleStore,
  useRecordStore: () => recordStore,
  usePageStore: () => ({ set: [] }),
  components: {
    CSaveConflictDialog: { name: 'CSaveConflictDialog', template: '<div />' },
    CPresencePill: { name: 'CPresencePill', template: '<div />' },
    CFieldViewer: {
      props: ['field', 'record'],
      template: '<div class="viewer" :data-field="field.name" />',
    },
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
      serialize() {
        return { recordID: this.recordID, values: this.values }
      }
    },
  },
}))

import RecordBlock from './RecordBlock.vue'

function makeRecord(recordID, moduleID, values, extra = {}) {
  return {
    recordID,
    moduleID,
    values,
    ...extra,
    serialize() {
      return { recordID, values: this.values }
    },
  }
}

let ctx
let expressionEvaluate
let clipboard

beforeEach(() => {
  vi.clearAllMocks()
  pageModule = {
    moduleID: 'M-page',
    namespaceID: 'N1',
    fields: [
      { fieldID: 'F-account', name: 'account', label: 'Account', kind: 'Record' },
      { fieldID: 'F-title', name: 'title', label: 'Title', kind: 'String' },
    ],
  }
  refModule = {
    moduleID: 'M-ref',
    namespaceID: 'N1',
    fields: [{ fieldID: 'F-name', name: 'name', label: 'Name', kind: 'String' }],
  }
  accountModule = {
    moduleID: 'M-account',
    fields: [
      { name: 'code', kind: 'String' },
      { name: 'company', kind: 'String' },
    ],
  }
  recordStore.findByID.mockImplementation(async () =>
    makeRecord('R-ref', 'M-ref', { name: 'Acme' }),
  )
  expressionEvaluate = vi.fn(async ({ expressions }) =>
    Object.fromEntries(Object.keys(expressions).map(k => [k, true])),
  )
  ctx = {
    mode: computed(() => 'view'),
    record: ref(makeRecord('P-rec', 'M-page', { account: 'R-ref', title: 'Page title' })),
    isNew: computed(() => false),
    isSaving: ref(false),
    adoptSaved: vi.fn(),
    reload: vi.fn(),
  }
  clipboard = vi.fn(async () => {})
  Object.defineProperty(navigator, 'clipboard', {
    value: { writeText: clipboard },
    configurable: true,
  })
})

function mountBlock(options = {}) {
  return mount(RecordBlock, {
    props: {
      block: { blockID: 'B1', kind: 'Record', options },
      namespace: { namespaceID: 'N1' },
      page: { pageID: 'P1', moduleID: 'M-page' },
    },
    global: {
      stubs: {
        Button: true,
        ProgressSpinner: true,
        FormField: { template: '<div><slot :invalid="false" :error="null" /></div>' },
      },
      directives: { tooltip: {} },
      mocks: { $t: k => k },
      provide: {
        $ComposeAPI: {},
        $SystemAPI: { expressionEvaluate },
        $Auth: { user: { userID: 'U1' } },
        $toast: { toastSuccess: vi.fn(), toastErrorHandler: () => vi.fn() },
        recordViewContext: ctx,
      },
    },
  })
}

const copyButtons = w => w.findAll('button[title="block.record.inlineCopy.button.title"]')
const copyButtonFor = (w, name) =>
  w
    .findAll('.field-item')
    .find(item => item.find(`.viewer[data-field="${name}"]`).exists())
    ?.find('button[title="block.record.inlineCopy.button.title"]')

describe('RecordBlock field conditions on a reference block', () => {
  it('evaluates against the page record, as the condition editor scope does', async () => {
    mountBlock({
      fields: ['name'],
      referenceField: 'F-account',
      referenceModuleID: 'M-ref',
      fieldConditions: [{ field: 'F-name', condition: 'record.values.title != ""' }],
    })
    await flushPromises()

    expect(expressionEvaluate).toHaveBeenCalled()
    for (const [{ variables }] of expressionEvaluate.mock.calls) {
      expect(variables.record.recordID).toBe('P-rec')
    }
  })
})

describe('RecordBlock inline copy', () => {
  it('offers to copy a system field, read off the record', async () => {
    ctx.record.value = makeRecord('P-rec', 'M-page', { title: 'T' }, { recordID: 'P-rec' })
    pageModule.filterFields = names =>
      [{ name: 'recordID', label: 'Record ID', kind: 'String', isSystem: true }].filter(f =>
        names.includes(f.name),
      )
    const w = mountBlock({ fields: ['recordID'], inlineRecordCopyEnabled: true })
    await flushPromises()

    expect(copyButtons(w)).toHaveLength(1)
    await copyButtons(w)[0].trigger('click')
    expect(clipboard).toHaveBeenCalledWith('P-rec')
  })

  it("copies a User field as the user's name, not the ID", async () => {
    const owner = { name: 'ownedBy', label: 'Owned by', kind: 'User', isSystem: true }
    pageModule.filterFields = names => [owner].filter(f => names.includes(f.name))
    ctx.record.value = makeRecord('P-rec', 'M-page', {}, { ownedBy: 'U-ann' })
    const w = mountBlock({ fields: ['ownedBy'], inlineRecordCopyEnabled: true })
    await flushPromises()

    await copyButtonFor(w, 'ownedBy').trigger('click')
    expect(clipboard).toHaveBeenCalledWith('Ann Smith')
  })

  it("copies a Record field as the referenced record's label, not the ID", async () => {
    pageModule.fields[0].options = { moduleID: 'M-account', labelField: 'company' }
    cachedRecords['R-acc'] = { recordID: 'R-acc', values: { code: 'A1', company: 'Acme Ltd' } }
    ctx.record.value = makeRecord('P-rec', 'M-page', { account: 'R-acc' })
    const w = mountBlock({ fields: [], inlineRecordCopyEnabled: true })
    await flushPromises()

    await copyButtonFor(w, 'account').trigger('click')
    expect(clipboard).toHaveBeenCalledWith('Acme Ltd')
  })
})

describe('RecordBlock wrap layout', () => {
  let observed
  const RealResizeObserver = globalThis.ResizeObserver

  beforeEach(() => {
    observed = []
    globalThis.ResizeObserver = class {
      observe(el) {
        observed.push(el)
      }
      disconnect() {}
    }
  })

  afterEach(() => {
    globalThis.ResizeObserver = RealResizeObserver
  })

  it('observes the field container drawn after a record swap', async () => {
    const w = mountBlock({
      fields: [],
      recordFieldLayoutOption: 'wrap',
      fieldConditions: [{ field: 'F-title', condition: 'true' }],
    })
    await flushPromises()
    const first = w.find('.field-item').element.parentElement
    expect(observed.at(-1)).toBe(first)

    // A swap covers the block until the new record's conditions answer, which
    // takes the field container out of the DOM and draws a new one after.
    ctx.record.value = makeRecord('P-other', 'M-page', { title: 'Other' })
    await flushPromises()

    const second = w.find('.field-item').element.parentElement
    expect(second).not.toBe(first)
    expect(observed.at(-1)).toBe(second)
  })
})
